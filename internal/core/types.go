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
	TailDemand int //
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
	Name     string
	Comment  string

	// Specifications
	Type        string
	Dimension   int
	Capacity    int
	TotalDemand int

	// Node data
	Locations []Location
	DepotIDs  []int

	// Distances information
	EdgeWeightType   string
	EdgeWeightFormat string
	NodeCoordType    string

	// Distance matrix
	distanceMatrix    [][]float64
	matrixCalculated  bool
	hasExplicitMatrix bool
}

func (inst *CVRPInstance) DistanceMatrix() [][]float64 {
	if inst.distanceMatrix == nil && len(inst.Locations) > 0 {
		inst.distanceMatrix = BuildDistanceMatrix(inst.Locations)
		inst.matrixCalculated = true
	}
	return inst.distanceMatrix
}

// PrecalculateDistanceMatrix fuerza el cálculo anticipado de la matriz
func (inst *CVRPInstance) PrecalculateDistanceMatrix() {
	if !inst.matrixCalculated && len(inst.Locations) > 0 {
		inst.distanceMatrix = BuildDistanceMatrix(inst.Locations)
		inst.matrixCalculated = true
	}
}

func (inst *CVRPInstance) GetDistanceMatrix() [][]float64 {
	return inst.DistanceMatrix()
}

func (inst *CVRPInstance) HasDistanceMatrix() bool {
	return inst.matrixCalculated
}

func (inst *CVRPInstance) HasExplicitDistanceMatrix() bool {
	return inst.hasExplicitMatrix
}

func (inst *CVRPInstance) SetExplicitDistanceMatrix(matrix [][]float64) {
	if matrix == nil {
		inst.distanceMatrix = nil
		inst.matrixCalculated = false
		inst.hasExplicitMatrix = false
		return
	}
	// Make a deep copy to avoid external mutation of the internal matrix
	inst.distanceMatrix = make([][]float64, len(matrix))
	for i := range matrix {
		inst.distanceMatrix[i] = make([]float64, len(matrix[i]))
		copy(inst.distanceMatrix[i], matrix[i])
	}
	inst.matrixCalculated = true
	inst.hasExplicitMatrix = true
}

func (inst *CVRPInstance) IsValid() bool {
	if inst.Dimension <= 0 {
		return false
	}
	if len(inst.Locations) != inst.Dimension {
		return false
	}
	if inst.Capacity <= 0 {
		return false
	}
	
	if len(inst.Locations) > 0 && inst.Locations[0].Demand != 0 {
		return false
	}
	return true
}
