package main

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/Migueldsc12/Tesis/internal/algorithms/population"
	"github.com/Migueldsc12/Tesis/internal/core"
	"github.com/Migueldsc12/Tesis/internal/operators"
)

func main() {
	rand.Seed(time.Now().UnixNano())

	locations := []core.Location{
		{ID: 0, X: 0, Y: 0, Demand: 0},
		{ID: 1, X: 10, Y: 10, Demand: 5},
		{ID: 2, X: 5, Y: 5, Demand: 5},
		{ID: 3, X: 10, Y: -10, Demand: 5},
		{ID: 4, X: 5, Y: -5, Demand: 5},
		{ID: 5, X: -10, Y: -10, Demand: 5},
		{ID: 6, X: -5, Y: -5, Demand: 5},
		{ID: 7, X: -10, Y: 10, Demand: 5},
	}

	distMatrix := core.BuildDistanceMatrix(locations)
	capacity := 15 // Capacidad ajustada para forzar varias rutas

	fmt.Println("==================================================")
	fmt.Println("       PRUEBA DE INTEGRACIÓN     ")
	fmt.Println("==================================================")

	// ---------------------------------------------------------
	// 2. GENERACIÓN DE PADRES (Player y Captain)
	// ---------------------------------------------------------

	// A) PLAYER
	fmt.Println("\n[1] Generando JUGADOR (Novato) con Greedy...")
	player := population.GreedyProbabilistic(locations, capacity)
	costPlayer := calculateTotalCost(player)
	printSolution("Jugador Inicial", player, costPlayer)

	// B) CAPTAIN
	fmt.Println("\n[2] Generando CAPITÁN (Experto) con Christofides...")
	captain := population.Christofidescore(locations, capacity)
	costCaptain := calculateTotalCost(captain)
	printSolution("Capitán (Mentor)", captain, costCaptain)

	// ---------------------------------------------------------
	// 3. ENTRENAMIENTO INDIVIDUAL (SWAP)
	// ---------------------------------------------------------
	fmt.Println("\n--------------------------------------------------")
	fmt.Println(" ENTRENO 1: TÉCNICA INDIVIDUAL (Operator: SWAP)")
	fmt.Println("--------------------------------------------------")

	// Aplicamos Swap al Jugador
	improved := operators.SwapOperator(player, distMatrix, capacity)

	costPlayerSwap := calculateTotalCost(player)
	if improved {
		printSolution("Jugador post-Swap", player, costPlayerSwap)
		fmt.Printf("✅ Mejora SWAP: %.4f\n", costPlayer-costPlayerSwap)
	} else {
		fmt.Println("⏹ El Swap no encontró mejoras locales.")
	}

	// ---------------------------------------------------------
	// 4. ENTRENAMIENTO SOCIAL (Order Crossover)
	// ---------------------------------------------------------
	fmt.Println("\n--------------------------------------------------")
	fmt.Println(" ENTRENO 2: TÁCTICA DE EQUIPO (Operator: OX + SPLIT)")
	fmt.Println("--------------------------------------------------")
	fmt.Println("El Jugador intenta aprender la secuencia del Capitán...")

	// Llamamos al OXTrainer
	newPlayer := operators.OXTrainer(player, captain, locations, capacity)

	costNewPlayer := calculateTotalCost(newPlayer)
	printSolution("Jugador post-OX/Split", newPlayer, costNewPlayer)

	// ---------------------------------------------------------
	// 5. ANÁLISIS DE RESULTADOS
	// ---------------------------------------------------------
	fmt.Println("\n==================================================")
	fmt.Println("               RESUMEN FINAL                      ")
	fmt.Println("==================================================")
	fmt.Printf("1. Inicio (Greedy):   %.4f\n", costPlayer)
	fmt.Printf("2. Tras Swap:         %.4f\n", costPlayerSwap)
	fmt.Printf("3. Tras OX+Split:     %.4f\n", costNewPlayer)

	diff := costPlayerSwap - costNewPlayer
	if diff > 0.0001 {
		fmt.Printf("\n¡ÉXITO! El OX mejoró en %.4f\n", diff)
	} else if diff < -0.0001 {
		fmt.Printf("\nEl cruce empeoró la solución.\n")
	} else {
		fmt.Printf("\nEl resultado es idéntico .\n")
	}
}

// --- Helpers de visualización ---

func printSolution(label string, routes []*core.Route, cost float64) {
	fmt.Printf(">>> %s (Costo: %.4f)\n", label, cost)
	for i, r := range routes {
		fmt.Printf("    Ruta %d [Carga %2d]: ", i+1, r.TotalDemand)
		current := r.Head
		for current != nil {
			if current.Location.ID == 0 {
				fmt.Print("D") // Depósito
			} else {
				fmt.Printf("%d", current.Location.ID)
			}
			if current.Next != nil {
				fmt.Print(" -> ")
			}
			current = current.Next
		}
		fmt.Println("")
	}
}

func calculateTotalCost(routes []*core.Route) float64 {
	total := 0.0
	for _, r := range routes {
		total += r.TotalDistance()
	}
	return total
}
