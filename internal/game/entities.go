package game

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/tylland/dashland/internal/common"
	"github.com/tylland/dashland/internal/components"
	"github.com/tylland/dashland/internal/ecs"
	"github.com/tylland/dashland/internal/game/entity"
	"github.com/tylland/dashland/internal/game/types"
)

type EntityCounters struct {
	Counters map[string]int
}

func NewEntityCounters() *EntityCounters {
	return &EntityCounters{Counters: make(map[string]int)}
}

func (ec *EntityCounters) Prefix(prefix string) int {
	ec.Counters[prefix]++

	return ec.Counters[prefix]
}

func (ec *EntityCounters) Type(entityType ecs.EntityType) int {
	return ec.Prefix(types.EntityTypeName(entityType))
}

func (ec *EntityCounters) Reset() {
	ec.Counters = make(map[string]int)
}

func (ec *EntityCounters) WriteTo(w ecs.Writer) error {
	w.StartSection("counters", 1)

	w.WriteInt("Count", len(ec.Counters), false)

	for k, v := range ec.Counters {
		w.WriteString("Key", k, false)
		w.WriteInt("Value", v, false)
	}

	return nil
}

func (ec *EntityCounters) ReadFrom(r ecs.Reader) error {
	r.ConsumeSection("counters")

	ec.Reset()

	count, _, err := r.ReadInt()

	if err != nil {
		return err
	}

	for i := 0; i < count; i++ {
		key, _, _ := r.ReadString()
		val, _, _ := r.ReadInt()
		ec.Counters[key] = val
	}

	return nil
}

var EntityIdCounters *EntityCounters = NewEntityCounters()

func NewEntityId(prefix string) ecs.EntityID {
	count := EntityIdCounters.Prefix(prefix)

	return ecs.EntityID(fmt.Sprintf("%s-%d", prefix, count))
}

func NewEntityHeader(entityType ecs.EntityType) *ecs.EntityHeader {
	prefix := types.EntityTypeName(entityType)
	count := EntityIdCounters.Prefix(prefix)

	return ecs.NewEntityHeader(ecs.EntityID(fmt.Sprintf("%s-%d", prefix, count)), entityType, types.EntityCategory(entityType))
}

func NewEntity(header *ecs.EntityHeader, world *ecs.World, stage *Stage, bpos common.BlockPosition) (*ecs.Entity, error) {
	ent, name, err := newEntity(header, stage.MapSize, bpos, stage.GetPosition(bpos))

	if err == nil {
		if name == nil {
			world.AddEntity(ent)
		} else {
			world.AddEntityNamed(*name, ent)
			character, _ := ent.Component[components.Characteristic]()
			fmt.Printf("Player character: %s", character.String())

		}
	}

	return ent, err
}

func newEntity(header *ecs.EntityHeader, size common.MapSize, bpos common.BlockPosition, pos rl.Vector2) (*ecs.Entity, *string, error) {
	switch header.Type {
	case types.EntityVoid:
		return entity.NewVoidBlock(header, size, bpos, pos), nil, nil
	case types.EntitySoil:
		return entity.NewSoilBlock(header, size, bpos, pos), nil, nil
	case types.EntityWall:
		return entity.NewWallBlock(header, size, bpos, pos), nil, nil
	case types.EntityBedrock:
		return entity.NewBedrockBlock(header, size, bpos, pos), nil, nil
	case types.EntityDiamond:
		return entity.NewDiamond(header, size, bpos, pos), nil, nil
	case types.EntityBoulder:
		return entity.NewBoulder(header, size, bpos, pos), nil, nil
	case types.EntityExplosion:
		return entity.NewExplosion(header, size, bpos, pos), nil, nil
	case types.EntityMagicWall:
		return entity.NewMagicWall(header, size, bpos, pos), nil, nil
	case types.EntityExitDoor:
		return entity.NewExitDoor(header, size, bpos, pos, "", bpos), nil, nil
	case types.EntityFirefly:
		return entity.NewFirefly(header, size, bpos, pos), nil, nil
	case types.EntityButterfly:
		return entity.NewButterfly(header, size, bpos, pos), nil, nil
	case types.EntityPlayer:
		return entity.NewPlayer(header, size, bpos, pos), new("player"), nil
	default:
		return nil, nil, fmt.Errorf("%q (%d) is unknown EntityType", types.EntityTypeName(header.Type), int(header.Type))
	}
}

func NewEntityAndHeader(entityType ecs.EntityType, world *ecs.World, stage *Stage, blockPosition common.BlockPosition) (*ecs.Entity, error) {
	header := NewEntityHeader(entityType)
	return NewEntity(header, world, stage, blockPosition)
}

func NewFlash(world *ecs.World) *ecs.Entity {
	entity := ecs.NewEntity(NewEntityHeader(types.EntityFlash))

	entity.AddComponent(components.NewFlash())
	entity.AddComponent(components.NewLifetime(0.1))

	world.AddEntity(entity)

	return entity
}
