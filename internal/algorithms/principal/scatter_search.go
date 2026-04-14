package principal

import (
	"fmt"
	"math"
	"sort"

	"github.com/Migueldsc12/Tesis/internal/algorithms/population"
	"github.com/Migueldsc12/Tesis/internal/core"
	"github.com/Migueldsc12/Tesis/internal/operators"
)

// Constantes del Scatter Search Standard
const (
	PSize      = 100 
	RefSetSize = 10  
	b1 = RefSetSize / 2
)

// Individual encapsula una solución para facilitar el manejo en listas
type Individual struct {
	Routes []*core.Route
	Cost   float64
}

func costKey(cost float64) int64 {
	const precision = 10000.0
	return int64(math.Round(cost * precision))
}

// ScatterSearch implementa el algoritmo canónico
func ScatterSearch(locations []core.Location, capacity int) []*core.Route {
	
	// Pre-calcular matriz de distancias
	distMatrix := core.BuildDistanceMatrix(locations)

	fmt.Println("--- Fase 1: Generación de Diversificación ---")
	// 1. Generar Población P y 2. Mejorarla
	P := generateDiversePool(locations, capacity, distMatrix)

	fmt.Println("--- Fase 2: Construcción Inicial del RefSet ---")
	// 3. Construir el Reference Set inicial
	RefSet := buildRefSet(P)

	fmt.Printf("RefSet Inicial: Mejor Costo = %.2f\n", RefSet[0].Cost)

	// Bucle Principal
	iter := 0
	for {
		iter++
		newSolutions := []*Individual{}

		// 4. Generación de Subconjuntos 
		// Tipo 1: Todos los pares
		for i := 0; i < len(RefSet); i++ {
			for j := i + 1; j < len(RefSet); j++ {
				
				parentA := RefSet[i]
				parentB := RefSet[j]

				// 5. Método de Combinación
				childRoutes := operators.OXTrainer(parentA.Routes, parentB.Routes, locations, capacity, distMatrix)

				// Mejora inter-ruta: Inserción directa
				childRoutes, _ = operators.Relocate(childRoutes, distMatrix, capacity)

				// Mejora ligera al hijo: solo 2-opt intra-ruta (la optimización pesada la hace Golden Ball)
				for _, r := range childRoutes {
					operators.TwoOpt(r, distMatrix)
				}

				childCost := calculateTotalCost(childRoutes, distMatrix)
				
				// Evitar duplicados exactos en costo
				if math.Abs(childCost-parentA.Cost) > 0.001 && math.Abs(childCost-parentB.Cost) > 0.001 {
					newSolutions = append(newSolutions, &Individual{
						Routes: childRoutes,
						Cost:   childCost,
					})
				}
			}
		}

		// 3. Actualización del Reference Set 
		changed := updateRefSet(RefSet, newSolutions)

		fmt.Printf("Iteración %d: Mejor Global = %.4f (Cambios en RefSet: %v)\n", iter, RefSet[0].Cost, changed)

		// Criterio de Parada: Si el RefSet no cambió en esta iteración, terminamos.
		// (En versiones avanzadas aquí se haría un "Rebuild" del RefSet)
		if !changed {
			break
		}
	}

	return RefSet[0].Routes
}

// --------------------------------------------------------------------------
// MÉTODOS AUXILIARES ESTRUCTURALES
// --------------------------------------------------------------------------

// generateDiversePool crea PSize soluciones usando Greedy Probabilístico + Mejora
func generateDiversePool(locs []core.Location, cap int, dist [][]float64) []*Individual {
	pool := []*Individual{}
	
	// Usamos un mapa para evitar soluciones idénticas
	seenCosts := make(map[int64]bool)

	attempts := 0
	for len(pool) < PSize && attempts < PSize*5 {
		attempts++
		
		// Generar
		routes := population.GreedyProbabilistic(locs, cap, dist)
		
		// Mejora ligera para el pool: solo 2-opt intra-ruta (rápido)
		for _, r := range routes {
			operators.TwoOpt(r, dist)
		}
		
		cost := calculateTotalCost(routes, dist)

		// Si es único, lo agregamos
		key := costKey(cost)
		if !seenCosts[key] {
			pool = append(pool, &Individual{Routes: routes, Cost: cost})
			seenCosts[key] = true
		}
	}
	return pool
}

// buildRefSet selecciona los b1 mejores y los b2 más diversos
func buildRefSet(pool []*Individual) []*Individual {
	refSet := []*Individual{}

	// Ordenar el pool por calidad
	sort.Slice(pool, func(i, j int) bool {
		return pool[i].Cost < pool[j].Cost
	})

	// 1. Agregar las b1 mejores soluciones 
	limit := b1
	if len(pool) < limit { limit = len(pool) }
	
	for i := 0; i < limit; i++ {
		refSet = append(refSet, pool[i])
	}
	
	// Eliminar del pool los que ya están en RefSet para no repetir
	pool = pool[limit:]

	// 2. Agregar las b2 soluciones más diversas
	for len(refSet) < RefSetSize && len(pool) > 0 {
		bestCandidateIdx := -1
		maxMinDist := -1.0

		for i, cand := range pool {
			// Calcular la distancia mínima de este candidato contra todo el RefSet actual
			minDist := math.MaxFloat64
			for _, ref := range refSet {
				d := calculateDistance(cand, ref)
				if d < minDist {
					minDist = d
				}
			}

			// Queremos el candidato que tenga la mayor distancia mínima
			if minDist > maxMinDist {
				maxMinDist = minDist
				bestCandidateIdx = i
			}
		}

		if bestCandidateIdx != -1 {
			refSet = append(refSet, pool[bestCandidateIdx])
			// Eliminar del pool
			pool[bestCandidateIdx] = pool[len(pool)-1]
			pool = pool[:len(pool)-1]
		} else {
			break
		}
	}

	// Reordenar RefSet final por costo
	sort.Slice(refSet, func(i, j int) bool {
		return refSet[i].Cost < refSet[j].Cost
	})

	return refSet
}

// updateRefSet actualiza el conjunto de referencia si los hijos son mejores
func updateRefSet(refSet []*Individual, children []*Individual) bool {
	changed := false

	// Ordenamos hijos por costo
	sort.Slice(children, func(i, j int) bool {
		return children[i].Cost < children[j].Cost
	})

	for _, child := range children {
		worstIdx := len(refSet) - 1
		worstInRefStep := refSet[worstIdx]

		if child.Cost < worstInRefStep.Cost {
			// Verificar que no sea una copia exacta de uno que ya existe 
			isDuplicate := false
			for _, existing := range refSet {
				if math.Abs(existing.Cost - child.Cost) < 0.001 {
					isDuplicate = true
					break
				}
			}

			if !isDuplicate {
				// Reemplazar al peor y reordenar
				refSet[worstIdx] = child
				sort.Slice(refSet, func(i, j int) bool {
					return refSet[i].Cost < refSet[j].Cost
				})
				changed = true
			}
		}
	}
	return changed
}

// calculateDistance mide la diversidad entre dos soluciones CVRP.
func calculateDistance(solA, solB *Individual) float64 {
	edgesA := getEdges(solA.Routes)
	edgesB := getEdges(solB.Routes)

	diff := 0
	// Contamos aristas en A que no están en B
	for k := range edgesA {
		if !edgesB[k] {
			diff++
		}
	}
	return float64(diff)
}

// getEdges convierte rutas en un mapa de aristas "u-v" para comparación rápida
func getEdges(routes []*core.Route) map[string]bool {
	edges := make(map[string]bool)
	for _, r := range routes {
		curr := r.Head
		if curr != nil && curr.Location.ID == 0 { curr = curr.Next }
		
		var prevID int = 0 // Asumimos que viene del depósito
		for curr != nil {
			id := curr.Location.ID
			if id != 0 {
				// Ordenar par para que 1-2 sea igual a 2-1 
				u, v := prevID, id
				if u > v { u, v = v, u }
				edges[fmt.Sprintf("%d-%d", u, v)] = true
				prevID = id
			}
			curr = curr.Next
		}
		// Arista final al depósito
		u, v := prevID, 0
		if u > v { u, v = v, u }
		edges[fmt.Sprintf("%d-%d", u, v)] = true
	}
	return edges
}

// Helper para costo
func calculateTotalCost(routes []*core.Route, distMatrix [][]float64) float64 {
	return core.TotalCost(routes, distMatrix)
}

func ScatterSearchPool(
	initialSolutions [][]*core.Route,
	locations []core.Location,
	distMatrix [][]float64,
	capacity int,
	maxIterations int,
) [][]*core.Route {

	if distMatrix == nil {
		distMatrix = core.BuildDistanceMatrix(locations)
	}

	fmt.Println("--- ScatterSearchPool: Construyendo pool inicial ---")

	// 1. Convertir soluciones externas a Individuals y mejorarlas
	pool := make([]*Individual, 0, len(initialSolutions))
	seenCosts := make(map[int64]bool)

	for _, routes := range initialSolutions {
		// Mejora ligera para el pool: solo 2-opt intra-ruta (rápido)
		for _, r := range routes {
			operators.TwoOpt(r, distMatrix)
		}

		cost := calculateTotalCost(routes, distMatrix)
		key := costKey(cost)
		if !seenCosts[key] {
			pool = append(pool, &Individual{Routes: routes, Cost: cost})
			seenCosts[key] = true
		}
	}

	fmt.Printf("Pool diverso: %d soluciones únicas de %d iniciales\n", len(pool), len(initialSolutions))

	// 2. Construir el Reference Set inicial
	refSet := buildRefSet(pool)

	fmt.Printf("RefSet Inicial: Mejor Costo = %.2f\n", refSet[0].Cost)

	// 3. Bucle Principal con límite de iteraciones
	for iter := 0; iter < maxIterations; iter++ {
		newSolutions := []*Individual{}

		// Generación de subconjuntos: todos los pares
		for i := 0; i < len(refSet); i++ {
			for j := i + 1; j < len(refSet); j++ {
				parentA := refSet[i]
				parentB := refSet[j]

				// Combinación con OX
				childRoutes := operators.OXTrainer(parentA.Routes, parentB.Routes, locations, capacity, distMatrix)

				// Mejora inter-ruta: Inserción directa
				childRoutes, _ = operators.Relocate(childRoutes, distMatrix, capacity)

				// Mejora ligera al hijo: solo 2-opt intra-ruta
				for _, r := range childRoutes {
					operators.TwoOpt(r, distMatrix)
				}

				childCost := calculateTotalCost(childRoutes, distMatrix)

				// Evitar duplicados exactos
				if math.Abs(childCost-parentA.Cost) > 0.001 && math.Abs(childCost-parentB.Cost) > 0.001 {
					newSolutions = append(newSolutions, &Individual{
						Routes: childRoutes,
						Cost:   childCost,
					})
				}
			}
		}

		// Actualización del RefSet
		changed := updateRefSet(refSet, newSolutions)

		fmt.Printf("ScatterSearchPool Iter %d: Mejor = %.4f (Cambios: %v)\n", iter+1, refSet[0].Cost, changed)

		if !changed {
			fmt.Println("ScatterSearchPool: Convergencia alcanzada.")
			break
		}
	}

	// 4. Extraer las soluciones del RefSet final
	result := make([][]*core.Route, len(refSet))
	for i, ind := range refSet {
		result[i] = ind.Routes
	}

	fmt.Printf("ScatterSearchPool: Retornando %d soluciones refinadas\n", len(result))
	return result
}