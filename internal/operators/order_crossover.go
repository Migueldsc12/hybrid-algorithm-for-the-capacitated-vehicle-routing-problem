package operators

import (
	"math/rand"

	"github.com/Migueldsc12/Tesis/internal/core"
)

// solutionToGiantTour convierte una solución completa en un solo array de clientes.
func solutionToGiantTour(routes []*core.Route) []int {
	
	giantTour := []int{}
	
	for _, r := range routes {
		// Iteramos solo los clientes intermedios.
		current := r.Head.Next
		for current != nil && current.Next != nil {
			giantTour = append(giantTour, current.Location.ID)
			current = current.Next
		}
	}
	return giantTour
}

// Aplica el operador OX estándar sobre dos permutaciones.
func orderCrossoverLogic(p1, p2 []int) []int {
	size := len(p1)
	child := make([]int, size)

	for i := range child {
		child[i] = -1
	}

	// 1. Seleccionar dos puntos de corte aleatorios
	cut1 := rand.Intn(size)
	cut2 := rand.Intn(size)
	if cut1 > cut2 {
		cut1, cut2 = cut2, cut1
	}

	// 2. Copiar el segmento del Padre 1 al Hijo
	copiedMap := make(map[int]bool)
	for i := cut1; i <= cut2; i++ {
		val := p1[i]
		child[i] = val
		copiedMap[val] = true
	}

	// 3. Rellenar el resto con el orden del Padre 2
	currentP2Idx := (cut2 + 1) % size
	currentChildIdx := (cut2 + 1) % size

	for i := 0; i < size; i++ {
		candidate := p2[currentP2Idx]

		if !copiedMap[candidate] {
			child[currentChildIdx] = candidate
			currentChildIdx = (currentChildIdx + 1) % size
		}

		currentP2Idx = (currentP2Idx + 1) % size
	}

	return child
}

// OXTrainer aplica el entrenamiento de cruce.
// Recibe distMatrix precalculada para evitar reconstruirla en Split.
func OXTrainer(player, captain []*core.Route, locations []core.Location, capacity int, distMatrix [][]float64) []*core.Route {

	// 1. Convertir a Giant Tours
	tourPlayer := solutionToGiantTour(player)
	tourCaptain := solutionToGiantTour(captain)

	// Validación rápida
	if len(tourPlayer) != len(tourCaptain) {
		return player
	}

	// 2. Aplicar Order Crossover
	childTour := []int{}
	if rand.Float64() < 0.5 {
		childTour = orderCrossoverLogic(tourPlayer, tourCaptain)
	} else {
		childTour = orderCrossoverLogic(tourCaptain, tourPlayer)
	}

	// 3. Decodificar usando Split (con distMatrix precalculada)
	newSolution := core.SplitOptimal(childTour, locations, capacity, distMatrix)

	return newSolution
}
