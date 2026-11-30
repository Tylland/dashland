package common

import "github.com/tylland/dashland/internal/ecs"

const MapSizeVersion = 1

type MapSize struct {
	Width       int
	Height      int
	BlockWidth  float32
	BlockHeight float32
}

func NewMapSize(width, height, blockWidth, blockHeight int) MapSize {
	return MapSize{Width: width, Height: height, BlockWidth: float32(blockWidth), BlockHeight: float32(blockHeight)}
}

func (s *MapSize) Count() int {
	return s.Height * s.Width
}

func (s *MapSize) WriteTo(w ecs.Writer) error {
	w.StartSection("size", MapSizeVersion)
	w.WriteInt("Width", s.Width, false)
	w.WriteInt("Height", s.Height, false)
	w.WriteFloat("BlockWidth", s.BlockWidth, false)
	w.WriteFloat("BlockHeight", s.BlockHeight, false)

	return nil
}

func (s *MapSize) ReadFrom(r ecs.Reader) error {
	r.ConsumeSection("size")

	if width, def, err := r.ReadInt(); err == nil && !def {
		s.Width = width
	}

	if height, def, err := r.ReadInt(); err == nil && !def {
		s.Height = height
	}

	if blockWidth, def, err := r.ReadFloat(); err == nil && !def {
		s.BlockWidth = blockWidth
	}

	if blockHeight, def, err := r.ReadFloat(); err == nil && !def {
		s.BlockHeight = blockHeight
	}

	return nil
}
