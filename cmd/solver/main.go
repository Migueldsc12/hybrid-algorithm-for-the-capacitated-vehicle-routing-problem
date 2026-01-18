package main

import (
	"fmt"

	"github.com/Migueldsc12/Tesis/internal/algorithms/population"
	"github.com/Migueldsc12/Tesis/internal/core"
	"github.com/Migueldsc12/Tesis/internal/operators"
)

func main() {
	locations := []core.Location{
		{ID: 0, X: 0, Y: 0, Demand: 0},    
		{ID: 1, X: 10, Y: 10, Demand: 10}, 
		{ID: 2, X: -10, Y: -10, Demand: 10}, 
		{ID: 3, X: 10, Y: -10, Demand: 10}, 
		{ID: 4, X: -10, Y: 10, Demand: 10}, 
	}

	distMatrix := core.BuildDistanceMatrix(locations)
	
	capacity := 30 

	fmt.Println("Generando solución inicial con Greedy Probabilístico...")
	
	routes := population.GreedyProbabilistic(locations, capacity)

	fmt.Println("\n--- ESTADO INICIAL ---")
	printSolution(routes)
	initialCost := calculateTotalCost(routes)
	fmt.Printf("Costo Total Inicial: %.4f\n", initialCost)

	fmt.Println("\n... Aplicando Operador SWAP ...")
	
	improved := operators.SwapOperator(routes, distMatrix, capacity)
	fmt.Println("\n--- ESTADO FINAL ---")
	printSolution(routes)
	finalCost := calculateTotalCost(routes)
	fmt.Printf("Costo Total Final:   %.4f\n", finalCost)

	if improved {
		fmt.Printf("✅ ¡ÉXITO! Se redujo la distancia en %.4f unidades.\n", initialCost-finalCost)
	} else {
		fmt.Println("⏹ No se encontraron mejoras (la solución inicial quizás ya era un óptimo local).")
	}
}


func printSolution(routes []*core.Route) {
	for i, r := range routes {
		fmt.Printf("Ruta %d (Carga %d): [ ", i+1, r.TotalDemand)
		
		// Recorremos la lista enlazada
		current := r.Head
		for current != nil {
			fmt.Printf("%d", current.Location.ID)
			if current.Next != nil {
				fmt.Printf(" -> ")
			}
			current = current.Next
		}
		fmt.Println(" ]")
	}
}

func calculateTotalCost(routes []*core.Route) float64 {
	total := 0.0
	for _, r := range routes {
		total += r.TotalDistance() 
	}
	return total
}