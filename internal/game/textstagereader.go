package game

import (
	"fmt"
	"path/filepath"
	"time"

	"github.com/tylland/dashland/internal/common"
	"github.com/tylland/dashland/internal/components"
	"github.com/tylland/dashland/internal/ecs"
	"github.com/tylland/dashland/internal/game/types"
)

type TextStageReader struct {
	path  string
	world *ecs.World
}

func NewTextStageReader(path string, world *ecs.World) *TextStageReader {
	return &TextStageReader{path: path, world: world}
}

func (r *TextStageReader) Read() (*Stage, *StageFileResult, error) {
	start := time.Now()
	count := NewEntityCounter()

	stage := NewStage("", common.NewMapSize(30, 20, 32, 32))

	reader, err := NewTextFileReader(r.path + "/" + "stage.txt")

	if err != nil {
		return nil, nil, err
	}

	if err := stage.ReadFrom(reader); err != nil {
		return nil, nil, fmt.Errorf("reading stage from %q: %w", r.path, err)
	}

	//reader.Close()

	fileNames, err := filepath.Glob(filepath.Join(r.path, "*.entity.txt"))

	if err != nil {
		return nil, nil, err
	}

	for _, fileName := range fileNames {
		blockPosition := common.NewBlockPosition(0, 0)

		reader, err := NewTextFileReader(fileName)

		if err != nil {
			return nil, nil, err
		}

		header, err := reader.Peek[ecs.EntityHeader]()

		if err != nil {
			return nil, nil, err
		}

		entity, err := NewEntity(header, r.world, stage, blockPosition)
		if err != nil {
			return nil, nil, fmt.Errorf("creating block %q from %q: %w", types.EntityTypeName(header.Type), fileName, err)
		}
		if err := entity.ReadFrom(reader); err != nil {
			r.world.RemoveEntity(entity)
			return nil, nil, fmt.Errorf("reading entity %q from %q: %w", types.EntityTypeName(header.Type), fileName, err)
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

	res.AddMessage("\nLoading stage %q from directory %q\n", stage.Name, r.path)
	res.AddCounters(count)
	res.AddMessage("Elapsed time %s\n\n", time.Since(start))

	return stage, res, nil
}
