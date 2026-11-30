package components

import (
	"github.com/tylland/dashland/internal/common"
	"github.com/tylland/dashland/internal/ecs"
	"github.com/tylland/dashland/internal/game/types"
)

type DoorState uint32

const (
	DoorHidden DoorState = iota
	DoorClosed
	DoorOpen
)

func (s DoorState) String() string {
	switch s {
	case DoorHidden:
		return "Hidden"
	case DoorClosed:
		return "Closed"
	case DoorOpen:
		return "Open"
	default:
		return "Unknown"
	}
}

type Door struct {
	Stage    string
	Position common.BlockPosition
	State    DoorState
}

func NewDoor(stage string, pos common.BlockPosition, state DoorState) *Door {
	return &Door{Stage: stage, Position: pos, State: state}
}

func (c *Door) WriteTo(w ecs.Writer) error {
	w.StartSection(Section(types.ComponentTypeDoor))

	w.WriteString("Stage", c.Stage, false)
	w.WriteInt("X", c.Position.X, false)
	w.WriteInt("Y", c.Position.Y, false)
	w.WriteEnum("State", c.State, false, "state")

	return nil
}

func (c *Door) ReadFrom(r ecs.Reader) error {
	r.ConsumeSection(types.ComponentTypeDoor.Name)

	if stage, def, err := r.ReadString(); err == nil && !def {
		c.Stage = stage
	}

	if x, def, err := r.ReadInt(); err == nil && !def {
		c.Position.X = x
	}

	if y, def, err := r.ReadInt(); err == nil && !def {
		c.Position.Y = y
	}

	if val, def, err := r.ReadEnum(); err == nil && !def {
		c.State = DoorState(val)
	}

	return nil
}
