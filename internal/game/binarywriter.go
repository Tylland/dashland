package game

import (
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"reflect"
)

type BinaryWriter struct {
	writer io.Writer
}

func NewBinaryWriter(w io.Writer) *BinaryWriter {
	return &BinaryWriter{writer: w}
}

func (w *BinaryWriter) Close() error {
	if c, ok := w.writer.(io.Closer); ok {
		return c.Close()
	}

	return nil
}

func (w *BinaryWriter) writeBool(v bool) error {
	return binary.Write(w.writer, binary.LittleEndian, v)
}

func (w *BinaryWriter) writeString(str string) error {
	lenght := len(str)

	if err := binary.Write(w.writer, binary.LittleEndian, uint32(lenght)); err != nil {
		return err
	}

	strbuf := make([]byte, lenght)
	copy(strbuf[:], str)

	return binary.Write(w.writer, binary.LittleEndian, strbuf)
}

func (w *BinaryWriter) StartSection(lbl string, ver int) error {
	if err := w.writeString(lbl); err != nil {
		return err
	}

	if err := binary.Write(w.writer, binary.LittleEndian, uint32(ver)); err != nil {
		return err
	}

	return nil
}

func (w *BinaryWriter) WriteBool(name string, v bool, def bool) error {

	if err := w.writeBool(def); err != nil {
		return err
	}

	if err := w.writeBool(v); err != nil {
		return err
	}

	return nil
}

func (w *BinaryWriter) WriteEnum(name string, enum any, def bool, c string) error {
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

	if err := w.writeBool(def); err != nil {
		return err
	}

	if err := binary.Write(w.writer, binary.LittleEndian, vint); err != nil {
		return err
	}

	return nil
}

func (w *BinaryWriter) WriteFloat(name string, v float32, def bool) error {
	if err := w.writeBool(def); err != nil {
		return err
	}

	bits := math.Float32bits(v) // Get IEEE 754 binary representation

	if err := binary.Write(w.writer, binary.LittleEndian, bits); err != nil {
		return err
	}

	return nil
}

func (w *BinaryWriter) WriteInt(name string, v int, def bool) error {
	if err := w.writeBool(def); err != nil {
		return err
	}

	if err := binary.Write(w.writer, binary.LittleEndian, int32(v)); err != nil {
		return err
	}

	return nil
}

func (w *BinaryWriter) WriteString(name string, str string, def bool) error {
	if err := w.writeBool(def); err != nil {
		return err
	}

	if err := w.writeString(str); err != nil {
		return err
	}

	return nil
}

func NewBinaryFileWriter(fileName string) (*BinaryWriter, error) {

	if err := os.MkdirAll(filepath.Dir(fileName), 0755); err != nil {
		return nil, fmt.Errorf("creating directory for %q: %w", fileName, err)
	}

	file, err := os.Create(fileName)

	if err != nil {
		return nil, err
	}

	return NewBinaryWriter(file), nil
}
