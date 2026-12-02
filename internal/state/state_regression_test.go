package state

import (
	"testing"

	"github.com/jkong7/vigil/internal/config"
)

func TestSnapshotsOwnLastResult(t *testing.T) {
	tr := NewTracker([]config.Monitor{{Name: "api", FailAfter: 1}}, 2)
	tr.Observe(res(false, 1))

	first, _ := tr.Get("api")
	second := tr.All()[0]
	first.Last.Error = "changed by caller"

	next, _ := tr.Get("api")
	if second.Last.Error != "boom" || next.Last.Error != "boom" {
		t.Fatalf("snapshot edit leaked into existing and fresh snapshots: %q, %q",
			second.Last.Error, next.Last.Error)
	}
}
