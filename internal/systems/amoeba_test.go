package systems

import (
	"testing"

	"github.com/tylland/dashland/internal/common"
	"github.com/tylland/dashland/internal/ecs"
	"github.com/tylland/dashland/internal/game"
	"github.com/tylland/dashland/internal/game/types"
	"github.com/tylland/dashland/specs"
)

var (
	stage  *game.Stage
	system *AmoebaSystem
)

func Stage(name string, w, h int) *specs.StepResult {
	sr := specs.NewStepResult("stage %q %dx%d", name, w, h)

	stage = game.NewStage("test", common.NewMapSize(3, 3, 32, 32))

	return sr.Success()
}

func BlockAtPos(entityType ecs.EntityType, x, y int) *specs.StepResult {
	sr := specs.NewStepResult("%s block at %d, %d", types.EntityTypeName(entityType), x, y)

	block := ecs.NewEntity(ecs.NewEntityHeader("block", entityType, types.EntityCategoryBlock))

	stage.SetBlock(block, common.NewBlockPosition(x, y))

	return sr.Success()
}

func EntityAtPos(et ecs.EntityType, x, y int) *specs.StepResult {
	sr := specs.NewStepResult("%s entity at %d, %d", types.EntityTypeName(et), x, y)

	position := common.NewBlockPosition(x, y)

	if entity, err := game.NewEntityAndHeader(et, ecs.NewWorld(), stage, position); err == nil {
		stage.SetEntity(entity, position)
	} else {
		return sr.WithError(err)
	}

	return sr.Success()
}

func AmoebaGrowing() *specs.StepResult {
	sr := specs.NewStepResult("amoeba tries growing")

	system = &AmoebaSystem{stage: stage}

	return sr.Success()
}

func CanGrowToPos(x, y int) *specs.StepResult {
	sr := specs.NewStepResult("amoeba can grow to %d, %d", x, y)

	pos := common.NewBlockPosition(x, y)

	if !system.canGrowInto(pos) {
		etn := "-"

		if block, ok := stage.GetBlockAtPosition(pos); ok {
			etn = types.EntityTypeName(block.Type)
		}

		return sr.WithErrorf("expected amoeba to grow into %s", etn)
	}

	return sr.Success()
}

func CanNotGrowToPos(x, y int) *specs.StepResult {
	sr := specs.NewStepResult("amoeba can not grow to %d, %d", x, y)

	pos := common.NewBlockPosition(x, y)

	if system.canGrowInto(pos) {
		etn := "-"

		if block, ok := stage.GetBlockAtPosition(pos); ok {
			etn = types.EntityTypeName(block.Type)
		}

		return sr.WithErrorf("expected amoeba not to grow into %s", etn)
	}

	return sr.Success()
}

func TestAmoebaCanGrowIntoVoidOrSoil(t *testing.T) {
	specs.NewScenario(t).
		Given(Stage("test", 3, 3)).
		And(BlockAtPos(types.EntityVoid, 1, 1)).
		And(BlockAtPos(types.EntitySoil, 2, 1)).
		When(AmoebaGrowing()).
		Then(CanGrowToPos(1, 1)).
		And(CanGrowToPos(2, 1)).
		Execute()
}

func TestAmoebaCannotGrowIntoOccupiedOrOutOfBoundsCell(t *testing.T) {
	specs.NewScenario(t).
		Given(Stage("test", 3, 3)).
		And(BlockAtPos(types.EntityVoid, 1, 1)).
		And(EntityAtPos(types.EntityBoulder, 1, 1)).
		When(AmoebaGrowing()).
		Then(CanNotGrowToPos(1, 1)).
		And(CanNotGrowToPos(-1, 1)).
		Execute()
}

func TestAmoebaCannotGrowIntoSolidBlock(t *testing.T) {
	specs.NewScenario(t).
		Given(Stage("test", 3, 3)).
		And(BlockAtPos(types.EntityWall, 1, 1)).
		When(AmoebaGrowing()).
		Then(CanNotGrowToPos(1, 1)).
		Execute()
}
