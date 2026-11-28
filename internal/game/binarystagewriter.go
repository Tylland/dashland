package game

import (
	"fmt"
	"time"
)

type BinaryStageWriter struct {
	fileName string
}

func NewBinaryStageWriter(fileName string) *BinaryStageWriter {
	return &BinaryStageWriter{fileName: fileName}
}

func (w *BinaryStageWriter) Write(stage *Stage) (*StageFileResult, error) {
	start := time.Now()
	count := NewEntityCounters()

	writer, err := NewBinaryFileWriter(w.fileName)

	if err != nil {
		return nil, err
	}

	stage.SavedEntities = stage.BlockMap.Count() + stage.EntityMap.Count()

	stage.WriteTo(writer)

	c := 0
	for _, b := range stage.blocks {
		if b == nil {
			continue
		}

		b.WriteTo(writer)

		count.Type(b.Type)
		c++
	}

	for _, e := range stage.entities {
		if e == nil {
			continue
		}

		e.WriteTo(writer)

		count.Type(e.Type)
		c++
	}

	writer.Close()

	if c != stage.SavedEntities {
		panic(fmt.Errorf("Expected to save %d entities, got %d ", stage.SavedEntities, c))
	}

	res := NewStageFileResult()

	res.AddMessage("\nStage %q saved to file %q\n", stage.Name, w.fileName)
	res.AddCounters(count)
	res.AddMessage("Elapsed time %s\n\n", time.Since(start))

	return res, nil
}
