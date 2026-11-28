package components

import "github.com/tylland/dashland/internal/common"

type Inventory struct {
	Points        int
	Diamonds      int
	DiamondSprite *common.Sprite
	Items         map[string]int
}

func NewInventory(diamondSprite *common.Sprite) *Inventory {
	return &Inventory{DiamondSprite: diamondSprite, Items: make(map[string]int)}
}
