package game

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"

	"github.com/tylland/dashland/internal/ecs"
)

type BinaryReader struct {
	reader io.Reader
}

func NewBinaryReader(reader io.Reader) *BinaryReader {
	return &BinaryReader{reader: reader}
}

func (r *BinaryReader) Position() (int64, error) {
	if seeker, ok := r.reader.(io.Seeker); ok {
		return seeker.Seek(0, io.SeekCurrent)
	}

	return 0, fmt.Errorf("%T is not a seeker", r.reader)
}

func (r *BinaryReader) MoveTo(pos int64) error {
	if seeker, ok := r.reader.(io.Seeker); ok {
		_, err := seeker.Seek(pos, io.SeekStart)
		return err
	}

	return fmt.Errorf("%T is not a seeker", r.reader)
}

func (r *BinaryReader) Peek[T any, PT interface {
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
	var lenght uint32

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
	var ver uint32

	if s, err := r.readString(); err == nil {
		str = s
	} else {
		return "", 0, err
	}

	if err := binary.Read(r.reader, binary.LittleEndian, &ver); err != nil {
		return "", 0, err
	}

	return str, int(ver), nil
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
	val, def, err := r.readValue[int32]()

	return int(val), def, err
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

func (r *BinaryReader) Close() error {
	if closer, ok := r.reader.(io.Closer); ok {
		return closer.Close()
	}
	return nil
}

func NewBinaryFileReader(fileName string) (*BinaryReader, error) {
	file, err := os.Open(fileName)

	if err != nil {
		return nil, err
	}

	return NewBinaryReader(file), nil
}

func NewBinaryArchiveReader(fileName string) (*BinaryReader, error) {
	file, err := os.Open(fileName)

	if err != nil {
		return nil, err
	}

	return NewBinaryReader(file), nil
}
