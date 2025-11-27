package cvrp

import (
	"math"
	"os"
	"fmt"
	"encoding/json"
)

// represents a point with X and Y coordinates and an ID
type Location struct {
	ID int
	X float64
	Y float64
	Demand int
}

// represents a node in a doubly linked list
type Node struct {
	Location Location
	Next		 *Node
	Prev		 *Node
}

// represents a doubly linked list of Locations
type Route struct {
	Head *Node
	Tail *Node
	Size int
	TotalDemand int
}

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

// ----- Utility functions -----

// calculates the Euclidean distance between two Locations
func (l1 Location) Distance(l2 Location) float64 {
    dx := l1.X - l2.X
    dy := l1.Y - l2.Y
    return math.Sqrt(dx*dx + dy*dy)
}

// calculates the total distance of a Route
func TotalDistance(route *Route, locations[]Location) float64 {

	if route.Size ==0 { return 0.0}

	distance := 0.0
    current := route.Head
    
    for current != nil && current.Next != nil {
        from := current.Location.ID
        to := current.Next.Location.ID
        distance += locations[from].Distance(locations[to])
        current = current.Next
    }
    return distance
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

func routesIDs(routes []*Route) [][]int {
	result := [][]int{}
	for _, r := range routes {
		result = append(result, r.ToSlice())
	}
	return result
}

// save solution to JSON file
func SaveCVRPToJSON(locations []Location, routes []*Route, capacity int, filename string) error {
	nodesData, err := json.Marshal(locations)
	if err != nil {
		return err
	}
	routesData, err := json.Marshal(routesIDs(routes))
	if err != nil {
		return err
	}

	totalValue := 0.0
	for _, r := range routes {
		totalValue += TotalDistance(r, locations)
	}

	totalValue = math.Round(totalValue*100) / 100

	jsonStr := "{\n" +
		fmt.Sprintf("  \"capacity\": %d,\n", capacity) +
		fmt.Sprintf("  \"nodes\": %s,\n", nodesData) +
		fmt.Sprintf("  \"routes\": %s,\n", routesData) +
		fmt.Sprintf("  \"value\": %.2f\n", totalValue) +
		"}"

	return os.WriteFile(filename, []byte(jsonStr), 0644)
}