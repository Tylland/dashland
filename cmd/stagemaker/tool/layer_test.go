package tool

import (
	"testing"

	"github.com/tylland/dashland/internal/ecs"
	"github.com/tylland/dashland/internal/game/types"
)

func TestLayerForEntityTypeUsesStageMaps(t *testing.T) {
	tests := []struct {
		name       string
		entityType ecs.EntityType
		want       Layer
	}{
		{name: "block", entityType: types.EntityWall, want: LayerBlocks},
		{name: "enemy", entityType: types.EntityFirefly, want: LayerEntities},
		{name: "object", entityType: types.EntityPlayer, want: LayerEntities},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := LayerForEntityType(tt.entityType); got != tt.want {
				t.Fatalf("LayerForEntityType() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCanEditLayerRequiresActiveAndVisible(t *testing.T) {
	tests := []struct {
		name      string
		active    Layer
		candidate Layer
		visible   bool
		want      bool
	}{
		{name: "active visible", active: LayerBlocks, candidate: LayerBlocks, visible: true, want: true},
		{name: "hidden", active: LayerBlocks, candidate: LayerBlocks, visible: false, want: false},
		{name: "inactive", active: LayerEntities, candidate: LayerBlocks, visible: true, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CanEditLayer(tt.active, tt.candidate, tt.visible); got != tt.want {
				t.Fatalf("CanEditLayer() = %v, want %v", got, tt.want)
			}
		})
	}
}
