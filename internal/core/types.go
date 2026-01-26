package core

type Location struct {
	ID     int
	X      float64
	Y      float64
	Demand int
}

// represents a node in a doubly linked list
type Node struct {
	Location Location
	Next     *Node
	Prev     *Node
	// helpers to 2-opt*
	TailDemand   int //
	HeadDemand int
}

// represents a doubly linked list of Locations
type Route struct {
	Head        *Node
	Tail        *Node
	Size        int
	TotalDemand int
}
