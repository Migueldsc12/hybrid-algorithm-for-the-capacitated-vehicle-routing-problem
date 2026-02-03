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

// represents an instance of the CVRP
type CVRPInstance struct {
	// Identification
	Filename string
	Name 		string
	Comment  string
	
	// Specifications
	Type 		string
	Dimension int
	Capacity  int
	TotalDemand int

	// Node data
	Locations []Location
	DepotIDs  []int
	
	// Distances information
	EdgeWeightType string
	EdgeWeightFormat string
	NodeCoordType   string

	// Distance matrix
	distanceMatrix [][]float64
	

}

func (inst *CVRPInstance) DistanceMatrix() [][]float64 {
    if inst.distanceMatrix == nil && len(inst.Locations) > 0 {
        inst.distanceMatrix = BuildDistanceMatrix(inst.Locations)
    }
    return inst.distanceMatrix
}

func (inst *CVRPInstance) SetExplicitDistanceMatrix(matrix [][]float64) {
	inst.distanceMatrix = matrix
}
