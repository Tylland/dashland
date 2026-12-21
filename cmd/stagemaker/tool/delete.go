package tool

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/tylland/dashland/internal/gui"
)

type DeleteTool struct {
	active bool // tool is selected
	ws     ToolbarWorkspace
}

func NewDeleteTool() *DeleteTool {
	return &DeleteTool{}
}

func (t *DeleteTool) IsActive() bool {
	return t.active
}

func (t *DeleteTool) Activate(tb gui.ToolBar) {
	t.active = true

	if ws, ok := tb.Workspace().(ToolbarWorkspace); ok {
		t.ws = ws
		t.ws.SetHoveredTarget(nil)
	}
}

func (t *DeleteTool) Deactivate() {
	t.active = false
}

func (t *DeleteTool) Cancel() {
}

// Mouse Tracking
func (t *DeleteTool) WorldMouseMove(world rl.Vector2) {
	if t.ws == nil || t.ws.Stage() == nil {
		t.WorldMouseLeave()
		return
	}

	pos, inside := t.ws.Stage().ClampedBlockPosition(world)
	var target *Target
	layer := t.ws.ActiveLayer()
	if inside && t.ws.LayerVisible(layer) {
		if layer == LayerEntities {
			if _, ok := t.ws.Stage().GetEntityAtPosition(pos); ok {
				target = &Target{Kind: TargetEntity, Position: pos}
			}
		} else if layer == LayerBlocks {
			if _, ok := t.ws.Stage().GetBlockAtPosition(pos); ok {
				target = &Target{Kind: TargetBlock, Position: pos}
			}
		}
	}

	t.ws.SetHoveredTarget(target)
}

func (t *DeleteTool) WorldMouseLeave() {
	if t.ws != nil {
		t.ws.SetHoveredTarget(nil)
	}
}

func (t *DeleteTool) WorldMouseUp(world rl.Vector2, button rl.MouseButton) {
	if t.ws == nil || t.ws.Stage() == nil || button != rl.MouseButtonLeft || !t.ws.LayerVisible(t.ws.ActiveLayer()) {
		return
	}

	bpos := t.ws.Stage().GetBlockPosition(world)

	if t.ws.ActiveLayer() == LayerBlocks {
		if block, ok := t.ws.Stage().GetBlockAtPosition(bpos); ok {
			t.ws.Stage().BlockMap.RemoveBlock(block, bpos)
			t.ws.World().RemoveEntity(block)
		}
	} else if t.ws.ActiveLayer() == LayerEntities {
		if entity, ok := t.ws.Stage().GetEntityAtPosition(bpos); ok {
			t.ws.Stage().EntityMap.RemoveEntity(entity, bpos)
			t.ws.World().RemoveEntity(entity)
		}
	}
}
