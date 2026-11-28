package game

import (
	"fmt"
	"strings"
	"text/tabwriter"
)

type StageFileResult struct {
	buf *strings.Builder
}

func NewStageFileResult() *StageFileResult {
	return &StageFileResult{buf: &strings.Builder{}}
}

func (r *StageFileResult) AddMessage(format string, a ...any) {
	fmt.Fprintf(r.buf, format, a...)
}

func (r *StageFileResult) AddCounters(cnts *EntityCounters) {
	tw := tabwriter.NewWriter(r.buf, 0, 0, 2, ' ', 0)

	total := 1

	fmt.Fprintf(tw, "%s\t:\t%d\t\n", "stage", 1)

	for name, count := range cnts.Counters {
		fmt.Fprintf(tw, "%s\t:\t%d\t\n", name, count)
		total += count
	}
	fmt.Fprintf(tw, "%s\t:\t%d\t\n", "total", total)

	tw.Flush()
}

func (r *StageFileResult) String() string {
	return r.buf.String()
}

func (r *StageFileResult) Lines() []string {
	return strings.Split(r.buf.String(), "\n")
}
