package core

import "testing"

func makeRoute(clientIDs ...int) *Route {
	r := NewRoute()
	depot := Location{ID: 0, Demand: 0}
	r.Append(depot)
	for _, id := range clientIDs {
		r.Append(Location{ID: id, Demand: 1})
	}
	r.Append(depot)
	return r
}

func TestValidateSolution_valid(t *testing.T) {
	routes := []*Route{
		makeRoute(1, 2),
		makeRoute(3),
	}
	if err := ValidateSolution(routes, 4); err != nil {
		t.Fatalf("expected valid: %v", err)
	}
}

func TestValidateSolution_duplicateAcrossRoutes(t *testing.T) {
	r1 := makeRoute(1, 2)
	r2 := makeRoute(2, 3)
	if err := ValidateSolution([]*Route{r1, r2}, 4); err == nil {
		t.Fatal("expected duplicate client error")
	}
}

func TestValidateSolution_headNotDepot(t *testing.T) {
	r := NewRoute()
	r.Append(Location{ID: 1, Demand: 1})
	r.Append(Location{ID: 0, Demand: 0})
	if err := ValidateSolution([]*Route{r}, 2); err == nil {
		t.Fatal("expected head not depot error")
	}
}

func TestValidateSolution_missingClient(t *testing.T) {
	r := makeRoute(1)
	if err := ValidateSolution([]*Route{r}, 4); err == nil {
		t.Fatal("expected missing client error")
	}
}

func TestValidateSolution_sharedNodeCorruption(t *testing.T) {
	r1 := makeRoute(1, 2, 3)
	r2 := makeRoute(4, 5)

	// Simulate Prolog boundary corruption: route2 head links into route1's chain.
	shared := r1.GetNodeAt(2) // client 2
	tail2 := r2.Tail
	r2.Head.Next = shared
	shared.Prev = r2.Head
	tail2.Prev = r1.Tail.Prev
	r1.Tail.Prev.Next = tail2

	if err := ValidateSolution([]*Route{r1, r2}, 6); err == nil {
		t.Fatal("expected validation to fail on shared-node corruption")
	}
}
