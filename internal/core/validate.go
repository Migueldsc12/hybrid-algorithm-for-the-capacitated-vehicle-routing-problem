package core

import "fmt"

// ValidateSolution checks that routes form a valid CVRP solution:
// each route is a depot→clients→depot chain, all clients appear exactly once,
// and there are no cycles or shared nodes between routes.
func ValidateSolution(routes []*Route, dimension int) error {
	if dimension <= 1 {
		return fmt.Errorf("invalid dimension: %d", dimension)
	}

	expectedClients := dimension - 1
	clientCounts := make(map[int]int)
	totalClients := 0

	for ri, r := range routes {
		if r == nil {
			continue
		}
		if r.Head == nil {
			continue
		}

		if r.Head.Location.ID != 0 {
			return fmt.Errorf("route %d: head is not depot (id=%d)", ri+1, r.Head.Location.ID)
		}

		visited := make(map[int]int)
		steps := 0
		maxSteps := dimension * 2
		var last *Node

		for n := r.Head; n != nil; n = n.Next {
			steps++
			if steps > maxSteps {
				return fmt.Errorf("route %d: cycle or chain too long (> %d steps)", ri+1, maxSteps)
			}
			id := n.Location.ID
			visited[id]++
			if id != 0 {
				clientCounts[id]++
				totalClients++
			}
			last = n
		}

		if last == nil || last.Location.ID != 0 {
			return fmt.Errorf("route %d: does not end at depot (last id=%v)", ri+1, nodeID(last))
		}

		for id, cnt := range visited {
			if id != 0 && cnt > 1 {
				return fmt.Errorf("route %d: duplicate client %d within route", ri+1, id)
			}
		}
	}

	if totalClients != expectedClients {
		return fmt.Errorf("client count mismatch: have %d, expected %d", totalClients, expectedClients)
	}

	var duplicates []int
	for id, cnt := range clientCounts {
		if cnt > 1 {
			duplicates = append(duplicates, id)
		}
	}
	if len(duplicates) > 0 {
		if len(duplicates) > 5 {
			duplicates = duplicates[:5]
		}
		return fmt.Errorf("duplicate clients across routes: %v", duplicates)
	}

	for clientID := 1; clientID < dimension; clientID++ {
		if clientCounts[clientID] == 0 {
			return fmt.Errorf("missing client id=%d (1-based node %d)", clientID, clientID+1)
		}
	}

	return nil
}

func nodeID(n *Node) int {
	if n == nil {
		return -1
	}
	return n.Location.ID
}

// RecomputeAllMetrics rebuilds Head, Tail, Size, and TotalDemand for every route
// by walking the linked list from the depot at Head.
func RecomputeAllMetrics(routes []*Route) {
	for _, r := range routes {
		if r == nil {
			continue
		}
		rebuildRouteFromHead(r)
	}
}

func rebuildRouteFromHead(r *Route) {
	if r.Head == nil {
		r.Tail = nil
		r.Size = 0
		r.TotalDemand = 0
		return
	}

	curr := r.Head
	steps := 0
	for curr.Prev != nil && curr.Location.ID != 0 {
		curr = curr.Prev
		steps++
		if steps > 100000 {
			return
		}
	}
	r.Head = curr

	size := 0
	demand := 0
	var tail *Node
	for n := r.Head; n != nil; n = n.Next {
		size++
		demand += n.Location.Demand
		tail = n
	}
	r.Size = size
	r.TotalDemand = demand
	r.Tail = tail
}
