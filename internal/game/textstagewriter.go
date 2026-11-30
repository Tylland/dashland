package game

import (
	"os"
	"time"
)

type TextStageWriter struct {
	path string
}

func NewTextStageWriter(path string) *TextStageWriter {
	return &TextStageWriter{path: path}
}

func (w *TextStageWriter) Write(stage *Stage) (*StageFileResult, error) {
	start := time.Now()
	count := NewEntityCounters()

	if _, err := os.Stat(w.path); os.IsExist(err) {
		os.Remove(w.path)
	}

	if _, err := os.Stat(w.path); os.IsNotExist(err) {
		os.MkdirAll(w.path, 0x644)
	}

	writer, err := NewTextFileWriter(w.path + "/" + "stage.txt")

	if err != nil {
		return nil, err
	}

	stage.SavedEntities = stage.BlockMap.Count() + stage.EntityMap.Count()

	stage.WriteTo(writer)

	writer.Close()

	for _, b := range stage.blocks {
		if b == nil {
			continue
		}

		fileName := EntityFileName(b)

		writer, err := NewTextFileWriter(w.path + "/" + fileName)

		if err != nil {
			return nil, err
		}

		b.WriteTo(writer)

		writer.Close()

		count.Type(b.Type)
	}

	for _, e := range stage.entities {
		if e == nil {
			continue
		}

		fileName := EntityFileName(e)
		writer, err := NewTextFileWriter(w.path + "/" + fileName)

		if err != nil {
			return nil, err
		}

		e.WriteTo(writer)

		writer.Close()

		count.Type(e.Type)
	}

	res := NewStageFileResult()

	res.AddMessage("\nSaving stage %q in directory %q\n", stage.Name, w.path)
	res.AddCounters(count)
	res.AddMessage("Elapsed time %s\n\n", time.Since(start))

	return res, nil

}
