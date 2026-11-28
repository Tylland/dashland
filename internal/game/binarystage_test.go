package game

import (
	"path/filepath"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/tylland/dashland/internal/common"
	"github.com/tylland/dashland/internal/components"
	"github.com/tylland/dashland/internal/ecs"
	"github.com/tylland/dashland/internal/game/types"
)

func TestBinaryStageWriterFlushesFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "stage.bin")
	source := NewStage("flush-test", common.NewMapSize(2, 2, 32, 32))
	position := common.NewBlockPosition(1, 1)
	entity := ecs.NewEntity(ecs.NewEntityHeader("boulder-test", types.EntityBoulder, types.EntityCategoryObject))
	entity.AddComponent(components.NewPosition(position, rl.NewVector2(32, 32)))
	source.SetEntity(entity, position)

	if _, err := NewBinaryStageWriter(path).Write(source); err != nil {
		t.Fatalf("write stage: %v", err)
	}

	reader, err := NewBinaryFileReader(path)
	if err != nil {
		t.Fatalf("open stage: %v", err)
	}
	defer reader.Close()

	if err := source.ReadFrom(reader); err != nil {
		t.Fatalf("read stage header: %v", err)
	}

	if source.SavedEntities != 1 {
		t.Fatalf("saved entity count = %d, want 1", source.SavedEntities)
	}

	header, err := reader.Peek[ecs.EntityHeader]()
	if err != nil {
		t.Fatalf("read saved entity header: %v", err)
	}
	if header.ID != entity.ID {
		t.Errorf("saved entity ID = %q, want %q", header.ID, entity.ID)
	}
}
