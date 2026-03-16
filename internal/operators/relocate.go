package operators

import (
	"github.com/Migueldsc12/Tesis/internal/core"
)

func Relocate(routes []*core.Route, distMatrix [][]float64, capacity int) ([]*core.Route, bool) {

	improvedAny := false
	maxPasses := 15 // Límite para evitar recálculos en instancias grandes
	pass := 0

	for {
		pass++
		bestDelta := -0.0001
		var bestNodeToMove *core.Node
		var bestOriginRoute, bestTargetRoute *core.Route
		var bestInsertionNodePrev *core.Node // El nodo DESPUÉS del cual insertaremos

		// Buscamos sobre todas las combinaciones de rutas diferentes
		for i := 0; i < len(routes); i++ {
			for j := 0; j < len(routes); j++ {
				if i == j {
					continue // Relocate normalmente opera inter-ruta, intra-ruta ya lo cubre 3-opt
				}

				rOrigin := routes[i]
				rTarget := routes[j]

				// Iterador para el nodo a mover (Node A)
				currMove := rOrigin.Head.Next
				for currMove != nil && currMove.Next != nil { // No movemos Head ni Tail

					// Validar capacidad de la ruta destino
					demand := currMove.Location.Demand
					if rTarget.TotalDemand+demand > capacity {
						currMove = currMove.Next
						continue
					}

					// Costo de remover currMove de rOrigin
					p1 := currMove.Prev
					s1 := currMove.Next
					removedCost := distMatrix[p1.Location.ID][currMove.Location.ID] +
						distMatrix[currMove.Location.ID][s1.Location.ID]

					addedCostOrigin := distMatrix[p1.Location.ID][s1.Location.ID]

					deltaOrigin := addedCostOrigin - removedCost

					// Ahora buscamos la mejor posición de inserción en rTarget
					currInsertPrev := rTarget.Head // Puede ser insertado justo después del Head
					for currInsertPrev != nil && currInsertPrev != rTarget.Tail {

						currInsertNext := currInsertPrev.Next

						// Costo de romper el enlace currInsertPrev -> currInsertNext
						removedCostTarget := distMatrix[currInsertPrev.Location.ID][currInsertNext.Location.ID]
						
						// Costo de insertar currMove en el medio
						addedCostTarget := distMatrix[currInsertPrev.Location.ID][currMove.Location.ID] +
							distMatrix[currMove.Location.ID][currInsertNext.Location.ID]

						deltaTarget := addedCostTarget - removedCostTarget

						totalDelta := deltaOrigin + deltaTarget

						if totalDelta < bestDelta {
							bestDelta = totalDelta
							bestNodeToMove = currMove
							bestOriginRoute = rOrigin
							bestTargetRoute = rTarget
							bestInsertionNodePrev = currInsertPrev
						}

						currInsertPrev = currInsertNext
					}
					currMove = currMove.Next
				}
			}
		}

		// Si encontramos una mejora válida, aplicamos la reubicación físicamente
		if bestNodeToMove != nil && bestInsertionNodePrev != nil {
			applyRelocate(bestNodeToMove, bestOriginRoute, bestTargetRoute, bestInsertionNodePrev)
			improvedAny = true
			if pass >= maxPasses {
				break
			}
		} else {
			break // Convergencia natural
		}
	}

	// Limpiar rutas vacías (Relocate puede vaciar una ruta completa)
	cleanedRoutes := make([]*core.Route, 0, len(routes))
	for _, r := range routes {
		if r.Size > 0 {
			cleanedRoutes = append(cleanedRoutes, r)
		}
	}

	return cleanedRoutes, improvedAny
}

// applyRelocate extrae nodeToMove de originRoute y lo inserta después de insertionPrev en targetRoute.
// Actualiza los punteros, tamaños y demandas de ambas rutas.
func applyRelocate(nodeToMove *core.Node, originRoute *core.Route, targetRoute *core.Route, insertionPrev *core.Node) {

	// 1. Extraer el nodo de la ruta origen
	p1 := nodeToMove.Prev
	s1 := nodeToMove.Next

	p1.Next = s1
	s1.Prev = p1

	originRoute.Size--
	originRoute.TotalDemand -= nodeToMove.Location.Demand

	// 2. Insertar el nodo en la ruta destino
	s2 := insertionPrev.Next

	insertionPrev.Next = nodeToMove
	nodeToMove.Prev = insertionPrev

	nodeToMove.Next = s2
	if s2 != nil {
		s2.Prev = nodeToMove
	}

	targetRoute.Size++
	targetRoute.TotalDemand += nodeToMove.Location.Demand
}
