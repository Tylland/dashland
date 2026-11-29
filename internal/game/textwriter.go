package game

import (
	"fmt"
	"io"
	"math"
	"os"
	"reflect"
	"strconv"
	"strings"

	"github.com/tylland/dashland/internal/ecs"
)

const (
	TokenIndent     = " "
	TokenLabel      = "#"
	TokenVersion    = "@v"
	TokenDefault    = " "
	TokenNotDefault = "*"
	TokenComment    = "//"
	TokenSeparator  = " : "
)

const CommentTab = 32

// TextWriter writes stage data as a line-oriented text format. Sections are
// marked with labels and versions; non-default values are prefixed with "*".
// The def argument to write methods is true for default values and false for
// values that receive that prefix.
type TextWriter struct {
	w     io.Writer
	bytes int
}

func NewTextWriter(w io.Writer) *TextWriter {
	return &TextWriter{w: w}
}

func (m *TextWriter) write(format string, a ...any) error {
	if m.bytes > 0 {
		format = "\n" + format
	}

	n, err := fmt.Fprintf(m.w, format, a...)

	if err != nil {
		return err
	}

	m.bytes += n

	return nil
}

func (m *TextWriter) StartSection(lbl string, ver int) error {
	return m.write("%s %s%s%d", TokenLabel, lbl, TokenVersion, ver)
}

func (m *TextWriter) WriteString(name, str string, def bool) error {
	prefix := TokenNotDefault

	if def {
		prefix = TokenDefault
	}

	return m.write("%s%s %s", TokenIndent, prefix, str)
}

func (m *TextWriter) WriteBool(name string, v bool, def bool) error {
	return m.WriteString(name, strconv.FormatBool(v), def)
}

func (m *TextWriter) WriteInt(name string, v int, def bool) error {
	bits := math.Float32bits(float32(v))

	prefix := TokenNotDefault

	if def {
		prefix = TokenDefault
	}

	return m.write("%s%s %d%s%08x", TokenIndent, prefix, v, TokenSeparator, bits)
}

func (m *TextWriter) WriteFloat(name string, v float32, def bool) error {
	bits := math.Float32bits(v) // Get IEEE 754 binary representation

	prefix := TokenNotDefault

	if def {
		prefix = TokenDefault
	}

	return m.write("%s%s %6f%s%08x", TokenIndent, prefix, v, TokenSeparator, bits)
}

func (m *TextWriter) WriteEnum(name string, enum any, def bool, c string) error {
	var vint uint32

	v := reflect.ValueOf(enum)

	switch v.Kind() {
	case reflect.Uint16:
		vint = uint32(v.Uint())
	case reflect.Uint32:
		vint = uint32(v.Uint())
	default:
		return fmt.Errorf("unsupported enum type: %T", enum)
	}

	prefix := TokenNotDefault

	if def {
		prefix = TokenDefault
	}

	line := fmt.Sprintf("%s%s %d", TokenIndent, prefix, vint)

	comment := ""
	if c != "" {
		comment = c
	}

	if stringer, ok := enum.(fmt.Stringer); ok {
		if comment != "" {
			comment += TokenIndent
		}

		comment += stringer.String()
	}

	if comment != "" {
		pos := (int(len(line)/CommentTab) + 1) * CommentTab

		line += fmt.Sprintf("%s%s %s", strings.Repeat(TokenIndent, pos-len(line)), TokenComment, comment)
	}

	return m.write("%s", line)
}

func (m *TextWriter) Close() error {
	if c, ok := m.w.(io.Closer); ok {
		return c.Close()
	}

	return nil
}

func NewTextFileWriter(fileName string) (*TextWriter, error) {
	file, err := os.Create(fileName)

	if err != nil {
		return nil, err
	}

	return NewTextWriter(file), nil

}

func EntityFileName(entity *ecs.Entity) string {
	return fmt.Sprintf("%s.entity.txt", entity.ID)
}

func StageFileName(stage *Stage) string {
	return "stage.txt"
}
