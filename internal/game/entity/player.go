package entity

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/tylland/dashland/internal/assets"
	"github.com/tylland/dashland/internal/collider"
	"github.com/tylland/dashland/internal/common"
	"github.com/tylland/dashland/internal/components"
	"github.com/tylland/dashland/internal/ecs"
	"github.com/tylland/dashland/internal/game/types"
)

func NewPlayer(header *ecs.EntityHeader, size common.MapSize, bpos common.BlockPosition, pos rl.Vector2) *ecs.Entity {
	entity := ecs.NewEntity(header)

	entity.AddComponent(components.NewCharacteristics(common.CanHoldGravity | common.CanCollect))
	entity.AddComponent(components.NewInput())
	entity.AddComponent(components.NewPosition(bpos, pos))
	entity.AddComponent(components.NewBlockStep(pos))
	entity.AddComponent(components.NewCollider(collider.LayerPlayer, collider.LayerNone, collider.LayerAll))
	entity.AddComponent(components.NewSprite(common.NewSprite(assets.LoadTexture("player"), size.BlockWidth, size.BlockHeight, float32(1)*size.BlockWidth, 0, 0)))

	// Example animations for the player: idle and walk.
	animations := map[string]common.Animation{
		"idle":        {BaseX: 0, BaseY: 0 * size.BlockHeight, FrameCount: 1, FrameDuration: 5, Loop: true},
		"stand_left":  {BaseX: 0, BaseY: 0 * size.BlockHeight, FrameCount: 1, FrameDuration: 5, Loop: true},
		"stand_up":    {BaseX: 1 * size.BlockWidth, BaseY: 0 * size.BlockHeight, FrameCount: 1, FrameDuration: 5, Loop: true},
		"stand_right": {BaseX: 2 * size.BlockWidth, BaseY: 0 * size.BlockHeight, FrameCount: 1, FrameDuration: 5, Loop: true},
		"stand_down":  {BaseX: 3 * size.BlockWidth, BaseY: 0 * size.BlockHeight, FrameCount: 1, FrameDuration: 5, Loop: true},
		"walk_left":   {BaseX: 0, BaseY: 1 * size.BlockHeight, FrameCount: 4, FrameDuration: 0.100, Loop: true},
		"walk_up":     {BaseX: 0, BaseY: 2 * size.BlockHeight, FrameCount: 4, FrameDuration: 0.100, Loop: true},
		"walk_right":  {BaseX: 0, BaseY: 3 * size.BlockHeight, FrameCount: 4, FrameDuration: 0.100, Loop: true},
		"walk_down":   {BaseX: 0, BaseY: 4 * size.BlockHeight, FrameCount: 4, FrameDuration: 0.100, Loop: true},
	}

	entity.AddComponent(components.NewAnimation(animations, "idle"))
	entity.AddComponent(components.NewInventory(common.NewBlockSprite(assets.LoadTexture("entities"), uint(types.EntityDiamond))))
	entity.AddComponent(components.NewHealth(1))

	return entity
}
