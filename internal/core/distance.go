package core

import "math"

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

//  calculates the total solution distance
func TotalSolutionDistance(routes []*Route, locations []Location) float64 {
    total := 0.0
    for _, route := range routes {
        total += TotalDistance(route, locations)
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