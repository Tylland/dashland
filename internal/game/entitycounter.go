package game

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/tylland/dashland/internal/ecs"
	"github.com/tylland/dashland/internal/game/types"
)

type EntityCounter struct {
	Counters map[string]int
}

func NewEntityCounter() *EntityCounter {
	return &EntityCounter{Counters: make(map[string]int)}
}

func (ec *EntityCounter) Prefix(prefix string) int {
	ec.Counters[prefix]++

	return ec.Counters[prefix]
}

func (ec *EntityCounter) Type(entityType ecs.EntityType) int {
	return ec.Prefix(types.EntityTypeName(entityType))
}

func (ec *EntityCounter) NewID(entityType ecs.EntityType) ecs.EntityID {
	prefix := types.EntityTypeName(entityType)

	return ecs.EntityID(fmt.Sprintf("%s-%d", prefix, ec.Prefix(prefix)))
}

func (ec *EntityCounter) Observe(id ecs.EntityID) {
	separator := strings.LastIndexByte(string(id), '-')
	if separator < 0 {
		return
	}

	count, err := strconv.Atoi(string(id)[separator+1:])
	if err != nil || count <= ec.Counters[string(id[:separator])] {
		return
	}

	ec.Counters[string(id[:separator])] = count
}

func (ec *EntityCounter) Reset() {
	ec.Counters = make(map[string]int)
}

func (ec *EntityCounter) WriteTo(w ecs.Writer) error {
	w.StartSection("counters", 1)

	w.WriteInt("Count", len(ec.Counters), false)

	for k, v := range ec.Counters {
		w.WriteString("Key", k, false)
		w.WriteInt("Value", v, false)
	}

	return nil
}

func (ec *EntityCounter) ReadFrom(r ecs.Reader) error {
	r.ConsumeSection("counters")

	ec.Reset()

	count, _, err := r.ReadInt()

	if err != nil {
		return err
	}

	for i := 0; i < count; i++ {
		key, _, err := r.ReadString()
		if err != nil {
			return err
		}
		val, _, err := r.ReadInt()
		if err != nil {
			return err
		}
		ec.Counters[key] = val
	}

	return nil
}
