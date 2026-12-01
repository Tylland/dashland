package game

import (
	"bytes"
	"testing"

	"github.com/tylland/dashland/internal/ecs"
	"github.com/tylland/dashland/internal/game/types"
)

func TestEntityCountersContinueFromExistingIDs(t *testing.T) {
	counters := NewEntityCounter()
	counters.NewID(types.EntityBoulder)
	counters.NewID(types.EntityBoulder)
	counters.Observe(ecs.EntityID("boulder-3"))

	if got, want := counters.NewID(types.EntityBoulder), ecs.EntityID("boulder-4"); got != want {
		t.Fatalf("NewID() = %q, want %q", got, want)
	}
}

func TestEntityCountersRoundTrip(t *testing.T) {
	counters := NewEntityCounter()
	counters.NewID(types.EntityBoulder)

	var buffer bytes.Buffer
	if err := counters.WriteTo(NewTextWriter(&buffer)); err != nil {
		t.Fatal(err)
	}

	restored := NewEntityCounter()
	if err := restored.ReadFrom(NewTextReader(&buffer)); err != nil {
		t.Fatal(err)
	}

	if got, want := restored.NewID(types.EntityBoulder), ecs.EntityID("boulder-2"); got != want {
		t.Fatalf("NewID() after round trip = %q, want %q", got, want)
	}
}
