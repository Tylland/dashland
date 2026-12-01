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
	counter            *EntityCounter
}

func NewStage(name string, size common.MapSize) *Stage {
	return &Stage{Name: name,
		MapSize:           size,
		BlockMap:          NewBlockMap(size),
		EntityMap:         NewEntityMap(size),
		MagicWallDuration: 20.0,
		counter:           NewEntityCounter(),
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

func (s *Stage) NewEntityHeader(entityType ecs.EntityType) *ecs.EntityHeader {
	return ecs.NewEntityHeader(s.counter.NewID(entityType), entityType, types.EntityCategory(entityType))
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

	s.counter.WriteTo(w)

	return nil
}

func (s *Stage) ReadFrom(r ecs.Reader) error {
	ver := r.ConsumeSection("stage")

	if name, def, err := r.ReadString(); err == nil && !def {
		s.Name = name
	}

	if ver >= 2 {
		if ents, def, err := r.ReadInt(); err == nil && !def {
			s.SavedEntities = ents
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
	if x, def, err := r.ReadInt(); err != nil {
		return err
	} else if !def {
		s.EnterPosition.X = x
	}
	if y, def, err := r.ReadInt(); err != nil {
		return err
	} else if !def {
		s.EnterPosition.Y = y
	}

	r.ConsumeSection("exit position")
	if x, def, err := r.ReadInt(); err != nil {
		return err
	} else if !def {
		s.ExitPosition.X = x
	}
	if y, def, err := r.ReadInt(); err != nil {
		return err
	} else if !def {
		s.ExitPosition.Y = y
	}

	r.ConsumeSection("exit condition")
	if exitCondition, def, err := r.ReadBool(); err != nil {
		return err
	} else if !def {
		s.ExitCondition = exitCondition
	}

	r.ConsumeSection("diamonds")
	if diamondsRequired, def, err := r.ReadInt(); err != nil {
		return err
	} else if !def {
		s.DiamondsRequired = diamondsRequired
	}
	if diamondPoints, def, err := r.ReadInt(); err != nil {
		return err
	} else if !def {
		s.DiamondPoints = diamondPoints
	}
	if diamondBonusPoints, def, err := r.ReadInt(); err != nil {
		return err
	} else if !def {
		s.DiamondBonusPoints = diamondBonusPoints
	}

	r.ConsumeSection("time")
	if timeLimit, def, err := r.ReadInt(); err != nil {
		return err
	} else if !def {
		s.TimeLimit = timeLimit
	}
	if timeRemaining, def, err := r.ReadFloat(); err != nil {
		return err
	} else if !def {
		s.TimeRemaining = timeRemaining
	}
	if timeExpired, def, err := r.ReadBool(); err != nil {
		return err
	} else if !def {
		s.TimeExpired = timeExpired
	}

	r.ConsumeSection("magic wall")
	if magicWallActive, def, err := r.ReadBool(); err != nil {
		return err
	} else if !def {
		s.MagicWallActive = magicWallActive
	}
	if magicWallDuration, def, err := r.ReadFloat(); err != nil {
		return err
	} else if !def {
		s.MagicWallDuration = magicWallDuration
	}
	if magicWallTimer, def, err := r.ReadFloat(); err != nil {
		return err
	} else if !def {
		s.MagicWallTimer = magicWallTimer
	}

	return s.counter.ReadFrom(r)
}
