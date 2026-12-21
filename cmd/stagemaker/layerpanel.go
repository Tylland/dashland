package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/tylland/dashland/cmd/stagemaker/tool"
	"github.com/tylland/dashland/internal/gui"
)

type LayerPanel struct{}

const (
	layerPanelWidth  = float32(180)
	layerPanelHeight = float32(112)
	layerRowHeight   = float32(30)
)

func (p *LayerPanel) Bounds() rl.Rectangle {
	return rl.NewRectangle(gui.ScreenW-layerPanelWidth-12, 12, layerPanelWidth, layerPanelHeight)
}

func (p *LayerPanel) UpdateDraw(ws *StageMakerWorkspace, enabled bool) {
	bounds := p.Bounds()
	mouse := rl.GetMousePosition()

	if enabled && rl.IsMouseButtonPressed(rl.MouseButtonLeft) && rl.CheckCollisionPointRec(mouse, bounds) {
		for i, layer := range []tool.Layer{tool.LayerBlocks, tool.LayerEntities} {
			row := p.rowBounds(bounds, i)
			if !rl.CheckCollisionPointRec(mouse, row) {
				continue
			}
			if rl.CheckCollisionPointRec(mouse, p.visibilityBounds(row)) {
				ws.ToggleLayerVisibility(layer)
			} else {
				ws.SetActiveLayer(layer)
			}
			break
		}
	}

	rl.DrawRectangleRounded(bounds, 0.06, 8, gui.ColPanel)
	rl.DrawRectangleLinesEx(bounds, 1, rl.Fade(rl.White, 0.16))
	rl.DrawText("Layers", int32(bounds.X)+12, int32(bounds.Y)+8, 16, gui.ColText)

	for i, layer := range []tool.Layer{tool.LayerBlocks, tool.LayerEntities} {
		row := p.rowBounds(bounds, i)
		if ws.ActiveLayer() == layer {
			rl.DrawRectangleRounded(row, 0.2, 6, rl.Fade(gui.ColAccent, 0.28))
		} else if rl.CheckCollisionPointRec(mouse, row) {
			rl.DrawRectangleRounded(row, 0.2, 6, rl.Fade(rl.White, 0.07))
		}

		label := "Blocks"
		if layer == tool.LayerEntities {
			label = "Entities"
		}
		color := gui.ColText
		visibilityLabel := "ON"
		if !ws.LayerVisible(layer) {
			color = gui.ColTextDim
			visibilityLabel = "OFF"
		}
		rl.DrawText(label, int32(row.X)+10, int32(row.Y)+6, 14, color)

		visibility := p.visibilityBounds(row)
		visibilityColor := rl.Fade(gui.ColAccent, 0.28)
		if !ws.LayerVisible(layer) {
			visibilityColor = rl.Fade(gui.ColTextDim, 0.2)
		}
		rl.DrawRectangleRounded(visibility, 0.25, 4, visibilityColor)
		rl.DrawText(visibilityLabel, int32(visibility.X)+4, int32(visibility.Y)+4, 12, color)
	}
}

func (p *LayerPanel) rowBounds(bounds rl.Rectangle, index int) rl.Rectangle {
	return rl.NewRectangle(bounds.X+8, bounds.Y+32+float32(index)*layerRowHeight, bounds.Width-16, layerRowHeight-2)
}

func (p *LayerPanel) visibilityBounds(row rl.Rectangle) rl.Rectangle {
	return rl.NewRectangle(row.X+row.Width-44, row.Y+3, 38, row.Height-6)
}
