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
	if inside {
		if _, ok := t.ws.Stage().GetEntityAtPosition(pos); ok {
			target = &Target{Kind: TargetEntity, Position: pos}
		} else if _, ok := t.ws.Stage().GetBlockAtPosition(pos); ok {
			target = &Target{Kind: TargetBlock, Position: pos}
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

	if button == rl.MouseButtonRight {
		bpos := t.ws.Stage().GetBlockPosition(world)

		if block, ok := t.ws.Stage().GetBlockAtPosition(bpos); ok {
			t.ws.Stage().SetBlock(nil, bpos)
			t.ws.World().RemoveEntity(block)
		}

		if entity, ok := t.ws.Stage().GetEntityAtPosition(bpos); ok {
			t.ws.Stage().SetBlock(nil, bpos)
			t.ws.World().RemoveEntity(entity)
		}

	}
}
