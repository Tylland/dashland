package game

import (
	"github.com/tylland/dashland/internal/common"
	"github.com/tylland/dashland/internal/components"
	"github.com/tylland/dashland/internal/ecs"
)

type EntityInteractionEvent struct {
	Entity1 *ecs.Entity
	Entity2 *ecs.Entity
}

func NewEntityInteractionEvent(e1 *ecs.Entity, e2 *ecs.Entity) *EntityInteractionEvent {
	return &EntityInteractionEvent{
		Entity1: e1,
		Entity2: e2,
	}
}

type EntityEvent struct {
	Actor  *ecs.Entity
	Target *ecs.Entity
}

func NewEntityEvent(actor *ecs.Entity, target *ecs.Entity) *EntityEvent {
	return &EntityEvent{
		Actor:  actor,
		Target: target,
	}
}

type BlockObstructedEvent struct {
	Block  *ecs.Entity
	Entity *ecs.Entity
}

func NewBlockObstructedEvent(block *ecs.Entity, entity *ecs.Entity) *BlockObstructedEvent {
	return &BlockObstructedEvent{
		Block:  block,
		Entity: entity,
	}
}

type BlockInteractionEvent struct {
	Block  *ecs.Entity
	Entity *ecs.Entity
}

func NewBlockInteractionEvent(block *ecs.Entity, entity *ecs.Entity) *BlockInteractionEvent {
	return &BlockInteractionEvent{
		Block:  block,
		Entity: entity,
	}
}

type PlayerInteractionEvent struct {
	world          *ecs.World
	Player         *ecs.Entity
	Entity         *ecs.Entity
	EntityPosition *components.Position
	EntityFalling  bool
}

func NewPlayerInteractionEvent(world *ecs.World, player *ecs.Entity, entity *ecs.Entity, entityPosition *components.Position, entityFalling bool) *PlayerInteractionEvent {
	return &PlayerInteractionEvent{
		world:          world,
		Player:         player,
		Entity:         entity,
		EntityPosition: entityPosition,
		EntityFalling:  entityFalling,
	}
}

type CollectEvent struct {
	Collector   *ecs.Entity
	Collectable *ecs.Entity
}

func NewCollectEvent(collector *ecs.Entity, collectable *ecs.Entity) *CollectEvent {
	return &CollectEvent{
		Collector:   collector,
		Collectable: collectable,
	}
}

type DamageEvent struct {
	Source *ecs.Entity
	Target *ecs.Entity
	Damage *components.Damage
	Health *components.Health
}

func NewDamageEvent(source *ecs.Entity, target *ecs.Entity, damage *components.Damage, health *components.Health) *DamageEvent {
	return &DamageEvent{
		Source: source,
		Target: target,
		Damage: damage,
		Health: health,
	}
}

type StageChangeEvent struct {
	Stage    string
	Position common.BlockPosition
}

func NewStageChangeEvent(stage string, position common.BlockPosition) *StageChangeEvent {
	return &StageChangeEvent{Stage: stage, Position: position}
}

type ExitOpenEvent struct {
}

func NewExitOpenEvent() *ExitOpenEvent {
	return &ExitOpenEvent{}
}

type StageExpiredEvent struct{}

func NewStageExpiredEvent() *StageExpiredEvent {
	return &StageExpiredEvent{}
}

type TimeoutDeathEvent struct{}

func NewTimeoutDeathEvent() *TimeoutDeathEvent {
	return &TimeoutDeathEvent{}
}
