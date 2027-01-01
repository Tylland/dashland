package systems

import (
	"github.com/tylland/dashland/internal/common"
	"github.com/tylland/dashland/internal/components"
	"github.com/tylland/dashland/internal/ecs"
	"github.com/tylland/dashland/internal/game"
	"github.com/tylland/dashland/internal/game/types"
)

type InteractionSystem struct{}

func NewInteractionSystem() *InteractionSystem {
	return &InteractionSystem{}
}

func (s *InteractionSystem) Update(world *ecs.World, deltaTime float32) {
	for _, event := range world.Events() {
		if event == nil || event.Name != "entityinteraction" {
			continue
		}

		s.handleEntityInteraction(world, event.Data.(*game.EntityInteractionEvent))
	}
}

func (s *InteractionSystem) handleEntityInteraction(world *ecs.World, interaction *game.EntityInteractionEvent) {
	actor, target := interaction.Entity1, interaction.Entity2

	if actor.Type == types.EntityAmoeba &&
		(target.Type == types.EntityFirefly || target.Type == types.EntityButterfly) {
		return
	}

	if actor.Type == types.EntityPlayer && target.Type == types.EntityExitDoor {
		if door, ok := target.Component[components.Door](); ok && door.State == components.DoorClosed {
			door.State = components.DoorOpen
			if sprite, ok := target.Component[components.Sprite](); ok {
				sprite.UpdateFrame(uint(door.State))
			}

			world.AddEvent("stagechange", game.NewStageChangeEvent(door.Stage, door.Position))
			return
		}
	}

	if damage, ok := actor.Component[components.Damage](); ok {
		if health, ok := target.Component[components.Health](); ok {
			world.AddEvent("damage", game.NewDamageEvent(actor, target, damage, health))
			return
		}
	}

	if character, ok := actor.Component[components.Characteristic](); ok && character.Has(common.CanCollect) {
		if _, ok := target.Component[components.Collectable](); ok {
			world.AddEvent("collect", game.NewCollectEvent(actor, target))
		}
	}
}
