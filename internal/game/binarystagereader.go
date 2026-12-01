package game

import (
	"fmt"
	"time"

	"github.com/tylland/dashland/internal/common"
	"github.com/tylland/dashland/internal/components"
	"github.com/tylland/dashland/internal/ecs"
	"github.com/tylland/dashland/internal/game/types"
)

type BinaryStageReader struct {
	fileName string
	world    *ecs.World
}

func NewBinaryStageReader(fileName string, world *ecs.World) *BinaryStageReader {
	return &BinaryStageReader{fileName: fileName, world: world}
}

func (r *BinaryStageReader) Read() (*Stage, *StageFileResult, error) {
	start := time.Now()
	count := NewEntityCounter()

	stage := NewStage("", common.NewMapSize(30, 20, 32, 32))

	reader, err := NewBinaryFileReader(r.fileName)

	if err != nil {
		return nil, nil, err
	}

	if err := stage.ReadFrom(reader); err != nil {
		return nil, nil, fmt.Errorf("reading stage %q from %q: %w", stage.Name, r.fileName, err)
	}

	for i := 0; i < stage.SavedEntities; i++ {
		blockPosition := common.NewBlockPosition(0, 0)

		header, err := reader.Peek[ecs.EntityHeader]()

		if err != nil {
			return nil, nil, err
		}

		entity, err := NewEntity(header, r.world, stage, blockPosition)
		if err != nil {
			return nil, nil, fmt.Errorf("creating block %q from %q: %w", types.EntityTypeName(header.Type), r.fileName, err)
		}

		if err := entity.ReadFrom(reader); err != nil {
			r.world.RemoveEntity(entity)
			return nil, nil, fmt.Errorf("reading entity %q from %q: %w", types.EntityTypeName(header.Type), r.fileName, err)
		}

		if position, ok := entity.Component[components.Position](); ok {
			if header.Category == types.EntityCategoryBlock {
				stage.SetBlock(entity, position.CurrentBlockPosition)
			} else {
				stage.SetEntity(entity, position.CurrentBlockPosition)
			}
		}

		stage.counter.Observe(header.ID)
		count.Type(header.Type)
	}

	res := NewStageFileResult()

	res.AddMessage("\nReading stage %q from file %q\n", stage.Name, r.fileName)
	res.AddCounters(count)
	res.AddMessage("Elapsed time %s\n\n", time.Since(start))

	return stage, res, nil
}
