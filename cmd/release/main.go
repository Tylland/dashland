package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/tylland/dashland/internal/ecs"
	"github.com/tylland/dashland/internal/game"
)

var input = flag.String("input", "assets/stages", "source directory of stages in stored in text format")
var output = flag.String("ouptput", "bin/release/stages", "destination directory for stages stored in binary format")

func main() {
	flag.Parse()

	wd, _ := os.Getwd()
	fmt.Printf("working directory: %q", wd)

	rl.SetConfigFlags(rl.FlagWindowHidden)
	rl.InitWindow(640, 450, "Release")
	defer rl.CloseWindow()

	entries, err := os.ReadDir(*input)

	if err != nil {
		dir := game.Must(os.Getwd())
		log.Fatalf("read directory %q from %q", *input, dir)
	}

	for _, e := range entries {
		if e.IsDir() {
			name := e.Name()

			if strings.HasPrefix(name, "_") {
				continue
			}

			path := filepath.Join(filepath.Join(*input, name))
			reader := game.NewTextStageReader(path, ecs.NewWorld())

			stage, _, err := reader.Read()

			if err != nil {
				log.Printf("reading text stage file %q: %q", path, err.Error())
				continue
			}

			fileName := filepath.Join(*output, name, "stage.bin")
			writer := game.NewBinaryStageWriter(fileName)

			if res, err := writer.Write(stage); err != nil {
				log.Printf("writing binary stage file %q: %q", fileName, err.Error())
			} else {
				fmt.Print(res.String())
			}

		}
	}
}
