package core

import "math"

func (l1 Location) Distance(l2 Location) float64 {
    dx := l1.X - l2.X
    dy := l1.Y - l2.Y
    return math.Sqrt(dx*dx + dy*dy)
}

// calculates the total distance of a Route
func (r *Route) TotalDistance() float64 {
    if r.Size == 0 { return 0.0 }
    
    distance := 0.0
    current := r.Head
    
    for current != nil && current.Next != nil {
        distance += current.Location.Distance(current.Next.Location)
        current = current.Next
    }
    return distance
}

// builds distance matrix
func BuildDistanceMatrix(locations []Location) [][]float64 {
	n := len(locations)
	distanceMatrix := make([][]float64, n)

	for i := range distanceMatrix {
		distanceMatrix[i] = make([]float64, n)
		for j := range distanceMatrix[i] {
			// Usamos la función Distance del modelo core
			distanceMatrix[i][j] = locations[i].Distance(locations[j])
		}
	}

	return distanceMatrix
}