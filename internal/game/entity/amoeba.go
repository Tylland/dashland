package entity

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/tylland/dashland/internal/assets"
	"github.com/tylland/dashland/internal/collider"
	"github.com/tylland/dashland/internal/common"
	"github.com/tylland/dashland/internal/components"
	"github.com/tylland/dashland/internal/ecs"
)

func NewAmoeba(header *ecs.EntityHeader, size common.MapSize, blockPosition common.BlockPosition, position rl.Vector2) *ecs.Entity {
	entity := ecs.NewEntity(header)

	entity.AddComponent(components.NewPosition(blockPosition, position))
	entity.AddComponent(components.NewAmoeba())
	entity.AddComponent(components.NewCharacteristics(common.Destructable))
	entity.AddComponent(components.NewCollider(collider.LayerEnemy, collider.LayerNone, collider.LayerEnemy))
	entity.AddComponent(components.NewDamage(1))

	animations := map[string]common.Animation{
		"default": {BaseX: 0, BaseY: 0 * size.BlockHeight, FrameCount: 8, FrameDuration: 0.100, Loop: true},
	}

	entity.AddComponent(components.NewAnimation(animations, "default"))
	entity.AddComponent(components.NewSprite(common.NewSprite(assets.LoadTexture("amoeba"), size.BlockWidth, size.BlockHeight, 0, 0, 0)))

	return entity
}
