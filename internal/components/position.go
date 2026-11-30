package components

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/tylland/dashland/internal/common"
	"github.com/tylland/dashland/internal/ecs"
	"github.com/tylland/dashland/internal/game/types"
)

type Position struct {
	PreviousBlockPosition common.BlockPosition
	CurrentBlockPosition  common.BlockPosition
	//	TargetBlockPosition   common.BlockPosition
	rl.Vector2
}

func NewPosition(blockPosition common.BlockPosition, position rl.Vector2) *Position {
	return &Position{
		PreviousBlockPosition: blockPosition,
		CurrentBlockPosition:  blockPosition,
		//		TargetBlockPosition:   blockPosition,
		Vector2: position,
	}
}

func NewPositionComponentZero() *Position {
	return &Position{
		PreviousBlockPosition: common.NewBlockPosition(0, 0),
		CurrentBlockPosition:  common.NewBlockPosition(0, 0),
		//		TargetBlockPosition:   common.NewBlockPosition(0, 0),
		Vector2: rl.NewVector2(0, 0),
	}
}

// Update BlockPosition and saves
func (c *Position) GetBlockTarget(velocity *Velocity) common.BlockPosition {
	return c.CurrentBlockPosition.Add(velocity.BlockVector)
}

// Update BlockPosition and saves
func (c *Position) Update(position common.BlockPosition) {
	c.PreviousBlockPosition = c.CurrentBlockPosition
	c.CurrentBlockPosition = position
}

// Rollback rolls back the position to the previous block position
func (c *Position) Rollback() {
	c.CurrentBlockPosition = c.PreviousBlockPosition
}

func (c *Position) WriteTo(w ecs.Writer) error {
	w.StartSection(Section(types.ComponentTypePosition))

	w.WriteInt("X", c.CurrentBlockPosition.X, false)
	w.WriteInt("Y", c.CurrentBlockPosition.Y, false)
	w.WriteFloat("x", c.Vector2.X, false)
	w.WriteFloat("y", c.Vector2.Y, false)

	return nil
}

func (c *Position) ReadFrom(r ecs.Reader) error {
	r.ConsumeSection(types.ComponentTypePosition.Name)

	if x, def, err := r.ReadInt(); err == nil && !def {
		c.CurrentBlockPosition.X = x
	}

	if y, def, err := r.ReadInt(); err == nil && !def {
		c.CurrentBlockPosition.Y = y
	}

	if x, def, err := r.ReadFloat(); err == nil && !def {
		c.Vector2.X = x
	}

	if y, def, err := r.ReadFloat(); err == nil && !def {
		c.Vector2.Y = y
	}

	return nil
}
