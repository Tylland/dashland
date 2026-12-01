package game

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/tylland/dashland/internal/ecs"
)

type TextReader struct {
	source io.Reader
	reader *bufio.Reader
}

func NewTextReader(r io.Reader) *TextReader {
	return &TextReader{source: r, reader: bufio.NewReader(r)}
}

func (r *TextReader) Position() (int64, error) {
	if seeker, ok := r.source.(io.Seeker); ok {
		pos, err := seeker.Seek(0, io.SeekCurrent)
		if err != nil {
			return 0, err
		}

		r.reader.Reset(r.source)

		return pos, nil
	}

	return 0, fmt.Errorf("%T is not a seeker", r.source)
}

func (r *TextReader) MoveTo(pos int64) error {
	if seeker, ok := r.source.(io.Seeker); ok {
		_, err := seeker.Seek(pos, io.SeekStart)
		if err != nil {
			return err
		}

		r.reader.Reset(r.source)
	}

	return nil
}

func (r *TextReader) Peek[T any, PT interface {
	*T
	ecs.ReaderFrom
}]() (*T, error) {

	pos, err := r.Position()
	if err != nil {
		return nil, err
	}

	t := new(T)
	p := PT(t)

	if err := p.ReadFrom(r); err != nil {
		return nil, err
	}

	if err := r.MoveTo(pos); err != nil {
		return nil, err
	}

	return t, nil
}

func (r *TextReader) ConsumeSection(expected string) int {
	label, ver, err := r.ReadSection()

	if err != nil {
		panic(err)
		//return fmt.Errorf("read label: %w", err)
	}

	if label != expected {
		panic("invalid label: " + label)
	}

	return ver
}

func (r *TextReader) readLine() (string, error) {
	data, prefix, err := r.reader.ReadLine()

	if err != nil {
		return "", err
	}

	if prefix {
		return "", fmt.Errorf("line to long")
	}

	line := string(data)

	if idx := strings.Index(line, TokenComment); idx != -1 {
		line = line[:idx]
	}

	return strings.TrimSpace(line), nil
}

func (r *TextReader) readValue() (string, bool, error) {
	var def bool
	line, err := r.readLine()

	if err != nil {
		return "", def, fmt.Errorf("invalid format")
	}

	if strings.HasPrefix(line, TokenNotDefault) {
		line = strings.TrimPrefix(line, TokenNotDefault)
	} else {
		def = true
	}

	return strings.TrimSpace(line), def, nil
}

func (r *TextReader) readNumValues() (bool, string, string, error) {
	str, def, err := r.readValue()

	if err != nil {
		return def, "", "", fmt.Errorf("read value: %w", err)
	}

	nums := strings.Split(str, TokenSeparator)

	if len(nums) != 2 {
		return def, "", "", fmt.Errorf("invalid format")
	}

	return def, strings.TrimSpace(nums[0]), strings.TrimSpace(nums[1]), nil
}

func (r *TextReader) ReadBool() (bool, bool, error) {
	val, def, err := r.readValue()

	if err != nil {
		return false, def, fmt.Errorf("read value: %w", err)
	}

	v, err := strconv.ParseBool(val)

	return v, def, err
}

func (r *TextReader) ReadEnum() (uint32, bool, error) {
	str, def, err := r.readValue()

	v, err := strconv.ParseUint(str, 10, 32)

	return uint32(v), def, err
}

func (r *TextReader) ReadFloat() (float32, bool, error) {
	def, _, hex, err := r.readNumValues()

	u32, err := strconv.ParseUint(hex, 16, 32)
	if err != nil {
		return -1, false, err
	}

	v := math.Float32frombits(uint32(u32))

	return v, def, err
}

func (r *TextReader) ReadInt() (int, bool, error) {
	def, dec, _, err := r.readNumValues()

	v, err := strconv.ParseInt(dec, 10, 32)

	if err != nil {
		return -1, false, err
	}

	return int(v), def, nil
}

func (r *TextReader) ReadSection() (string, int, error) {
	lbl := ""
	ver := 1
	line, err := r.readLine()

	if err != nil {
		return "", ver, fmt.Errorf("read line: %w", err)
	}

	if strings.HasPrefix(line, TokenLabel) {
		line = strings.TrimPrefix(line, TokenLabel)
	} else {
		return "", ver, fmt.Errorf("invalid format, %q is missing for label", TokenLabel)
	}

	parts := strings.Split(line, TokenVersion)

	if len(parts) == 2 {
		if v, err := strconv.Atoi(strings.TrimSpace(parts[1])); err == nil {
			ver = v
		}
	}

	if len(parts) > 0 {
		lbl = strings.TrimSpace(parts[0])
	}

	return lbl, ver, nil
}

func (r *TextReader) ReadString() (string, bool, error) {
	return r.readValue()
}

func NewTextFileReader(fileName string) (*TextReader, error) {
	file, err := os.Open(fileName)

	if err != nil {
		return nil, err
	}

	return NewTextReader(file), nil
}
