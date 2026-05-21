package spatialGrid

import (
	"testing"

	"github.com/Migueldsc12/Tesis/internal/core"
)

func TestBuildSlot_rejectsReservedBoundary(t *testing.T) {
	r := core.NewRoute()
	depot := core.Location{ID: 0}
	r.Append(depot)
	n1 := r.Tail
	r.Append(core.Location{ID: 1, Demand: 1})
	n2 := r.Tail
	r.Append(core.Location{ID: 2, Demand: 1})
	n3 := r.Tail
	r.Append(depot)

	segment := []*core.Node{n2}
	reserved := map[*core.Node]bool{n1: true} // n1 is prev boundary of segment

	_, ok := buildSlot(r, segment, 1, reserved)
	if ok {
		t.Fatal("expected buildSlot to reject segment whose prev boundary is reserved")
	}

	_, ok = buildSlot(r, segment, 1, nil)
	if !ok {
		t.Fatal("expected buildSlot to succeed without reservation")
	}
	_ = n3
}
