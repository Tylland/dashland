package game

import (
	"encoding/binary"
	"io"
)

type BinaryReader struct {
	reader io.Reader
}

func NewReader(reader io.Reader) *BinaryReader {
	return &BinaryReader{reader: reader}
}

func (r *BinaryReader) Rewind() error {
	// Reset to the start
	if seeker, ok := r.reader.(io.Seeker); ok {
		_, err := seeker.Seek(0, io.SeekStart)
		if err != nil {
			return err
		}
	}

	return nil
}

func (r *BinaryReader) ConsumeSection(expected string) int {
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

func (r *BinaryReader) readString() (string, error) {
	var lenght int

	if err := binary.Read(r.reader, binary.LittleEndian, &lenght); err != nil {
		return "", err
	}

	buf := make([]byte, lenght)
	if err := binary.Read(r.reader, binary.LittleEndian, &buf); err != nil {
		return "", err
	}

	return string(buf), nil
}

func (r *BinaryReader) ReadSection() (string, int, error) {
	var str string
	var ver int

	if s, err := r.readString(); err == nil {
		str = s
	} else {
		return "", 0, err
	}

	if err := binary.Read(r.reader, binary.LittleEndian, &ver); err != nil {
		return "", 0, err
	}

	return str, ver, nil
}

func (r *BinaryReader) readValue[T any]() (T, bool, error) {
	var def bool
	var val T

	if err := binary.Read(r.reader, binary.LittleEndian, &def); err != nil {
		return val, false, err
	}

	if err := binary.Read(r.reader, binary.LittleEndian, &val); err != nil {
		return val, false, err
	}

	return val, def, nil
}

func (r *BinaryReader) ReadBool() (bool, bool, error) {
	return r.readValue[bool]()
}

func (r *BinaryReader) ReadEnum() (uint32, bool, error) {
	return r.readValue[uint32]()
}

func (r *BinaryReader) ReadFloat() (float32, bool, error) {
	return r.readValue[float32]()
}

func (r *BinaryReader) ReadInt() (int, bool, error) {
	return r.readValue[int]()
}

func (r *BinaryReader) ReadString() (string, bool, error) {
	var def bool
	var val string

	if err := binary.Read(r.reader, binary.LittleEndian, &def); err != nil {
		return val, false, err
	}

	if s, err := r.readString(); err == nil {
		val = s
	} else {
		return val, def, err
	}

	return val, def, nil
}
