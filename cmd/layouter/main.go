package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/tylland/dashland/internal/common"
	"github.com/tylland/dashland/internal/ecs"
	"github.com/tylland/dashland/internal/game"
	"github.com/tylland/dashland/internal/game/types"
)

var layoutFileName = flag.String("layoutFile", "", "source directory of stages in stored in text format")
var stageDirectoryPath = flag.String("stageDir", "assets/stages", "destination directory for stages stored in binary format")

func main() {
	flag.Parse()

	wd, _ := os.Getwd()
	fmt.Printf("working directory: %q", wd)

	fmt.Printf("layout file: %q\n", *layoutFileName)

	rl.SetConfigFlags(rl.FlagWindowHidden)
	rl.InitWindow(640, 450, "Release")
	defer rl.CloseWindow()

	if *layoutFileName != "" {
		fmt.Printf("Reading layout file from: %q\n", *layoutFileName)
		layoutFile := game.Must(os.Open(*layoutFileName))

		name := strings.TrimSuffix(filepath.Base(*layoutFileName), ".txt")

		world := ecs.NewWorld()
		stage := game.NewStage(name, common.NewMapSize(40, 22, 32, 32))

		scanner := bufio.NewScanner(layoutFile)

		y := 0
		for scanner.Scan() {
			line := scanner.Text()

			for x, t := range line {
				bpos := common.NewBlockPosition(x, y)

				entity := game.Must(game.NewEntityAndHeader(entityType(t), world, stage, bpos))

				if entity.Category == types.EntityCategoryBlock {
					stage.SetBlock(entity, bpos)
				} else {
					stage.SetEntity(entity, bpos)
				}

				if entity.Category != types.EntityCategoryBlock {
					void := game.Must(game.NewEntityAndHeader(types.EntityVoid, world, stage, bpos))
					stage.SetBlock(void, bpos)
				}
			}
			y++
		}

		if err := scanner.Err(); err != nil {
			fmt.Fprintf(os.Stderr, "error reading layout: %v\n", err)
			return
		}

		stagePath := filepath.Join(*stageDirectoryPath, name)

		fmt.Printf("Saving stage to: %q\n", stagePath)

		writer := game.NewTextStageWriter(stagePath)

		res := game.Must(writer.Write(stage))

		fmt.Print(res.String())
	}
}

func entityType(token rune) ecs.EntityType {
	switch token {
	case 'W':
		return types.EntityBedrock
	case ' ':
		return types.EntityVoid
	case '.':
		return types.EntitySoil
	case 'w':
		return types.EntityWall
	case 'd':
		return types.EntityDiamond
	case 'P':
		return types.EntityExitDoor
	case 'q':
		return types.EntityFirefly
	case 'B':
		return types.EntityButterfly
	case 'X':
		return types.EntityPlayer
	case 'r':
		return types.EntityBoulder
	default:
		return types.EntityExitDoor
	}
}
