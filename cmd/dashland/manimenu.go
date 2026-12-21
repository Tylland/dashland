package main

// import (
// 	"fmt"
// 	"math"

// 	rl "github.com/gen2brain/raylib-go/raylib"
// )

// type Scene int

// const (
// 	SceneMenu Scene = iota
// 	SceneOptions
// 	SceneGame
// )

// var (
// 	colBg        = rl.NewColor(18, 20, 33, 255)
// 	colPanel     = rl.NewColor(40, 44, 70, 255)
// 	colPanelSel  = rl.NewColor(90, 110, 230, 255)
// 	colText      = rl.NewColor(235, 238, 255, 255)
// 	colTextMuted = rl.NewColor(140, 146, 180, 255)
// 	colAccent    = rl.NewColor(255, 200, 87, 255)
// )

// type Game struct {
// 	scene      Scene
// 	menuSel    int
// 	optionsSel int
// 	volume     float32 // 0..1
// 	fullscreen bool
// 	quit       bool
// 	time       float32
// }

// var menuItems = []string{"Play", "Options", "Quit"}

// func main() {
// 	rl.SetConfigFlags(rl.FlagWindowResizable)
// 	rl.InitWindow(1280, 720, "Dashland")
// 	defer rl.CloseWindow()

// 	rl.SetExitKey(rl.KeyNull) // we handle ESC ourselves
// 	rl.SetTargetFPS(60)

// 	g := &Game{volume: 0.7}

// 	for !rl.WindowShouldClose() && !g.quit {
// 		g.time += rl.GetFrameTime()

// 		switch g.scene {
// 		case SceneMenu:
// 			g.updateMenu()
// 		case SceneOptions:
// 			g.updateOptions()
// 		case SceneGame:
// 			g.updateGame()
// 		}

// 		rl.BeginDrawing()
// 		rl.ClearBackground(colBg)
// 		g.drawBackground()
// 		switch g.scene {
// 		case SceneMenu:
// 			g.drawMenu()
// 		case SceneOptions:
// 			g.drawOptions()
// 		case SceneGame:
// 			g.drawGame()
// 		}
// 		rl.EndDrawing()
// 	}
// }

// // ---------- Helpers ----------

// func buttonRect(index, count int, w, h int32) rl.Rectangle {
// 	bw, bh, gap := float32(320), float32(56), float32(18)
// 	totalH := float32(count)*bh + float32(count-1)*gap
// 	x := float32(w)/2 - bw/2
// 	y := float32(h)*0.55 - totalH/2 + float32(index)*(bh+gap)
// 	return rl.NewRectangle(x, y, bw, bh)
// }

// func mouseMoved() bool {
// 	d := rl.GetMouseDelta()
// 	return d.X != 0 || d.Y != 0
// }

// func drawCentered(text string, cx, y, size int32, c rl.Color) {
// 	rl.DrawText(text, cx-rl.MeasureText(text, size)/2, y, size, c)
// }

// func drawButton(r rl.Rectangle, label string, selected bool) {
// 	if selected {
// 		// slight grow + border for the selected button
// 		r = rl.NewRectangle(r.X-6, r.Y-3, r.Width+12, r.Height+6)
// 		rl.DrawRectangleRounded(r, 0.3, 8, colAccent)
// 		inner := rl.NewRectangle(r.X+3, r.Y+3, r.Width-6, r.Height-6)
// 		rl.DrawRectangleRounded(inner, 0.3, 8, colPanelSel)
// 	} else {
// 		rl.DrawRectangleRounded(r, 0.3, 8, colPanel)
// 	}
// 	size := int32(26)
// 	tx := int32(r.X+r.Width/2) - rl.MeasureText(label, size)/2
// 	ty := int32(r.Y+r.Height/2) - size/2
// 	rl.DrawText(label, tx, ty, size, colText)
// }

// func (g *Game) drawBackground() {
// 	w, h := rl.GetScreenWidth(), rl.GetScreenHeight()
// 	// A few drifting circles for some life
// 	for i := 0; i < 8; i++ {
// 		fi := float32(i)
// 		x := float32(w) * (0.1 + 0.11*fi)
// 		y := float32(h)*0.5 + float32(math.Sin(float64(g.time*0.5+fi)))*float32(h)*0.35
// 		rl.DrawCircle(int32(x), int32(y), 30+fi*6, rl.Fade(colPanelSel, 0.08))
// 	}
// }

// // ---------- Main menu ----------

// func (g *Game) updateMenu() {
// 	n := len(menuItems)
// 	w, h := int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight())

// 	if rl.IsKeyPressed(rl.KeyDown) || rl.IsKeyPressed(rl.KeyS) {
// 		g.menuSel = (g.menuSel + 1) % n
// 	}
// 	if rl.IsKeyPressed(rl.KeyUp) || rl.IsKeyPressed(rl.KeyW) {
// 		g.menuSel = (g.menuSel - 1 + n) % n
// 	}

// 	clicked := false
// 	if mouseMoved() || rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
// 		mp := rl.GetMousePosition()
// 		for i := range menuItems {
// 			if rl.CheckCollisionPointRec(mp, buttonRect(i, n, w, h)) {
// 				g.menuSel = i
// 				clicked = rl.IsMouseButtonPressed(rl.MouseButtonLeft)
// 			}
// 		}
// 	}

// 	if clicked || rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeySpace) {
// 		switch g.menuSel {
// 		case 0:
// 			g.scene = SceneGame
// 		case 1:
// 			g.scene = SceneOptions
// 			g.optionsSel = 0
// 		case 2:
// 			g.quit = true
// 		}
// 	}
// }

// func (g *Game) drawMenu() {
// 	w, h := int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight())
// 	cx := w / 2

// 	// Title with a gentle bob
// 	bob := int32(math.Sin(float64(g.time*2)) * 6)
// 	drawCentered("Dash Land", cx+3, h/6+bob+3, 96, rl.Fade(rl.Black, 0.5))
// 	drawCentered("Dash Land", cx, h/6+bob, 96, colAccent)
// 	drawCentered("A rocky ride in caves adventure", cx, h/6+110, 24, colTextMuted)

// 	for i, label := range menuItems {
// 		drawButton(buttonRect(i, len(menuItems), w, h), label, i == g.menuSel)
// 	}

// 	drawCentered("W/S or Up/Down to move  -  Enter to select  -  or use the mouse",
// 		cx, h-40, 18, colTextMuted)
// }

// // ---------- Options ----------

// func (g *Game) volumeSliderRect(w, h int32) rl.Rectangle {
// 	return rl.NewRectangle(float32(w)/2-160, float32(h)*0.42+40, 320, 12)
// }

// func (g *Game) updateOptions() {
// 	w, h := int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight())
// 	const n = 3 // volume, fullscreen, back

// 	if rl.IsKeyPressed(rl.KeyEscape) {
// 		g.scene = SceneMenu
// 		return
// 	}
// 	if rl.IsKeyPressed(rl.KeyDown) || rl.IsKeyPressed(rl.KeyS) {
// 		g.optionsSel = (g.optionsSel + 1) % n
// 	}
// 	if rl.IsKeyPressed(rl.KeyUp) || rl.IsKeyPressed(rl.KeyW) {
// 		g.optionsSel = (g.optionsSel - 1 + n) % n
// 	}

// 	// Keyboard volume adjust
// 	if g.optionsSel == 0 {
// 		if rl.IsKeyDown(rl.KeyLeft) || rl.IsKeyDown(rl.KeyA) {
// 			g.volume -= 0.5 * rl.GetFrameTime()
// 		}
// 		if rl.IsKeyDown(rl.KeyRight) || rl.IsKeyDown(rl.KeyD) {
// 			g.volume += 0.5 * rl.GetFrameTime()
// 		}
// 	}

// 	// Mouse: drag slider
// 	mp := rl.GetMousePosition()
// 	slider := g.volumeSliderRect(w, h)
// 	hitbox := rl.NewRectangle(slider.X-10, slider.Y-14, slider.Width+20, slider.Height+28)
// 	if rl.IsMouseButtonDown(rl.MouseButtonLeft) && rl.CheckCollisionPointRec(mp, hitbox) {
// 		g.optionsSel = 0
// 		g.volume = (mp.X - slider.X) / slider.Width
// 	}
// 	if g.volume < 0 {
// 		g.volume = 0
// 	}
// 	if g.volume > 1 {
// 		g.volume = 1
// 	}
// 	// rl.SetMasterVolume(g.volume) // enable once you call rl.InitAudioDevice()

// 	// Mouse: hover/click fullscreen & back buttons
// 	fsRect := buttonRect(0, 2, w, h)
// 	fsRect.Y += float32(h) * 0.18
// 	backRect := buttonRect(1, 2, w, h)
// 	backRect.Y += float32(h) * 0.18
// 	activate := rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeySpace)

// 	if mouseMoved() || rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
// 		click := rl.IsMouseButtonPressed(rl.MouseButtonLeft)
// 		if rl.CheckCollisionPointRec(mp, fsRect) {
// 			g.optionsSel = 1
// 			activate = activate || click
// 		} else if rl.CheckCollisionPointRec(mp, backRect) {
// 			g.optionsSel = 2
// 			activate = activate || click
// 		}
// 	}

// 	if activate {
// 		switch g.optionsSel {
// 		case 1:
// 			g.fullscreen = !g.fullscreen
// 			rl.ToggleFullscreen()
// 		case 2:
// 			g.scene = SceneMenu
// 		}
// 	}
// }

// func (g *Game) drawOptions() {
// 	w, h := int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight())
// 	cx := w / 2

// 	drawCentered("OPTIONS", cx, h/8, 64, colAccent)

// 	// Volume slider
// 	labelColor := colText
// 	if g.optionsSel == 0 {
// 		labelColor = colAccent
// 	}
// 	drawCentered(fmt.Sprintf("Volume: %d%%", int(g.volume*100+0.5)), cx, int32(float32(h)*0.42), 28, labelColor)
// 	s := g.volumeSliderRect(w, h)
// 	rl.DrawRectangleRounded(s, 1, 8, colPanel)
// 	fill := rl.NewRectangle(s.X, s.Y, s.Width*g.volume, s.Height)
// 	rl.DrawRectangleRounded(fill, 1, 8, colPanelSel)
// 	rl.DrawCircle(int32(s.X+s.Width*g.volume), int32(s.Y+s.Height/2), 12, colAccent)

// 	// Fullscreen + Back buttons
// 	fsLabel := "Fullscreen: Off"
// 	if g.fullscreen {
// 		fsLabel = "Fullscreen: On"
// 	}
// 	fsRect := buttonRect(0, 2, w, h)
// 	fsRect.Y += float32(h) * 0.18
// 	backRect := buttonRect(1, 2, w, h)
// 	backRect.Y += float32(h) * 0.18
// 	drawButton(fsRect, fsLabel, g.optionsSel == 1)
// 	drawButton(backRect, "Back", g.optionsSel == 2)

// 	drawCentered("Left/Right adjusts volume  -  Esc to go back", cx, h-40, 18, colTextMuted)
// }

// // ---------- Game placeholder ----------

// func (g *Game) updateGame() {
// 	if rl.IsKeyPressed(rl.KeyEscape) {
// 		g.scene = SceneMenu
// 	}
// }

// func (g *Game) drawGame() {
// 	w, h := int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight())
// 	drawCentered("Game goes here!", w/2, h/2-20, 40, colText)
// 	drawCentered("Press Esc to return to the menu", w/2, h/2+30, 20, colTextMuted)
// }
