package components

import (
	"github.com/tylland/dashland/internal/ecs"
	"github.com/tylland/dashland/internal/game/types"
)

type Amoeba struct {
	FastGrowth bool
}

func NewAmoeba() *Amoeba {
	return &Amoeba{}
}

func (c *Amoeba) WriteTo(w ecs.Writer) error {
	w.StartSection(Section(types.ComponentTypeAmoeba))
	w.WriteBool("Fast growth", c.FastGrowth, true)
	return nil
}

func (c *Amoeba) ReadFrom(r ecs.Reader) error {
	r.ConsumeSection(types.ComponentTypeAmoeba.Name)
	if fastGrowth, isDefault, err := r.ReadBool(); err == nil && !isDefault {
		c.FastGrowth = fastGrowth
	}
	return nil
}
