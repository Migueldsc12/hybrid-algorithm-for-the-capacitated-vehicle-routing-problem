package operators

import (
	"github.com/Migueldsc12/Tesis/internal/core"
)

// SwapOperator busca el mejor intercambio posible entre dos clientes
// e itera hasta convergencia o hasta un límite de pasadas para balancear calidad/tiempo.
func SwapOperator(routes []*core.Route, distMatrix [][]float64, capacity int) bool {

	improvedAny := false
	maxPasses := 10 // Límite duro para evitar O(N²) casi infinito
	pass := 0

	for {
		pass++
		bestDelta := -0.0001 // Negativo para asegurar mejora real
		var bestNodeA, bestNodeB *core.Node
		var bestRouteA, bestRouteB *core.Route

		// Iteramos sobre todas las combinaciones de rutas
		for i := 0; i < len(routes); i++ {
			for j := i; j < len(routes); j++ {

				r1 := routes[i]
				r2 := routes[j]

				// Iterador para el nodo A: Empezamos después del Head
				currA := r1.Head.Next
				for currA != nil && currA.Next != nil {

					// Iterador para el nodo B
					currB := r2.Head.Next
					if i == j {
						currB = currA.Next
					}

					for currB != nil && currB.Next != nil {

						// Validación de Capacidad
						if i != j {
							diff := currB.Location.Demand - currA.Location.Demand
							if r1.TotalDemand+diff > capacity {
								currB = currB.Next
								continue
							}
							if r2.TotalDemand-diff > capacity {
								currB = currB.Next
								continue
							}
						}

						// Calcular el impacto en la distancia
						delta := calculateLinkedListSwapDelta(currA, currB, distMatrix)

						if delta < bestDelta {
							bestDelta = delta
							bestNodeA = currA
							bestNodeB = currB
							bestRouteA = r1
							bestRouteB = r2
						}

						currB = currB.Next
					}
					currA = currA.Next
				}
			}
		}

		// Si encontramos una mejora, aplicamos el mejor cambio encontrado
		if bestNodeA != nil && bestNodeB != nil {
			applyLinkedListSwap(bestNodeA, bestNodeB, bestRouteA, bestRouteB)
			improvedAny = true
			if pass >= maxPasses {
				break // Límite de seguridad alcanzado
			}
		} else {
			break // No hay más mejoras, convergencia natural
		}
	}

	return improvedAny
}

// calculateLinkedListSwapDelta calcula el costo usando los punteros Next/Prev
func calculateLinkedListSwapDelta(n1, n2 *core.Node, dist [][]float64) float64 {

	id1 := n1.Location.ID
	id2 := n2.Location.ID

	// Punteros a vecinos
	p1, s1 := n1.Prev.Location.ID, n1.Next.Location.ID
	p2, s2 := n2.Prev.Location.ID, n2.Next.Location.ID

	// CASO 1: Nodos adyacentes en la misma ruta (n1 -> n2)
	if n1.Next == n2 {

		removed := dist[p1][id1] + dist[id2][s2]

		added := dist[p1][id2] + dist[id1][s2]

		return added - removed
	}

	// CASO 2: Nodos no adyacentes
	removed := dist[p1][id1] + dist[id1][s1] + dist[p2][id2] + dist[id2][s2]

	added := dist[p1][id2] + dist[id2][s1] + dist[p2][id1] + dist[id1][s2]

	return added - removed
}

// applyLinkedListSwap intercambia los datos de los nodos y actualiza demandas de ruta
func applyLinkedListSwap(n1, n2 *core.Node, r1, r2 *core.Route) {

	// 1. Intercambio de datos
	tempLoc := n1.Location
	n1.Location = n2.Location
	n2.Location = tempLoc

	// 2. Actualizar Demanda Total de las Rutas
	if r1 != r2 {

		demandOriginallyInR1 := n2.Location.Demand

		demandOriginallyInR2 := n1.Location.Demand

		r1.TotalDemand = r1.TotalDemand - demandOriginallyInR1 + demandOriginallyInR2
		r2.TotalDemand = r2.TotalDemand - demandOriginallyInR2 + demandOriginallyInR1

	}

}