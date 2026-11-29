package game

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/tylland/dashland/internal/common"
	"github.com/tylland/dashland/internal/components"
	"github.com/tylland/dashland/internal/ecs"
	"github.com/tylland/dashland/internal/game/types"
	"github.com/tylland/dashland/internal/utils"
)

const StageVersion = 2

type SoundPlayer interface {
	PlayFx(name string)
}

type StageSource struct {
	RootDir string
	Binary  bool
}

type StageWriter interface {
	Write(stage *Stage) (*StageFileResult, error)
}

type StageReader interface {
	Read() (*Stage, *StageFileResult, error)
}

type Stage struct {
	Name string
	common.MapSize
	*BlockMap
	*EntityMap
	SavedEntities      int
	EnterPosition      common.BlockPosition
	ExitPosition       common.BlockPosition
	ExitCondition      bool
	DiamondsRequired   int
	DiamondPoints      int
	DiamondBonusPoints int
	TimeLimit          int
	TimeRemaining      float32
	TimeExpired        bool
	MagicWallActive    bool
	MagicWallTimer     float32
	MagicWallDuration  float32
	counters           *EntityCounters
}

func NewStage(name string, size common.MapSize) *Stage {
	return &Stage{Name: name,
		MapSize:           size,
		BlockMap:          NewBlockMap(size),
		EntityMap:         NewEntityMap(size),
		MagicWallDuration: 20.0,
		counters:          NewEntityCounters(),
	}
}

func (s *Stage) Area(pos common.BlockPosition) rl.Rectangle {
	return rl.NewRectangle(float32(pos.X)*s.BlockWidth, float32(pos.Y)*s.BlockHeight, s.BlockWidth, s.BlockHeight)
}

func (s *Stage) SetTimeLimit(seconds int) {
	s.TimeLimit = seconds
	s.TimeRemaining = float32(seconds)
	s.TimeExpired = false
}

func (s *Stage) GetPosition(position common.BlockPosition) rl.Vector2 {
	return rl.NewVector2(float32(position.X)*s.BlockMap.BlockWidth, float32(position.Y)*s.BlockMap.BlockHeight)
}

func (s *Stage) GetBlockPosition(position rl.Vector2) common.BlockPosition {
	bx := int(position.X / float32(s.BlockWidth))
	by := int(position.Y / float32(s.BlockHeight))

	return common.BlockPosition{X: bx, Y: by}
}

func (s *Stage) ClampedBlockPosition(position rl.Vector2) (common.BlockPosition, bool) {
	bx := int(position.X / float32(s.BlockWidth))
	by := int(position.Y / float32(s.BlockHeight))

	x, xi := utils.ClampInside(bx, 0, s.Width-1)
	y, yi := utils.ClampInside(by, 0, s.Height-1)

	return common.NewBlockPosition(x, y), xi && yi
}

// VisitBlock stores the visited block at position and returns the block it
// replaced. The replaced block is nil when the cell was empty.
func (s *Stage) VisitBlock(block *ecs.Entity, position common.BlockPosition) *ecs.Entity {
	if old, ok := s.GetBlockAtPosition(position); ok {
		fmt.Printf("Block at position %d,%d changed from %s", position.X, position.Y, types.EntityTypeName(old.Type))
	}

	replaced := s.BlockMap.SetBlock(block, position)
	fmt.Printf(" to %s \n", types.EntityTypeName(block.Type))
	return replaced
}

func (s *Stage) ActivateMagicWall() {
	if !s.MagicWallActive {
		s.MagicWallActive = true
		s.MagicWallTimer = s.MagicWallDuration
		fmt.Println("Magic wall activated!")
	}
}

func (s *Stage) UpdateMagicWall(deltaTime float32) {
	if s.MagicWallActive {
		s.MagicWallTimer -= deltaTime
		if s.MagicWallTimer <= 0 {
			s.MagicWallActive = false
			s.MagicWallTimer = 0
			fmt.Println("Magic wall expired!")
		}
	}
}

func (s *Stage) IsMagicWallActive() bool {
	return s.MagicWallActive
}

func (s *Stage) CheckCharacteristics(position common.BlockPosition, character common.Characteristics) bool {
	if block, ok := s.GetBlock(position.X, position.Y); ok {
		if component, ok := block.Component[components.Characteristic](); ok {
			if component.Has(character) {
				return true
			}
		}
	}

	if entity, ok := s.GetEntityAtPosition(position); ok {
		if component, ok := entity.Component[components.Characteristic](); ok {
			return component != nil && component.Has(character)
		}
	}

	return false
}

func (s *Stage) CheckObstacle(world *ecs.World, position common.BlockPosition, collider *components.Collider) bool {
	if block, ok := s.GetBlock(position.X, position.Y); ok {
		if blockCollider, ok := block.Component[components.Collider](); ok {
			obstructs, _ := collider.Collide(blockCollider)
			if obstructs {
				return true
			}
		}
	}

	if entity, ok := s.GetEntityAtPosition(position); ok {
		if entCharacter, entCollider, ok := entity.ComponentTuple[components.Characteristic, components.Collider](); ok {
			if entCharacter.Has(common.Falling) {
				return false
			}

			obstructs, _ := collider.Collide(entCollider)
			if obstructs {
				return true
			}
		}
	}

	return false
}

func (s *Stage) CheckPositionOccupied(position common.BlockPosition) bool {
	if !s.CheckBlockAtPosition(types.EntityVoid, position) {
		return true
	}

	return s.GetEntity(position) != nil
}

func (s *Stage) WriteTo(w ecs.Writer) error {
	w.StartSection("stage", StageVersion)
	w.WriteString("Name", s.Name, false)
	w.WriteInt("Saved Entities", s.SavedEntities, false)

	s.MapSize.WriteTo(w)

	w.StartSection("enter position", StageVersion)
	w.WriteInt("X", s.EnterPosition.X, false)
	w.WriteInt("Y", s.EnterPosition.Y, false)

	w.StartSection("exit position", StageVersion)
	w.WriteInt("X", s.ExitPosition.X, false)
	w.WriteInt("Y", s.ExitPosition.Y, false)

	w.StartSection("exit condition", StageVersion)
	w.WriteBool("Condition", s.ExitCondition, false)

	w.StartSection("diamonds", StageVersion)
	w.WriteInt("Required", s.DiamondsRequired, false)
	w.WriteInt("Points", s.DiamondPoints, false)
	w.WriteInt("Bonus Points", s.DiamondBonusPoints, false)

	w.StartSection("time", StageVersion)
	w.WriteInt("Limit", s.TimeLimit, false)
	w.WriteFloat("Remaining", s.TimeRemaining, false)
	w.WriteBool("Expired", s.TimeExpired, false)

	w.StartSection("magic wall", StageVersion)
	w.WriteBool("Active", s.MagicWallActive, false)
	w.WriteFloat("Diration", s.MagicWallDuration, false)
	w.WriteFloat("Timer", s.MagicWallTimer, false)

	s.counters.WriteTo(w)

	return nil
}

func (s *Stage) ReadFrom(r ecs.Reader) error {
	ver := r.ConsumeSection("stage")

	if err := ecs.WithNonDefaultValue(r.ReadString, func(name string) {
		s.Name = name
	}); err != nil {
		return err
	}

	if ver >= 2 {
		if err := ecs.WithNonDefaultValue(r.ReadInt, func(ents int) {
			s.SavedEntities = ents
		}); err != nil {
			return err
		}
	}

	if err := s.MapSize.ReadFrom(r); err != nil {
		return err
	}

	if s.BlockMap.Width != s.MapSize.Width || s.BlockMap.Height != s.MapSize.Height {
		s.BlockMap = NewBlockMap(s.MapSize)
	}

	if s.EntityMap.Width != s.MapSize.Width || s.EntityMap.Height != s.MapSize.Height {
		s.EntityMap = NewEntityMap(s.MapSize)
	}

	r.ConsumeSection("enter position")
	if err := ecs.WithNonDefaultValue(r.ReadInt, func(x int) {
		s.EnterPosition.X = x
	}); err != nil {
		return err
	}
	if err := ecs.WithNonDefaultValue(r.ReadInt, func(y int) {
		s.EnterPosition.Y = y
	}); err != nil {
		return err
	}

	r.ConsumeSection("exit position")
	if err := ecs.WithNonDefaultValue(r.ReadInt, func(x int) {
		s.ExitPosition.X = x
	}); err != nil {
		return err
	}
	if err := ecs.WithNonDefaultValue(r.ReadInt, func(y int) {
		s.ExitPosition.Y = y
	}); err != nil {
		return err
	}

	r.ConsumeSection("exit condition")
	if err := ecs.WithNonDefaultValue(r.ReadBool, func(exitCondition bool) {
		s.ExitCondition = exitCondition
	}); err != nil {
		return err
	}

	r.ConsumeSection("diamonds")
	if err := ecs.WithNonDefaultValue(r.ReadInt, func(diamondsRequired int) {
		s.DiamondsRequired = diamondsRequired
	}); err != nil {
		return err
	}
	if err := ecs.WithNonDefaultValue(r.ReadInt, func(diamondPoints int) {
		s.DiamondPoints = diamondPoints
	}); err != nil {
		return err
	}
	if err := ecs.WithNonDefaultValue(r.ReadInt, func(diamondBonusPoints int) {
		s.DiamondBonusPoints = diamondBonusPoints
	}); err != nil {
		return err
	}

	r.ConsumeSection("time")
	if err := ecs.WithNonDefaultValue(r.ReadInt, func(timeLimit int) {
		s.TimeLimit = timeLimit
	}); err != nil {
		return err
	}
	if err := ecs.WithNonDefaultValue(r.ReadFloat, func(timeRemaining float32) {
		s.TimeRemaining = timeRemaining
	}); err != nil {
		return err
	}
	if err := ecs.WithNonDefaultValue(r.ReadBool, func(timeExpired bool) {
		s.TimeExpired = timeExpired
	}); err != nil {
		return err
	}

	r.ConsumeSection("magic wall")
	if err := ecs.WithNonDefaultValue(r.ReadBool, func(magicWallActive bool) {
		s.MagicWallActive = magicWallActive
	}); err != nil {
		return err
	}
	if err := ecs.WithNonDefaultValue(r.ReadFloat, func(magicWallDuration float32) {
		s.MagicWallDuration = magicWallDuration
	}); err != nil {
		return err
	}
	if err := ecs.WithNonDefaultValue(r.ReadFloat, func(magicWallTimer float32) {
		s.MagicWallTimer = magicWallTimer
	}); err != nil {
		return err
	}

	s.counters.ReadFrom(r)

	return nil
}
