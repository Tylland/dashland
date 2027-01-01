package systems

import (
	"testing"

	"github.com/tylland/dashland/internal/common"
	"github.com/tylland/dashland/internal/components"
	"github.com/tylland/dashland/internal/ecs"
	"github.com/tylland/dashland/internal/game"
	"github.com/tylland/dashland/internal/game/types"
	"github.com/tylland/dashland/specs"
)

var world *ecs.World
var actor *ecs.Entity
var target *ecs.Entity

func World() *specs.StepResult {
	res := specs.NewStepResult("brave new world")

	world = ecs.NewWorld()

	return res.Success()
}

func interactionTestEntity(id string, entityType ecs.EntityType, components ...ecs.Component) *ecs.Entity {
	entity := ecs.NewEntity(ecs.NewEntityHeader(ecs.EntityID(id), entityType, 0))
	for _, component := range components {
		entity.AddComponent(component)
	}
	return entity
}

func Actor(id string, entityType ecs.EntityType, components ...ecs.Component) *specs.StepResult {
	res := specs.NewStepResult("%s is actor", types.EntityTypeName(entityType))

	actor = interactionTestEntity(id, entityType, components...)

	return res.Success()
}

func Target(id string, entityType ecs.EntityType, components ...ecs.Component) *specs.StepResult {
	res := specs.NewStepResult("%s is target", types.EntityTypeName(entityType))

	target = interactionTestEntity(id, entityType, components...)

	return res.Success()
}

func InteractionOccurs() *specs.StepResult {
	res := specs.NewStepResult("interaction occurs")

	world.AddEvent("entityinteraction", game.NewEntityInteractionEvent(actor, target))
	NewInteractionSystem().Update(world, 0)

	return res.Success()
}

func DamageEventIsEmited() *specs.StepResult {
	res := specs.NewStepResult("damage event is emited")

	damages := world.EventsOf[game.DamageEvent]()

	if len(damages) == 0 {
		return res.WithErrorf("expected damage event")
	}

	for _, damage := range damages {
		if damage.Source != actor || damage.Target != target {
			return res.WithErrorf("damage event has source %p and target %p, want %p and %p", damage.Source, damage.Target, actor, target)
		}
	}

	return res.Success()
}

func CollectEventIsEmited() *specs.StepResult {
	res := specs.NewStepResult("collect event is emited")

	collects := world.EventsOf[game.CollectEvent]()

	if len(collects) == 0 {
		return res.WithErrorf("expected damage event")
	}

	for _, collect := range collects {
		if collect.Collector != actor || collect.Collectable != target {
			return res.WithErrorf("collect event has collector %s and collectable %s, want %s and %s", collect.Collector.ID, collect.Collectable.ID, actor.ID, target.ID)
		}
	}

	return res.Success()
}

func ExitDoorIsOpened() *specs.StepResult {
	res := specs.NewStepResult("exit door is opened")

	door, ok := target.Component[components.Door]()
	if !ok || door.State != components.DoorOpen {
		return res.WithErrorf("expected exit door to be open")
	}

	return res.Success()
}

func StageChangeEventIsEmitted() *specs.StepResult {
	res := specs.NewStepResult("stage change event is emitted")

	changes := world.EventsOf[game.StageChangeEvent]()
	if len(changes) == 0 {
		return res.WithErrorf("expected stagechange event")
	}

	change := changes[0]
	if change.Stage != "next" || change.Position != common.NewBlockPosition(2, 3) {
		return res.WithErrorf("stage change = %q at %v, want %q at %v", change.Stage, change.Position, "next", common.NewBlockPosition(2, 3))
	}

	return res.Success()
}

func TestInteractionSystemEmitsDamageEvent(t *testing.T) {
	specs.NewScenario(t).
		Given(World()).
		Given(Actor("actor", types.EntityBoulder, components.NewDamage(1))).
		Given(Target("target", types.EntityFirefly, components.NewHealth(1))).
		When(InteractionOccurs()).
		Then(DamageEventIsEmited()).
		Execute()
}

func TestInteractionSystemEmitsCollectEvent(t *testing.T) {
	specs.NewScenario(t).
		Given(World()).
		Given(Actor("actor", types.EntityPlayer, components.NewCharacteristics(common.CanCollect))).
		Given(Target("target", types.EntityDiamond, components.NewCollectable("diamond", 1))).
		When(InteractionOccurs()).
		Then(CollectEventIsEmited()).
		Execute()
}

func TestInteractionSystemOpensExitDoor(t *testing.T) {
	specs.NewScenario(t).
		Given(World()).
		Given(Actor("player", types.EntityPlayer)).
		Given(Target("door", types.EntityExitDoor, components.NewDoor("next", common.NewBlockPosition(2, 3), components.DoorClosed))).
		When(InteractionOccurs()).
		Then(ExitDoorIsOpened()).
		And(StageChangeEventIsEmitted()).
		Execute()
}
