package core

import "math"

func (l1 Location) Distance(l2 Location) float64 {
    dx := l1.X - l2.X
    dy := l1.Y - l2.Y
    return math.Sqrt(dx*dx + dy*dy)
}

func distanceFromMatrixOrCoordinates(a, b Location, distMatrix [][]float64) float64 {
	if distMatrix != nil &&
		a.ID >= 0 && a.ID < len(distMatrix) &&
		b.ID >= 0 && b.ID < len(distMatrix[a.ID]) {
		return distMatrix[a.ID][b.ID]
	}
	return a.Distance(b)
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

// TotalDistanceWithMatrix calculates route cost using the provided matrix.
// If matrix indexes are unavailable, it safely falls back to coordinate distance.
func (r *Route) TotalDistanceWithMatrix(distMatrix [][]float64) float64 {
	if r.Size == 0 {
		return 0.0
	}

	distance := 0.0
	current := r.Head

	for current != nil && current.Next != nil {
		distance += distanceFromMatrixOrCoordinates(current.Location, current.Next.Location, distMatrix)
		current = current.Next
	}
	return distance
}

func TotalCost(routes []*Route, distMatrix [][]float64) float64 {
	total := 0.0
	for _, route := range routes {
		total += route.TotalDistanceWithMatrix(distMatrix)
	}
	return total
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