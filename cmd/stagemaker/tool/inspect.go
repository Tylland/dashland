package tool

import (
	"bytes"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/tylland/dashland/internal/game"
	"github.com/tylland/dashland/internal/gui"
)

type InspectTool struct {
	active     bool
	lastTarget *Target
	ws         ToolbarWorkspace
}

func NewInspectTool() *InspectTool {
	return &InspectTool{}
}

func (t *InspectTool) IsActive() bool {
	return t.active
}

func (t *InspectTool) Activate(tb gui.ToolBar) {
	t.active = true

	if ws, ok := tb.Workspace().(ToolbarWorkspace); ok {
		t.ws = ws
		t.ws.SetHoveredTarget(nil)
	}
}

func (t *InspectTool) Deactivate() {
	t.active = false
}

func (t *InspectTool) Cancel() {
	t.WorldMouseLeave()
}

// Mouse Tracking
func (t *InspectTool) WorldMouseMove(world rl.Vector2) {
	if t.ws == nil || t.ws.Stage() == nil {
		t.WorldMouseLeave()
		return
	}

	pos, inside := t.ws.Stage().ClampedBlockPosition(world)

	var target *Target
	layer := t.ws.ActiveLayer()
	if inside && t.ws.LayerVisible(layer) {
		if layer == LayerBlocks {
			if _, ok := t.ws.Stage().GetBlockAtPosition(pos); ok {
				target = &Target{Kind: TargetBlock, Position: pos}
			}
		} else if layer == LayerEntities {
			if _, ok := t.ws.Stage().GetEntityAtPosition(pos); ok {
				target = &Target{Kind: TargetEntity, Position: pos}
			}
		}
	}

	t.ws.SetHoveredTarget(target)
	if SameTarget(target, t.lastTarget) {
		return
	}

	t.lastTarget = target
	if target == nil {
		return
	}

	var preview []string

	if layer == LayerBlocks {
		block, ok := t.ws.Stage().GetBlockAtPosition(pos)
		if !ok {
			return
		}
		var buffer bytes.Buffer
		writer := game.NewTextWriter(&buffer)

		if err := block.WriteTo(writer); err != nil {
			panic(err)
		}

		preview = append(preview, "------> Block <------")
		preview = append(preview, strings.Split(buffer.String(), "\n")...)
	}

	if layer == LayerEntities {
		entity, ok := t.ws.Stage().GetEntityAtPosition(pos)
		if !ok {
			return
		}
		var buffer bytes.Buffer
		writer := game.NewTextWriter(&buffer)

		entity.WriteTo(writer)

		if len(preview) > 0 {
			preview = append(preview, "")
			preview = append(preview, "")
		}

		preview = append(preview, "------> Entity <------")
		preview = append(preview, strings.Split(buffer.String(), "\n")...)
	}

	if len(preview) > 0 {
		t.ws.Inspect(&gui.EntityInspection{Openpath: "inmemory", Preview: preview})
	}
}

func (t *InspectTool) WorldMouseLeave() {
	t.lastTarget = nil
	if t.ws != nil {
		t.ws.SetHoveredTarget(nil)
	}
}
