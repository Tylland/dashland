package ecs

// Writer serializes ECS data into a storage format.
// Implementations begin labeled sections and write named values with a
// default flag indicating whether each value should be omitted or treated as
// unchanged by the format. The enum comment provides optional display text.
type Writer interface {
	StartSection(lbl string, ver int) error
	WriteBool(name string, v bool, def bool) error
	WriteEnum(name string, v any, def bool, c string) error
	WriteFloat(name string, v float32, def bool) error
	WriteInt(name string, v int, def bool) error
	WriteString(name string, v string, def bool) error
}

type WriterTo interface {
	WriteTo(w Writer) error
}

type Reader interface {
	ConsumeSection(lbl string) int
	ReadSection() (string, int, error)
	ReadBool() (bool, bool, error)
	ReadEnum() (uint32, bool, error)
	ReadFloat() (float32, bool, error)
	ReadInt() (int, bool, error)
	ReadString() (string, bool, error)
}

type Seeker interface {
	Position() (int64, error)
	MoveTo(pos int64) error
}

type WriterReader interface {
	Writer
	Reader
}

type ReaderFrom interface {
	ReadFrom(r Reader) error
}

type Transferer interface {
	WriterTo
	ReaderFrom
}

//Deprecated: asdsd
func WithNonDefaultValue[T any](fetch func() (T, bool, error), update func(T)) error {
	val, def, err := fetch()

	if err != nil {
		return err
	}

	if !def {
		update(val)
	}

	return nil
}
