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