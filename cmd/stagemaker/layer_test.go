package main

import (
	"testing"

	"github.com/tylland/dashland/cmd/stagemaker/tool"
	"github.com/tylland/dashland/internal/common"
	"github.com/tylland/dashland/internal/game/types"
	"github.com/tylland/dashland/internal/gui"
)

func TestSetActiveLayerSelectsFirstPaletteItemInLayer(t *testing.T) {
	ws := &StageMakerWorkspace{
		entities: []*gui.EntityItem{
			{Type: types.EntityBedrock},
			{Type: types.EntityDiamond},
			{Type: types.EntityFirefly},
		},
		layerVisible: map[tool.Layer]bool{tool.LayerBlocks: true, tool.LayerEntities: true},
	}

	ws.SetActiveLayer(tool.LayerEntities)
	if ws.ActiveLayer() != tool.LayerEntities || ws.selectedEntity != 1 {
		t.Fatalf("active layer/entity = %v/%d, want Entities/1", ws.ActiveLayer(), ws.selectedEntity)
	}

	ws.SetActiveLayer(tool.LayerBlocks)
	if ws.ActiveLayer() != tool.LayerBlocks || ws.selectedEntity != 0 {
		t.Fatalf("active layer/entity = %v/%d, want Blocks/0", ws.ActiveLayer(), ws.selectedEntity)
	}
}

func TestSelectEntityActivatesItsMapLayer(t *testing.T) {
	ws := &StageMakerWorkspace{
		entities: []*gui.EntityItem{
			{Type: types.EntityBedrock},
			{Type: types.EntityDiamond},
			{Type: types.EntityFirefly},
		},
		layerVisible: map[tool.Layer]bool{tool.LayerBlocks: true, tool.LayerEntities: true},
	}

	ws.SelectEntity(2)
	if ws.ActiveLayer() != tool.LayerEntities || ws.selectedEntity != 2 {
		t.Fatalf("active layer/entity = %v/%d, want Entities/2", ws.ActiveLayer(), ws.selectedEntity)
	}
}

func TestHidingLayerClearsItsTargetsAndDisablesEditing(t *testing.T) {
	ws := &StageMakerWorkspace{
		activeLayer: tool.LayerEntities,
		layerVisible: map[tool.Layer]bool{
			tool.LayerBlocks:   true,
			tool.LayerEntities: true,
		},
		hoveredTarget:  &tool.Target{Kind: tool.TargetEntity, Position: common.NewBlockPosition(1, 1)},
		selectedTarget: &tool.Target{Kind: tool.TargetBlock, Position: common.NewBlockPosition(2, 2)},
	}

	if ws.ToggleLayerVisibility(tool.LayerEntities) {
		t.Fatal("expected Entities layer to be hidden")
	}
	if ws.HoveredTarget() != nil {
		t.Fatal("expected hidden-layer hover target to be cleared")
	}
	if ws.SelectedTarget() == nil {
		t.Fatal("expected visible Blocks selection to remain")
	}
	if tool.CanEditLayer(ws.ActiveLayer(), tool.LayerEntities, ws.LayerVisible(tool.LayerEntities)) {
		t.Fatal("hidden active layer should not be editable")
	}

	ws.ToggleLayerVisibility(tool.LayerBlocks)
	if ws.SelectedTarget() != nil {
		t.Fatal("expected hidden-layer selection to be cleared")
	}
}
