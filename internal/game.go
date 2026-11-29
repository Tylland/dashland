package internal

import (
	"fmt"
	"log"
	"os"
	"path"
	"path/filepath"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/lafriks/go-tiled"
	"github.com/tylland/dashland/internal/assets"
	"github.com/tylland/dashland/internal/common"
	"github.com/tylland/dashland/internal/components"
	"github.com/tylland/dashland/internal/ecs"
	"github.com/tylland/dashland/internal/game"
	"github.com/tylland/dashland/internal/systems"
)

const (
	StageRootPath = `..\..\assets\stages`
)

const assetsBase = `..\..\assets`

type DashlandGame struct {
	game.Screen
	Sounds
	camera      game.Camera
	world       *ecs.World
	stageSource *game.StageSource
	stage       *game.Stage
	player      *ecs.Entity
}

func NewGame(screenWidth int, screenHeight int, stageSource *game.StageSource) *DashlandGame {
	game := DashlandGame{Width: screenWidth, Height: screenHeight, world: ecs.NewWorld(), stageSource: stageSource}

	game.LoadSounds(filepath.Join(assetsBase, "sounds"))

	return &game
}

func (g *DashlandGame) Unload() {
	g.UnloadSounds()
	assets.UnloadAll()
}

func (g *DashlandGame) mapPath() string {
	return filepath.Join(assetsBase, "maps")
}

func (g *DashlandGame) mapFile(name string) string {
	return filepath.Join(g.mapPath(), name+".tmx")
}

func (g *DashlandGame) LoadTilesetTexture(tiledMap *tiled.Map, name string) (*rl.Texture2D, error) {
	for _, tileset := range tiledMap.Tilesets {
		if tileset.Name == name {
			path := path.Join("maps", tileset.Image.Source)
			name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
			return assets.LoadTexture(name), nil
		}
	}

	return nil, fmt.Errorf("Layer %s not found!", name)
}

func (g *DashlandGame) setupStage(stage *game.Stage, position common.BlockPosition) {
	playerTexture := assets.LoadTexture("player")

	player := game.NewPlayerEntity(g.world, stage, position, playerTexture)
	g.world.AddEntityNamed("player", player)

	playerPosition, _ := player.Component[components.Position]()

	g.camera = game.NewSmoothFollowCamera(&g.Screen, playerPosition)

	g.world.AddSystems(
		systems.NewPauseSystem(),
		systems.NewStageTimerSystem(stage, &g.Sounds),
		systems.NewInputSystem(),
		systems.NewInputBehavior(stage),
		systems.NewGravityBehavior(stage),
		systems.NewWallWalkerBehavior(stage),
		systems.NewPushBehavior(stage),
		systems.NewBlockCollisionSystem(stage),
		systems.NewCollectorSystem(stage, &g.Sounds),
		systems.NewGameplaySystem(stage, &g.Sounds),
		systems.NewBlockMovement(stage),
		systems.NewBlockUpdateSystem(stage),
		systems.NewAnimationSystem(),
		systems.NewParticleSystem(),
		systems.NewLifecycleSystem(),
	)

	g.world.AddSystem(systems.NewRender(stage, g.camera))
	g.world.AddSystem(systems.NewCleanup(stage, g))

	g.stage = stage
}

func (g *DashlandGame) Update(deltaTime float32) {
	g.world.Update(deltaTime)
	g.camera.Update(deltaTime)
}

func (g *DashlandGame) saveStageSnapshot(stage *game.Stage) {

	// outputDir := filepath.Join(`c:\\temp`, "dashland", "stages", stage.Name)

	// if err := os.MkdirAll(outputDir, 0755); err != nil {
	// 	log.Fatalf("error creating output dir: %v", err)
	// }

	writer := game.NewTextStageWriter(os.TempDir())

	res := game.Must(writer.Write(stage))

	fmt.Print(res.String())
}

func (g *DashlandGame) LoadStage(name string, position common.BlockPosition) error {
	g.world.Clear()

	var reader game.StageReader

	if g.stageSource.Binary {
		reader = game.NewBinaryStageReader(filepath.Join(g.stageSource.RootDir, name, "stage.bin"), g.world)
	} else {
		reader = game.NewTextStageReader(filepath.Join(g.stageSource.RootDir, name), g.world)
	}

	stage, res, err := reader.Read()

	if err != nil {
		return err
	}

	log.Print(res.String())

	//	fileName := filepath.Join(path, "stage.bin")

	// writer := game.NewBinaryStageWriter(fileName)

	// writer.Write(stage)

	if position.IsZero() {
		position = stage.EnterPosition
	}

	g.setupStage(stage, position)

	return nil
}
