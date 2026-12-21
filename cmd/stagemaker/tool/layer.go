package tool

import (
	"github.com/tylland/dashland/internal/ecs"
	"github.com/tylland/dashland/internal/game/types"
)

type Layer uint8

const (
	LayerBlocks Layer = iota + 1
	LayerEntities
)

func LayerForEntityType(entityType ecs.EntityType) Layer {
	if types.EntityCategory(entityType) == types.EntityCategoryBlock {
		return LayerBlocks
	}

	return LayerEntities
}

func LayerForTarget(target *Target) Layer {
	if target == nil {
		return 0
	}
	if target.Kind == TargetBlock {
		return LayerBlocks
	}

	return LayerEntities
}

func CanEditLayer(active, candidate Layer, visible bool) bool {
	return active == candidate && visible
}
