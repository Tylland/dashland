package game

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"os"
	"reflect"
)

type BinaryWriter struct {
	writer io.Writer
}

func NewBinaryWriter(w io.Writer) *BinaryWriter {
	return &BinaryWriter{writer: bufio.NewWriter(w)}
}

func (w *BinaryWriter) writeBool(v bool) error {
	return binary.Write(w.writer, binary.LittleEndian, v)
}

func (w *BinaryWriter) writeString(str string) error {
	if err := binary.Write(w.writer, binary.LittleEndian, len(str)); err != nil {
		return err
	}

	return binary.Write(w.writer, binary.LittleEndian, str)
}

func (w *BinaryWriter) StartSection(lbl string, ver int) error {
	if err := w.writeString(lbl); err != nil {
		return err
	}

	if err := binary.Write(w.writer, binary.LittleEndian, ver); err != nil {
		return err
	}

	return nil
}

func (w *BinaryWriter) WriteBool(name string, v bool, d bool) error {

	if err := w.writeBool(d); err != nil {
		return err
	}

	if err := w.writeBool(v); err != nil {
		return err
	}

	return nil
}

func (w *BinaryWriter) WriteEnum(name string, enum any, d bool, c string) error {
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

	if err := w.writeBool(d); err != nil {
		return err
	}

	if err := binary.Write(w.writer, binary.LittleEndian, vint); err != nil {
		return err
	}

	return nil
}

func (w *BinaryWriter) WriteFloat(name string, v float32, d bool) error {
	if err := w.writeBool(d); err != nil {
		return err
	}

	bits := math.Float32bits(v) // Get IEEE 754 binary representation

	if err := binary.Write(w.writer, binary.LittleEndian, bits); err != nil {
		return err
	}

	return nil
}

func (w *BinaryWriter) WriteInt(name string, v int, d bool) error {
	if err := w.writeBool(d); err != nil {
		return err
	}

	if err := binary.Write(w.writer, binary.LittleEndian, v); err != nil {
		return err
	}

	return nil
}

func (w *BinaryWriter) WriteString(name string, str string, d bool) error {
	if err := w.writeBool(d); err != nil {
		return err
	}

	if err := w.writeString(str); err != nil {
		return err
	}

	return nil
}

func NewBinaryFileWriter(fileName string) (*BinaryWriter, error) {
	file, err := os.Create(fileName)

	if err != nil {
		return nil, err
	}

	return NewBinaryWriter(file), nil
}
