package population

import (
	"math"
	"math/rand"

	"github.com/Migueldsc12/Tesis/internal/core"
)

// Christofidescore genera rutas core usando el algoritmo de Christofides
// Recibe distMatrix precalculada para evitar reconstruirla.
func Christofidescore(locations []core.Location, capacity int, distMatrix [][]float64) []*core.Route {

	// 1. Usar la matriz de distancias precalculada
	n := len(locations)

	// 2. Obtener el Árbol de Expansión Mínima (MST) usando Prim
	mstAdj := getMSTPrim(distMatrix, n)

	// 3. Encontrar nodos con grado impar en el MST
	oddVertices := getOddDegreeVertices(mstAdj)

	// 4. Emparejamiento Perfecto de Peso Mínimo (Aproximación Greedy)
	matchingEdges := getGreedyMatching(oddVertices, distMatrix)

	// 5. Combinar MST y Matching para formar un Multigrafo
	multigraphAdj := combineGraphs(mstAdj, matchingEdges)

	// 6. Encontrar Circuito Euleriano
	eulerianTour := getEulerianTour(multigraphAdj, 0) // Empezamos en nodo 0 (depósito)

	// 7. Atajos para convertir a Hamiltoniano TSP Tour
	tspTour := makeTSPtour(eulerianTour)

	// 8. Dividir el Tour Gigante en rutas core respetando la capacidad
	return splitTourIntoRoutes(tspTour, locations, capacity)
}

// --- Paso 2: MST (Algoritmo de Prim) ---
func getMSTPrim(distMatrix [][]float64, n int) map[int][]int {
	parent := make([]int, n)
	key := make([]float64, n)
	visited := make([]bool, n)

	for i := 0; i < n; i++ {
		key[i] = math.MaxFloat64
		visited[i] = false
	}

	key[0] = 0
	parent[0] = -1

	for count := 0; count < n-1; count++ {
		// Elegir el vértice con la clave mínima del conjunto no visitado
		u := -1
		minVal := math.MaxFloat64
		for v := 0; v < n; v++ {
			if !visited[v] && key[v] < minVal {
				minVal = key[v]
				u = v
			}
		}

		visited[u] = true

		for v := 0; v < n; v++ {
			if distMatrix[u][v] > 0 && !visited[v] && distMatrix[u][v] < key[v] {
				parent[v] = u
				key[v] = distMatrix[u][v]
			}
		}
	}

	// Convertir a lista de adyacencia
	adj := make(map[int][]int)
	for i := 1; i < n; i++ {
		u, v := parent[i], i
		adj[u] = append(adj[u], v)
		adj[v] = append(adj[v], u)
	}
	return adj
}

// --- Paso 3: Grados Impares ---
func getOddDegreeVertices(adj map[int][]int) []int {
	odds := []int{}
	for node, neighbors := range adj {
		if len(neighbors)%2 != 0 {
			odds = append(odds, node)
		}
	}
	return odds
}

// --- Paso 4: Matching ---
func getGreedyMatching(oddVertices []int, distMatrix [][]float64) map[int][]int {
	matching := make(map[int][]int)
	visited := make(map[int]bool)

	// Barajamos aleatoriamente para proveer diversidad en las soluciones generadas
	rand.Shuffle(len(oddVertices), func(i, j int) {
		oddVertices[i], oddVertices[j] = oddVertices[j], oddVertices[i]
	})

	for len(visited) < len(oddVertices) {
		first := -1
		// Buscar el primer nodo no visitado
		for _, v := range oddVertices {
			if !visited[v] {
				first = v
				break
			}
		}
		if first == -1 {
			break
		}
		visited[first] = true

		bestMatch := -1
		minDist := math.MaxFloat64

		// Buscar el par más cercano
		for _, v := range oddVertices {
			if !visited[v] {
				if distMatrix[first][v] < minDist {
					minDist = distMatrix[first][v]
					bestMatch = v
				}
			}
		}

		if bestMatch != -1 {
			visited[bestMatch] = true
			matching[first] = append(matching[first], bestMatch)
			matching[bestMatch] = append(matching[bestMatch], first)
		}
	}
	return matching
}

// --- Paso 5: Combinar grafos ---
func combineGraphs(mst, matching map[int][]int) map[int][]int {
	multigraph := make(map[int][]int)

	// Copiar MST
	for u, neighbors := range mst {
		multigraph[u] = append(multigraph[u], neighbors...)
	}
	// Agregar Matching
	for u, neighbors := range matching {
		multigraph[u] = append(multigraph[u], neighbors...)
	}
	return multigraph
}

// --- Paso 6: Tour Euleriano ---
func getEulerianTour(adj map[int][]int, startNode int) []int {

	// Copiamos el grafo porque vamos a eliminar aristas
	graph := make(map[int][]int)
	for k, v := range adj {
		temp := make([]int, len(v))
		copy(temp, v)
		graph[k] = temp
	}

	stack := []int{startNode}
	path := []int{}

	for len(stack) > 0 {
		v := stack[len(stack)-1]
		if len(graph[v]) > 0 {

			// Tomar el primer vecino y eliminar la arista
			u := graph[v][0]
			stack = append(stack, u)

			// Eliminar arista v->u
			graph[v] = graph[v][1:]

			// Eliminar arista u->v (hay que buscarla)
			for i, val := range graph[u] {
				if val == v {
					// Eliminar elemento en índice i
					graph[u] = append(graph[u][:i], graph[u][i+1:]...)
					break
				}
			}
		} else {
			path = append(path, v)
			stack = stack[:len(stack)-1]
		}
	}
	return path
}

// --- Paso 7: Hamiltoniano  ---
func makeTSPtour(eulerianPath []int) []int {
	visited := make(map[int]bool)
	tsp := []int{}

	for i := len(eulerianPath) - 1; i >= 0; i-- {
		node := eulerianPath[i]
		if !visited[node] {
			visited[node] = true
			tsp = append(tsp, node)
		}
	}
	return tsp
}

// --- Paso 8: Split ---
func splitTourIntoRoutes(tspTour []int, locations []core.Location, capacity int) []*core.Route {
	routes := []*core.Route{}

	// Asegurarnos de que el tour empiece en el depósito (0)
	// Rotamos el slice hasta que el 0 esté al principio
	depotIndex := -1
	for i, node := range tspTour {
		if node == 0 { // Asumiendo ID 0 es depósito
			depotIndex = i
			break
		}
	}

	orderedTour := []int{}
	if depotIndex != -1 {
		orderedTour = append(orderedTour, tspTour[depotIndex:]...)
		orderedTour = append(orderedTour, tspTour[:depotIndex]...)
	} else {
		orderedTour = tspTour
	}

	// Crear rutas
	currentRoute := core.NewRoute()
	currentRoute.Append(locations[0]) // Iniciar en depósito
	currentLoad := 0

	// Iteramos desde 1 porque 0 es el depósito inicial
	for _, nodeID := range orderedTour {
		if nodeID == 0 {
			continue
		}

		demand := locations[nodeID].Demand

		if currentLoad+demand <= capacity {
			// Cabe en el camión
			currentRoute.Append(locations[nodeID])
			currentLoad += demand
		} else {
			// No cabe, cerrar ruta actual
			currentRoute.Append(locations[0]) // Volver a depósito
			routes = append(routes, currentRoute)

			// Nueva ruta
			currentRoute = core.NewRoute()
			currentRoute.Append(locations[0])
			currentRoute.Append(locations[nodeID])
			currentLoad = demand
		}
	}

	// Cerrar la última ruta si tiene clientes
	if currentRoute.Size > 1 {
		currentRoute.Append(locations[0])
		routes = append(routes, currentRoute)
	}

	return routes
}
