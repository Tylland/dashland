package main

import (
	"fmt"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/tylland/dashland/internal"
)

var (
	colBg        = rl.NewColor(18, 20, 33, 255)
	colPanel     = rl.NewColor(40, 44, 70, 255)
	colPanelSel  = rl.NewColor(90, 110, 230, 255)
	colText      = rl.NewColor(235, 238, 255, 255)
	colTextMuted = rl.NewColor(140, 146, 180, 255)
	colAccent    = rl.NewColor(255, 200, 87, 255)
)

type SceneContext struct {
	game       *internal.DashlandGame
	volume     float32
	fullscreen bool
	quit       bool
}

type MenuScene struct {
	app     *SceneContext
	menuSel int
	time    float32
}

type OptionsScene struct {
	app        *SceneContext
	optionsSel int
	time       float32
}

type GameScene struct {
	app *SceneContext
}

var menuItems = []string{"Play", "Options", "Quit"}

// ---------- Helpers ----------

func buttonRect(index, count int, w, h int32) rl.Rectangle {
	bw, bh, gap := float32(320), float32(56), float32(18)
	totalH := float32(count)*bh + float32(count-1)*gap
	x := float32(w)/2 - bw/2
	y := float32(h)*0.55 - totalH/2 + float32(index)*(bh+gap)
	return rl.NewRectangle(x, y, bw, bh)
}

func mouseMoved() bool {
	d := rl.GetMouseDelta()
	return d.X != 0 || d.Y != 0
}

func drawCentered(text string, cx, y, size int32, c rl.Color) {
	rl.DrawText(text, cx-rl.MeasureText(text, size)/2, y, size, c)
}

func drawButton(r rl.Rectangle, label string, selected bool) {
	if selected {
		// slight grow + border for the selected button
		r = rl.NewRectangle(r.X-6, r.Y-3, r.Width+12, r.Height+6)
		rl.DrawRectangleRounded(r, 0.3, 8, colAccent)
		inner := rl.NewRectangle(r.X+3, r.Y+3, r.Width-6, r.Height-6)
		rl.DrawRectangleRounded(inner, 0.3, 8, colPanelSel)
	} else {
		rl.DrawRectangleRounded(r, 0.3, 8, colPanel)
	}
	size := int32(26)
	tx := int32(r.X+r.Width/2) - rl.MeasureText(label, size)/2
	ty := int32(r.Y+r.Height/2) - size/2
	rl.DrawText(label, tx, ty, size, colText)
}

func drawBackground(time float32) {
	w, h := rl.GetScreenWidth(), rl.GetScreenHeight()
	// A few drifting circles for some life
	for i := range 8 {
		fi := float32(i)
		x := float32(w) * (0.1 + 0.11*fi)
		y := float32(h)*0.5 + float32(math.Sin(float64(time*0.5+fi)))*float32(h)*0.35
		rl.DrawCircle(int32(x), int32(y), 30+fi*6, rl.Fade(colPanelSel, 0.08))
	}
}

// ---------- Main menu ----------

func (s *MenuScene) Update(deltaTime float32) Scene {
	s.time += deltaTime
	n := len(menuItems)
	w, h := int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight())

	if rl.IsKeyPressed(rl.KeyDown) || rl.IsKeyPressed(rl.KeyS) {
		s.menuSel = (s.menuSel + 1) % n
	}
	if rl.IsKeyPressed(rl.KeyUp) || rl.IsKeyPressed(rl.KeyW) {
		s.menuSel = (s.menuSel - 1 + n) % n
	}

	clicked := false
	if mouseMoved() || rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
		mp := rl.GetMousePosition()
		for i := range menuItems {
			if rl.CheckCollisionPointRec(mp, buttonRect(i, n, w, h)) {
				s.menuSel = i
				clicked = rl.IsMouseButtonPressed(rl.MouseButtonLeft)
			}
		}
	}

	var next Scene = s
	if clicked || rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeySpace) {
		switch s.menuSel {
		case 0:
			next = &GameScene{app: s.app}
		case 1:
			next = &OptionsScene{app: s.app}
		case 2:
			s.app.quit = true
		}
	}

	rl.BeginDrawing()
	rl.ClearBackground(colBg)
	//drawBackground(s.time)
	s.draw()
	rl.EndDrawing()
	return next
}

func (s *MenuScene) draw() {
	w, h := int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight())
	cx := w / 2

	// Title with a gentle bob
	bob := int32(math.Sin(float64(s.time*2)) * 6)
	drawCentered("Dash Land", cx+3, h/6+bob+3, 96, rl.Fade(rl.Black, 0.5))
	drawCentered("Dash Land", cx, h/6+bob, 96, colAccent)
	drawCentered("A rocky adventure in caves", cx, h/6+110, 24, colTextMuted)

	for i, label := range menuItems {
		drawButton(buttonRect(i, len(menuItems), w, h), label, i == s.menuSel)
	}

	drawCentered("W/S or Up/Down to move  -  Enter to select  -  or use the mouse",
		cx, h-40, 18, colTextMuted)
}

// ---------- Options ----------

func (s *OptionsScene) volumeSliderRect(w, h int32) rl.Rectangle {
	return rl.NewRectangle(float32(w)/2-160, float32(h)*0.42+40, 320, 12)
}

func (s *OptionsScene) Update(deltaTime float32) Scene {
	s.time += deltaTime
	w, h := int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight())
	const n = 3 // volume, fullscreen, back

	if rl.IsKeyPressed(rl.KeyEscape) {
		return &MenuScene{app: s.app}
	}
	if rl.IsKeyPressed(rl.KeyDown) || rl.IsKeyPressed(rl.KeyS) {
		s.optionsSel = (s.optionsSel + 1) % n
	}
	if rl.IsKeyPressed(rl.KeyUp) || rl.IsKeyPressed(rl.KeyW) {
		s.optionsSel = (s.optionsSel - 1 + n) % n
	}

	// Keyboard volume adjust
	if s.optionsSel == 0 {
		if rl.IsKeyDown(rl.KeyLeft) || rl.IsKeyDown(rl.KeyA) {
			s.app.volume -= 0.5 * deltaTime
		}
		if rl.IsKeyDown(rl.KeyRight) || rl.IsKeyDown(rl.KeyD) {
			s.app.volume += 0.5 * deltaTime
		}
	}

	// Mouse: drag slider
	mp := rl.GetMousePosition()
	slider := s.volumeSliderRect(w, h)
	hitbox := rl.NewRectangle(slider.X-10, slider.Y-14, slider.Width+20, slider.Height+28)
	if rl.IsMouseButtonDown(rl.MouseButtonLeft) && rl.CheckCollisionPointRec(mp, hitbox) {
		s.optionsSel = 0
		s.app.volume = (mp.X - slider.X) / slider.Width
	}
	if s.app.volume < 0 {
		s.app.volume = 0
	}
	if s.app.volume > 1 {
		s.app.volume = 1
	}
	rl.SetMasterVolume(s.app.volume)

	// Mouse: hover/click fullscreen & back buttons
	fsRect := buttonRect(0, 2, w, h)
	fsRect.Y += float32(h) * 0.18
	backRect := buttonRect(1, 2, w, h)
	backRect.Y += float32(h) * 0.18
	activate := rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeySpace)

	if mouseMoved() || rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
		click := rl.IsMouseButtonPressed(rl.MouseButtonLeft)
		if rl.CheckCollisionPointRec(mp, fsRect) {
			s.optionsSel = 1
			activate = activate || click
		} else if rl.CheckCollisionPointRec(mp, backRect) {
			s.optionsSel = 2
			activate = activate || click
		}
	}

	var next Scene = s
	if activate {
		switch s.optionsSel {
		case 1:
			s.app.fullscreen = !s.app.fullscreen
			rl.ToggleFullscreen()
		case 2:
			next = &MenuScene{app: s.app}
		}
	}

	rl.BeginDrawing()
	rl.ClearBackground(colBg)
	//drawBackground(s.time)
	s.draw()
	rl.EndDrawing()
	return next
}

func (s *OptionsScene) draw() {
	w, h := int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight())
	cx := w / 2

	drawCentered("OPTIONS", cx, h/8, 64, colAccent)

	// Volume slider
	labelColor := colText
	if s.optionsSel == 0 {
		labelColor = colAccent
	}
	drawCentered(fmt.Sprintf("Volume: %d%%", int(s.app.volume*100+0.5)), cx, int32(float32(h)*0.42), 28, labelColor)
	slider := s.volumeSliderRect(w, h)
	rl.DrawRectangleRounded(slider, 1, 8, colPanel)
	fill := rl.NewRectangle(slider.X, slider.Y, slider.Width*s.app.volume, slider.Height)
	rl.DrawRectangleRounded(fill, 1, 8, colPanelSel)
	rl.DrawCircle(int32(slider.X+slider.Width*s.app.volume), int32(slider.Y+slider.Height/2), 12, colAccent)

	// Fullscreen + Back buttons
	fsLabel := "Fullscreen: Off"
	if s.app.fullscreen {
		fsLabel = "Fullscreen: On"
	}
	fsRect := buttonRect(0, 2, w, h)
	fsRect.Y += float32(h) * 0.18
	backRect := buttonRect(1, 2, w, h)
	backRect.Y += float32(h) * 0.18
	drawButton(fsRect, fsLabel, s.optionsSel == 1)
	drawButton(backRect, "Back", s.optionsSel == 2)

	drawCentered("Left/Right adjusts volume  -  Esc to go back", cx, h-40, 18, colTextMuted)
}

func (s *GameScene) Update(deltaTime float32) Scene {
	if rl.IsKeyPressed(rl.KeyEscape) {
		return &MenuScene{app: s.app}
	}
	s.app.game.Update(deltaTime)
	return s
}
