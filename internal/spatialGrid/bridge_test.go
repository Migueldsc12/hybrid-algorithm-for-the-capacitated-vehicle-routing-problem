package spatialGrid

import (
	"testing"

	"github.com/Migueldsc12/Tesis/internal/core"
)

func buildTwoRouteSolution() ([]*core.Route, int) {
	depot := core.Location{ID: 0, Demand: 0}

	r1 := core.NewRoute()
	r1.Append(depot)
	c1 := core.Location{ID: 1, Demand: 5}
	c2 := core.Location{ID: 2, Demand: 5}
	r1.Append(c1)
	n1 := r1.Tail
	r1.Append(c2)
	n2 := r1.Tail
	r1.Append(depot)

	r2 := core.NewRoute()
	r2.Append(depot)
	c3 := core.Location{ID: 3, Demand: 5}
	r2.Append(c3)
	n3 := r2.Tail
	r2.Append(depot)

	_ = n1
	_ = n2
	_ = n3

	return []*core.Route{r1, r2}, 4
}

func TestApplyZoneSolution_rejectsCorruptingSwap(t *testing.T) {
	routes, dim := buildTwoRouteSolution()
	r1, r2 := routes[0], routes[1]

	// Zone on r1: segment [n2], boundaries depot-n2 and n2-depot end
	n2 := r1.Head.Next.Next
	zone := Zone{
		Slots: []*ZoneSlot{{
			Route:        r1,
			SlotIdx:      1,
			Nodes:        []*core.Node{n2},
			PrevBoundary: r1.Head,
			NextBoundary: r1.Tail,
			LoadOutside:  5,
		}},
		AllNodes: []*core.Node{n2},
	}

	// Prolog output moves node 2 to r2 slot — would break r1 chain if boundaries stale
	output := "[[],[2]]"
	zone2 := Zone{
		Slots: []*ZoneSlot{
			{
				Route: r1, SlotIdx: 1,
				Nodes: []*core.Node{n2},
				PrevBoundary: r1.Head, NextBoundary: r1.Tail,
				LoadOutside: 5,
			},
			{
				Route: r2, SlotIdx: 2,
				Nodes:        []*core.Node{},
				PrevBoundary: r2.Head, NextBoundary: r2.Tail,
				LoadOutside:  5,
			},
		},
		AllNodes: []*core.Node{n2},
	}
	_ = zone

	_, err := ApplyZoneSolution(output, zone2, routes, dim, 100, nil)
	if err != nil {
		// May fail validation or capacity — either is acceptable vs silent corruption
		return
	}
	if err := core.ValidateSolution(routes, dim); err != nil {
		t.Fatalf("solution must stay valid after apply: %v", err)
	}
}

func TestApplyZoneSolution_validReorder(t *testing.T) {
	routes, dim := buildTwoRouteSolution()
	r1 := routes[0]
	n1 := r1.Head.Next
	n2 := n1.Next

	zone := Zone{
		Slots: []*ZoneSlot{{
			Route:        r1,
			SlotIdx:      1,
			Nodes:        []*core.Node{n2},
			PrevBoundary: n1,
			NextBoundary: r1.Tail,
			LoadOutside:  5,
		}},
		AllNodes: []*core.Node{n2},
	}

	// Same slot, same node — trivial valid reorder
	output := "[[2]]"
	rollback, err := ApplyZoneSolution(output, zone, routes, dim, 100, nil)
	if err != nil {
		t.Fatalf("expected valid apply: %v", err)
	}
	if rollback == nil {
		t.Fatal("expected rollback func")
	}
	if err := core.ValidateSolution(routes, dim); err != nil {
		t.Fatalf("solution invalid: %v", err)
	}
}
