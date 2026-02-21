package core

// ----- Route methods -----

// initializes and returns a new empty Route
func NewRoute() *Route {
	return &Route{Head: nil, Tail: nil, Size: 0}
}

// appends a new Location to the end of the Route
func (r *Route) Append(loc Location) {
	newNode := &Node{Location: loc, Next: nil, Prev: r.Tail}
	if r.Tail != nil {
		r.Tail.Next = newNode
	} else {
		r.Head = newNode
	}
	r.Tail = newNode
	r.Size++
	r.TotalDemand += loc.Demand
}

// deletes a given Node from the Route
func (r *Route) Delete(node *Node) {
	if node.Prev != nil {
		node.Prev.Next = node.Next
	} else {
		r.Head = node.Next
	}
	if node.Next != nil {
		node.Next.Prev = node.Prev
	} else {
		r.Tail = node.Prev
	}
	r.Size--
	r.TotalDemand -= node.Location.Demand
}

// gets a node at a specific index in the Route
func (r *Route) GetNodeAt(index int) *Node {
	if index < 0 || index >= r.Size {
		return nil
	}
	current := r.Head
	for i := 0; i < index; i++ {
		current = current.Next
	}
	return current
}

// converts the Route to a slice of Locations to facilitate processing
func (r *Route) ToSlice() []int {
	locations := make([]int, 0, r.Size)
	current := r.Head

	for current != nil {
		locations = append(locations, current.Location.ID)
		current = current.Next
	}
	return locations
}

// converts route slices to ID slices
func RoutesIDs(routes []*Route) [][]int {
	result := [][]int{}
	for _, r := range routes {
		result = append(result, r.ToSlice())
	}
	return result
}

// reverses a segment of the path between start and end (inclusive)
func (r *Route) ReverseSegment(start, end int) {

	// Validate indices
	if start < 0 || end >= r.Size || start >= end {
		return
	}

	startNode := r.GetNodeAt(start)
	endNode := r.GetNodeAt(end)

	if startNode == nil || endNode == nil {
		return
	}

	before := startNode.Prev
	after := endNode.Next

	// Reverse pointers inside the segment
	current := startNode
	var prev *Node = after

	for current != after {
		next := current.Next
		current.Next = prev
		current.Prev = next
		prev = current
		current = next
	}

	// Reconnect with the rest of the route
	if before != nil {
		before.Next = endNode
	} else {
		r.Head = endNode
	}
	endNode.Prev = before

	if after != nil {
		after.Prev = startNode
	} else {
		r.Tail = startNode
	}
	startNode.Next = after
}

func (r *Route) RecalculateSizeAndDemand() {
	size := 0
	totalDemand := 0
	current := r.Head
	for current != nil {
		size++
		totalDemand += current.Location.Demand
		current = current.Next
	}
	r.Size = size
	r.TotalDemand = totalDemand
}

func (r *Route) UpdateDemands() {
	headDemand := 0
	current := r.Head
	for current != nil {
		current.HeadDemand = headDemand
		headDemand += current.Location.Demand
		current = current.Next
	}

	tailDemand := 0
	current = r.Tail
	for current != nil {
		current.TailDemand = tailDemand
		tailDemand += current.Location.Demand
		current = current.Prev
	}
}

// Clone crea una copia profunda de la ruta.
// Genera una nueva estructura Route y nuevos Nodos, pero mantiene las referencias
// a las mismas Locations.
func (r *Route) Clone() *Route {
    newR := NewRoute() 
    
    if r == nil || r.Head == nil {
        return newR
    }

    curr := r.Head
    for curr != nil {
        if curr.Location.ID != 0 {
            newR.Append(curr.Location)
        }
        curr = curr.Next
    }
    
    return newR
}


