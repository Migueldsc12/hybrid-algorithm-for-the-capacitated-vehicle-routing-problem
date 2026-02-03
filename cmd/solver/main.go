package main

import (
	"fmt"
	"math/rand"
	"time"

	// Asegúrate de que estas rutas coincidan con tu estructura de carpetas real
	"github.com/Migueldsc12/Tesis/internal/algorithms/population"
	"github.com/Migueldsc12/Tesis/internal/algorithms/principal" // Aquí debe estar ScatterSearch
	"github.com/Migueldsc12/Tesis/internal/core"
	"github.com/Migueldsc12/Tesis/internal/operators"
)

func main() {
	// Semilla aleatoria
	rand.Seed(time.Now().UnixNano())

	// 1. DEFINICIÓN DEL ESCENARIO
	// 7 Clientes + Depósito (Suficiente para ver cruces y gestión de capacidad)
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
	capacity := 15 // Forzamos a tener al menos 3 rutas (Total demanda = 35)

	fmt.Println("==================================================")
	fmt.Println("       PRUEBA DE COMPONENTES (UNITARIA)           ")
	fmt.Println("==================================================")

	// ---------------------------------------------------------
	// 2. GENERACIÓN DE PADRES
	// ---------------------------------------------------------

	// A) PLAYER (Greedy)
	fmt.Println("\n[1] Generando JUGADOR (Novato) con Greedy...")
	player := population.GreedyProbabilistic(locations, capacity)
	costPlayer := calculateTotalCost(player)
	printSolution("Jugador Inicial", player, costPlayer)

	// B) CAPTAIN (Christofides)
	fmt.Println("\n[2] Generando CAPITÁN (Experto) con Christofides...")
	captain := population.Christofidescore(locations, capacity)
	costCaptain := calculateTotalCost(captain)
	printSolution("Capitán (Mentor)", captain, costCaptain)

	// ---------------------------------------------------------
	// 3. PRUEBA DE SWAP (Mejora Local)
	// ---------------------------------------------------------
	fmt.Println("\n--------------------------------------------------")
	fmt.Println(" TEST 1: SWAP (Refinamiento)")
	fmt.Println("--------------------------------------------------")

	improved := operators.SwapOperator(player, distMatrix, capacity)

	costPlayerSwap := calculateTotalCost(player)
	if improved {
		printSolution("Jugador post-Swap", player, costPlayerSwap)
		fmt.Printf("✅ Mejora SWAP: %.4f\n", costPlayer-costPlayerSwap)
	} else {
		fmt.Println("⏹ El Swap no encontró mejoras (ya era óptimo localmente).")
	}

	// ---------------------------------------------------------
	// 4. PRUEBA DE OX + SPLIT (Mejora Estructural)
	// ---------------------------------------------------------
	fmt.Println("\n--------------------------------------------------")
	fmt.Println(" TEST 2: OX + SPLIT (Aprendizaje)")
	fmt.Println("--------------------------------------------------")
	fmt.Println("El Jugador intenta aprender la estructura del Capitán...")

	// Nota: Asegúrate que OXTrainer esté en el paquete 'operators' como lo importaste
	newPlayer := operators.OXTrainer(player, captain, locations, capacity)

	costNewPlayer := calculateTotalCost(newPlayer)
	printSolution("Jugador post-OX/Split", newPlayer, costNewPlayer)

	// Resumen Componentes
	fmt.Println("\n--- RESUMEN COMPONENTES ---")
	fmt.Printf("1. Greedy:   %.4f\n", costPlayer)
	fmt.Printf("2. Swap:     %.4f\n", costPlayerSwap)
	fmt.Printf("3. OX+Split: %.4f\n", costNewPlayer)

	// ---------------------------------------------------------
	// 5. PRUEBA DEL SCATTER SEARCH COMPLETO
	// ---------------------------------------------------------
	fmt.Println("\n==================================================")
	fmt.Println("       PRUEBA FINAL: SCATTER SEARCH STANDARD      ")
	fmt.Println("==================================================")
	fmt.Println("Ejecutando algoritmo completo (Población, RefSet, Combinación, Mejora)...")

	start := time.Now()

	// Llamada al algoritmo principal
	bestRoute := principal.ScatterSearch(locations, capacity)

	elapsed := time.Since(start)

	fmt.Println("\n--- 🏆 MEJOR SOLUCIÓN GLOBAL ENCONTRADA ---")
	finalCost := calculateTotalCost(bestRoute)
	printSolution("Scatter Search Optimum", bestRoute, finalCost)
	fmt.Printf("⏱️ Tiempo de ejecución: %s\n", elapsed)

	// Validación final
	if finalCost < costCaptain {
		fmt.Println("\n🚀 CONCLUSIÓN: El Scatter Search superó a la heurística constructiva (Christofides).")
	} else {
		fmt.Println("\n🤔 CONCLUSIÓN: El Scatter Search igualó a Christofides (Probablemente el óptimo global ya fue alcanzado).")
	}
}

// --- Helpers de visualización ---

func printSolution(label string, routes []*core.Route, cost float64) {
	fmt.Printf(">>> %s (Costo: %.4f)\n", label, cost)
	for i, r := range routes {
		fmt.Printf("    Ruta %d [Carga %2d]: ", i+1, r.TotalDemand)
		current := r.Head
		for current != nil {
			// Manejo seguro por si Head es nil (aunque no debería)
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