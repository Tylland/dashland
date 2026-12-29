package systems

import (
	"log"
	"math/rand"
	"time"

	"github.com/tylland/dashland/internal/common"
	"github.com/tylland/dashland/internal/components"
	"github.com/tylland/dashland/internal/ecs"
	"github.com/tylland/dashland/internal/game"
	"github.com/tylland/dashland/internal/game/types"
)

const MaxAmoebas = 200

var amoebaDirections = [...]common.BlockVector{
	common.DirectionUp,
	common.DirectionLeft,
	common.DirectionRight,
	common.DirectionDown,
}

type AmoebaSystem struct {
	stage              *game.Stage
	random             *rand.Rand
	amoebasLastScan    int
	suffocatedLastScan bool
	scanTime           float32
	elapsedTime        float32
}

func NewAmoebaSystem(stage *game.Stage) *AmoebaSystem {
	return &AmoebaSystem{
		stage:  stage,
		random: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func (s *AmoebaSystem) Update(world *ecs.World, deltaTime float32) {
	s.elapsedTime += deltaTime

	if s.elapsedTime < s.scanTime+0.1 {
		return
	}

	s.scanTime = s.scanTime + 0.1

	// fmt.Println("Scan at ", time.Now())

	entities := append([]*ecs.Entity(nil), world.Entities()...)
	amoebas := make([]*ecs.Entity, 0)
	for _, entity := range entities {
		if _, ok := entity.Component[components.Amoeba](); ok {
			amoebas = append(amoebas, entity)
		}
	}

	switch {
	case s.amoebasLastScan >= MaxAmoebas:
		s.replaceAmoebas(world, amoebas, types.EntityBoulder)
		s.finishScan(len(amoebas), false)
		return
	case s.suffocatedLastScan:
		s.replaceAmoebas(world, amoebas, types.EntityDiamond)
		s.finishScan(len(amoebas), false)
		return
	}

	growthTargets := make([]common.BlockPosition, 0)
	reserved := make(map[common.BlockPosition]struct{})
	canGrowThisScan := false

	for _, entity := range amoebas {
		position, ok := entity.Component[components.Position]()
		if !ok {
			continue
		}

		current := position.CurrentBlockPosition
		if s.hasGrowTarget(current) {
			canGrowThisScan = true
		}

		amoeba, _ := entity.Component[components.Amoeba]()
		growthFactor := 128
		if amoeba.FastGrowth {
			growthFactor = 16
		}
		if s.random.Intn(growthFactor) >= 4 {
			continue
		}

		target := current.Add(amoebaDirections[s.random.Intn(len(amoebaDirections))])
		if _, alreadyReserved := reserved[target]; alreadyReserved || !s.canGrowInto(target) {
			continue
		}
		reserved[target] = struct{}{}
		growthTargets = append(growthTargets, target)
	}

	for _, target := range growthTargets {
		s.growAt(world, target)
	}

	s.finishScan(len(amoebas), canGrowThisScan)
}

func (s *AmoebaSystem) finishScan(count int, canGrow bool) {
	s.amoebasLastScan = count
	s.suffocatedLastScan = !canGrow
}

func (s *AmoebaSystem) hasGrowTarget(position common.BlockPosition) bool {
	for _, direction := range amoebaDirections {
		if s.canGrowInto(position.Add(direction)) {
			return true
		}
	}
	return false
}

func (s *AmoebaSystem) canGrowInto(position common.BlockPosition) bool {
	if position.X < 0 || position.X >= s.stage.Width ||
		position.Y < 0 || position.Y >= s.stage.Height ||
		s.stage.GetEntity(position) != nil {
		return false
	}

	block, ok := s.stage.GetBlockAtPosition(position)
	if !ok {
		return false
	}

	return block.Type == types.EntityVoid || block.Type == types.EntitySoil
}

func (s *AmoebaSystem) replaceAmoebas(world *ecs.World, amoebas []*ecs.Entity, replacementType ecs.EntityType) {
	for _, amoeba := range amoebas {
		position, ok := amoeba.Component[components.Position]()
		if !ok {
			continue
		}

		replacement, err := game.NewEntityAndHeader(replacementType, world, s.stage, position.CurrentBlockPosition)
		if err != nil {
			log.Printf("replacing amoeba with %s: %v", types.EntityTypeName(replacementType), err)
			continue
		}

		s.stage.TryRemoveEntity(amoeba)
		world.EnqueueRemoval(amoeba)
		s.stage.SetEntity(replacement, position.CurrentBlockPosition)
	}
}

func (s *AmoebaSystem) growAt(world *ecs.World, position common.BlockPosition) {
	if !s.canGrowInto(position) {
		return
	}

	amoeba, err := game.NewEntityAndHeader(types.EntityAmoeba, world, s.stage, position)
	if err != nil {
		log.Printf("growing amoeba at %v: %v", position, err)
		return
	}

	if block, ok := s.stage.GetBlockAtPosition(position); ok && block.Type == types.EntitySoil {
		void, err := game.NewEntityAndHeader(types.EntityVoid, world, s.stage, position)
		if err != nil {
			world.RemoveEntity(amoeba)
			log.Printf("clearing soil for amoeba at %v: %v", position, err)
			return
		}

		replaced := s.stage.VisitBlock(void, position)
		if replaced != nil && replaced != void {
			world.RemoveEntity(replaced)
		}
	}

	s.stage.SetEntity(amoeba, position)
}
