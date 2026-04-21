package main

import (
	"flag"
	"fmt"
	"math/rand"
	"os"
	"time"

	"path/filepath"

	"github.com/Migueldsc12/Tesis/internal/algorithms/population"
	"github.com/Migueldsc12/Tesis/internal/algorithms/principal"
	"github.com/Migueldsc12/Tesis/internal/core"
	"github.com/Migueldsc12/Tesis/internal/io"
	"github.com/Migueldsc12/Tesis/internal/operators"
	"github.com/Migueldsc12/Tesis/internal/spatialGrid"
)

func main() {
	// ── Parámetros de línea de comandos ──
	numSolutions := flag.Int("n", 50, "Número de soluciones iniciales a generar")
	ssIterations := flag.Int("k", 50, "Número máximo de iteraciones del Scatter Search")
	gbSeasons := flag.Int("s", 50, "Número máximo de temporadas del Golden Ball")
	flag.Parse()

	// El archivo de instancia es el primer argumento posicional
	args := flag.Args()
	if len(args) < 1 {
		fmt.Println("Uso: go run main.go [opciones] <archivo.vrp>")
		fmt.Println("Ejemplo: go run main.go data/instances/AGS/Antwerp1.vrp")
		fmt.Println("Opciones:")
		flag.PrintDefaults()
		os.Exit(1)
	}
	instanceFile := args[0]

	rand.Seed(time.Now().UnixNano())
	startTotal := time.Now()

	// =====================================================================
	// PASO 1: CARGAR INSTANCIA CVRP
	// =====================================================================
	fmt.Println("══════════════════════════════════════════════════")
	fmt.Println("  PASO 1: CARGANDO INSTANCIA CVRP")
	fmt.Println("══════════════════════════════════════════════════")

	instance, err := io.LoadCVRPInstance(instanceFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error cargando instancia: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Instancia: %s\n", instance.Name)
	fmt.Printf("Dimensión: %d nodos | Capacidad: %d\n", instance.Dimension, instance.Capacity)
	fmt.Printf("Demanda Total: %d\n", instance.TotalDemand)

	// Pre-calcular matriz de distancias
	instance.PrecalculateDistanceMatrix()
	distMatrix := instance.GetDistanceMatrix()

	// =====================================================================
	// PASO 2: GENERAR SOLUCIONES INICIALES
	// =====================================================================
	fmt.Println("\n══════════════════════════════════════════════════")
	fmt.Println("  PASO 2: GENERANDO SOLUCIONES INICIALES")
	fmt.Println("══════════════════════════════════════════════════")

	startGen := time.Now()
	initialSolutions := make([][]*core.Route, 0, *numSolutions)

	numChristofides := int(float64(*numSolutions) * 0.8)
	numGreedy := *numSolutions - numChristofides

	// A) Soluciones con Christofides (80% - Soluciones de alta calidad con aleatoriedad)
	fmt.Printf("[Christofides] Generando %d soluciones (80%%)...\n", numChristofides)
	var bestChristofidesCost float64 = -1
	var bestChristofidesRutas int = -1
	for i := 0; i < numChristofides; i++ {
		christofidesSol := population.Christofidescore(instance.Locations, instance.Capacity, distMatrix)
		initialSolutions = append(initialSolutions, christofidesSol)
		cost := calculateTotalCost(christofidesSol, distMatrix)
		if bestChristofidesCost == -1 || cost < bestChristofidesCost {
			bestChristofidesCost = cost
			bestChristofidesRutas = len(christofidesSol)
		}
	}
	fmt.Printf("[Christofides] Mejor Costo Generado: %.4f | Rutas: %d\n", bestChristofidesCost, bestChristofidesRutas)
	christofidessCost := bestChristofidesCost

	// B) Soluciones con Greedy Probabilístico (20% - Soluciones diversas)
	fmt.Printf("[Greedy Probabilístico] Generando %d soluciones diversas (20%%)...\n", numGreedy)
	for i := 0; i < numGreedy; i++ {
		greedySol := population.GreedyProbabilistic(instance.Locations, instance.Capacity, distMatrix)
		initialSolutions = append(initialSolutions, greedySol)
	}

	elapsedGen := time.Since(startGen)
	fmt.Printf("✅ %d soluciones iniciales generadas en %s\n", len(initialSolutions), elapsedGen)
	bestPopulationCost := minCostFromPool(initialSolutions, distMatrix)
	fmt.Printf("   Mejor costo de población inicial: %.4f\n", bestPopulationCost)

	// =====================================================================
	// PASO 3: SCATTER SEARCH (Refinamiento)
	// =====================================================================
	fmt.Println("\n══════════════════════════════════════════════════")
	fmt.Printf("  PASO 3: SCATTER SEARCH (%d iteraciones máx.)\n", *ssIterations)
	fmt.Println("══════════════════════════════════════════════════")

	startSS := time.Now()
	refinedSolutions := principal.ScatterSearchPool(
		initialSolutions,
		instance.Locations,
		distMatrix,
		instance.Capacity,
		*ssIterations,
	)
	elapsedSS := time.Since(startSS)

	// Mostrar resumen del Scatter Search
	bestSSCost := minCostFromPool(refinedSolutions, distMatrix)
	fmt.Printf("✅ Scatter Search completado en %s\n", elapsedSS)
	fmt.Printf("   Soluciones refinadas: %d | Mejor costo: %.4f\n", len(refinedSolutions), bestSSCost)

	// =====================================================================
	// PASO 4: GOLDEN BALL (Optimización Final)
	// =====================================================================
	fmt.Println("\n══════════════════════════════════════════════════")
	fmt.Printf("  PASO 4: GOLDEN BALL (%d temporadas máx.)\n", *gbSeasons)
	fmt.Println("══════════════════════════════════════════════════")

	startGB := time.Now()
	bestSolution := principal.GoldenBall(refinedSolutions, instance, *gbSeasons)
	elapsedGB := time.Since(startGB)
	postGoldenCost := calculateTotalCost(bestSolution, distMatrix)

	fmt.Printf("✅ Golden Ball completado en %s\n", elapsedGB)
	fmt.Printf("   Costo post-Golden: %.4f\n", postGoldenCost)

	// =====================================================================
	// PASO 4.5: REFINAMIENTO 3-OPT (Intra-ruta)
	// =====================================================================
	fmt.Println("\n══════════════════════════════════════════════════")
	fmt.Println("  PASO 4.5: REFINAMIENTO 3-OPT")
	fmt.Println("══════════════════════════════════════════════════")

	startThreeOpt := time.Now()
	preThreeOptCost := calculateTotalCost(bestSolution, distMatrix)

	for i, route := range bestSolution {
		costBefore := route.TotalDistanceWithMatrix(distMatrix)
		operators.ThreeOpt(route, distMatrix)
		costAfter := route.TotalDistanceWithMatrix(distMatrix)
		delta := costBefore - costAfter
		if delta > 0.01 {
			fmt.Printf("  ✅ Ruta %d: %.2f → %.2f (mejora: %.2f)\n", i+1, costBefore, costAfter, delta)
		}
	}

	elapsedThreeOpt := time.Since(startThreeOpt)
	postThreeOptCost := calculateTotalCost(bestSolution, distMatrix)
	threeOptImprovement := ((preThreeOptCost - postThreeOptCost) / preThreeOptCost) * 100

	fmt.Printf("✅ 3-opt completado en %s\n", elapsedThreeOpt)
	fmt.Printf("   Costo: %.4f → %.4f (%.2f%% mejora)\n", preThreeOptCost, postThreeOptCost, threeOptImprovement)

	// =====================================================================
	// PASO 5: OPTIMIZACIÓN FINAL CON PROLOG
	// =====================================================================
	fmt.Println("\n══════════════════════════════════════════════════")
	fmt.Println("  PASO 5: OPTIMIZACIÓN CON PROLOG")
	fmt.Println("══════════════════════════════════════════════════")

	startProlog := time.Now()
	prePrologCost := calculateTotalCost(bestSolution, distMatrix)

	spatial := spatialGrid.NewSpatialGrid(instance)
	spatial.IndexRoutes(bestSolution)
	zones := spatial.DetectConflictZones(10)
	fmt.Printf("Se detectaron %d zonas de conflicto\n", len(zones))

	prologScript := spatialGrid.PrologScriptPath()
	zonesApplied := 0

	for idx, zone := range zones {
		filename := fmt.Sprintf("zone_%d.pl", idx+1)
		if err := spatialGrid.ExportToProlog(zone, filename, instance.Capacity, distMatrix); err != nil {
			fmt.Fprintf(os.Stderr, "  ⚠️  Zona %d: error exportando — %v\n", idx+1, err)
			continue
		}

		prologData := filepath.Join(spatialGrid.PrologDataDir(), filename)
		costBefore := calculateTotalCost(bestSolution, distMatrix)

		output, err := spatialGrid.SolveWithProlog(prologScript, prologData)
		if err != nil {
			fmt.Fprintf(os.Stderr, "  ⚠️  Zona %d: error Prolog — %v\n", idx+1, err)
			continue
		}

		rollback, err := spatialGrid.ApplyPrologSolution(output, zone, bestSolution, instance.Capacity)
		if err != nil {
			fmt.Fprintf(os.Stderr, "  ⚠️  Zona %d: error aplicando — %v\n", idx+1, err)
			continue
		}

		costAfter := calculateTotalCost(bestSolution, distMatrix)
		delta := costBefore - costAfter

		if delta > 0.01 {
			fmt.Printf("  ✅ Zona %d: %.2f → %.2f (mejora: %.2f)\n", idx+1, costBefore, costAfter, delta)
			zonesApplied++
		} else {
			rollback() // Deshacer cambios si empeora el costo
			fmt.Printf("  ── Zona %d: revertido, delta: %.2f (solución de boundaries subóptima)\n", idx+1, delta)
		}
	}

	elapsedProlog := time.Since(startProlog)
	postPrologCost := calculateTotalCost(bestSolution, distMatrix)
	prologImprovement := prePrologCost - postPrologCost
	prologImprovementPct := 0.0
	if prePrologCost > 0 {
		prologImprovementPct = (prologImprovement / prePrologCost) * 100
	}

	fmt.Printf("✅ Prolog completado en %s\n", elapsedProlog)
	fmt.Printf("   Zonas aplicadas: %d/%d | Costo: %.4f → %.4f (%.2f%% mejora)\n",
		zonesApplied, len(zones), prePrologCost, postPrologCost, prologImprovementPct)

	// =====================================================================
	// RESULTADO FINAL
	// =====================================================================
	fmt.Println("\n══════════════════════════════════════════════════")
	fmt.Println("  🏆 RESULTADO FINAL")
	fmt.Println("══════════════════════════════════════════════════")

	finalCost := calculateTotalCost(bestSolution, distMatrix)
	printSolution("Mejor Solución Global", bestSolution, finalCost)

	// Resumen de tiempos
	totalElapsed := time.Since(startTotal)
	fmt.Println("\n── Resumen de Tiempos ──")
	fmt.Printf("  Generación inicial:  %s\n", elapsedGen)
	fmt.Printf("  Scatter Search:      %s\n", elapsedSS)
	fmt.Printf("  Golden Ball:         %s\n", elapsedGB)
	fmt.Printf("  3-opt:               %s\n", elapsedThreeOpt)
	fmt.Printf("  Prolog:              %s\n", elapsedProlog)
	fmt.Printf("  Total:               %s\n", totalElapsed)

	// Comparación con Christofides
	improvement := ((christofidessCost - finalCost) / christofidessCost) * 100
	fmt.Printf("\n── Comparación ──\n")
	fmt.Printf("  Christofides:        %.4f\n", christofidessCost)
	fmt.Printf("  Solución Final:      %.4f\n", finalCost)
	if improvement > 0 {
		fmt.Printf("  📈 Mejora: %.2f%%\n", improvement)
	} else if improvement < 0 {
		fmt.Printf("  ⚠️  Sin mejora respecto a Christofides (%.2f%%)\n", improvement)
	} else {
		fmt.Printf("  ═ Misma calidad que Christofides\n")
	}

	// Guardar la solución en un archivo .sol
	err = saveSolution(
		instance.Name,
		instance.Dimension,
		bestSolution,
		finalCost,
		elapsedGen,
		elapsedSS,
		elapsedGB,
		elapsedThreeOpt,
		elapsedProlog,
		bestPopulationCost,
		bestSSCost,
		postGoldenCost,
		postThreeOptCost,
		postPrologCost,
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error guardando solución: %v\n", err)
	} else {
		fmt.Printf("\n✅ Solución guardada en %s.sol\n", instance.Name)
	}
}

// ── Helpers de visualización ──

func printSolution(label string, routes []*core.Route, cost float64) {
	fmt.Printf(">>> %s (Costo: %.4f | Rutas: %d)\n", label, cost, len(routes))
	for i, r := range routes {
		fmt.Printf("    Ruta %d [Carga %2d]: ", i+1, r.TotalDemand)
		current := r.Head
		for current != nil {
			if current.Location.ID == 0 {
				fmt.Print("D")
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

func calculateTotalCost(routes []*core.Route, distMatrix [][]float64) float64 {
	return core.TotalCost(routes, distMatrix)
}

func minCostFromPool(pool [][]*core.Route, distMatrix [][]float64) float64 {
	best := -1.0
	for _, solution := range pool {
		cost := calculateTotalCost(solution, distMatrix)
		if best < 0 || cost < best {
			best = cost
		}
	}
	return best
}

func saveSolution(
	instanceName string,
	dimension int,
	routes []*core.Route,
	cost float64,
	elapsedGen time.Duration,
	elapsedSS time.Duration,
	elapsedGB time.Duration,
	elapsedThreeOpt time.Duration,
	elapsedProlog time.Duration,
	stagePopulationCost float64,
	stageScatterCost float64,
	stageGoldenCost float64,
	stageThreeOptCost float64,
	stagePrologCost float64,
) error {
	dir := filepath.Join("data", "our_solutions")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	filename := filepath.Join(dir, fmt.Sprintf("%s.sol", instanceName))
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	for i, r := range routes {
		fmt.Fprintf(file, "Route #%d: ", i+1)
		current := r.Head
		for current != nil {
			if current.Location.ID != 0 {
				fmt.Fprintf(file, "%d ", current.Location.ID+1)
			}
			current = current.Next
		}
		fmt.Fprintln(file)
	}
	fmt.Fprintf(file, "Cost %.0f\n", cost)
	fmt.Fprintf(file, "# Dimension: %d\n", dimension)
	fmt.Fprintf(file, "# Time Population Seconds: %.6f\n", elapsedGen.Seconds())
	fmt.Fprintf(file, "# Time Scatter Seconds: %.6f\n", elapsedSS.Seconds())
	fmt.Fprintf(file, "# Time Golden Seconds: %.6f\n", elapsedGB.Seconds())
	fmt.Fprintf(file, "# Time 3Opt Seconds: %.6f\n", elapsedThreeOpt.Seconds())
	fmt.Fprintf(file, "# Time Prolog Seconds: %.6f\n", elapsedProlog.Seconds())
	fmt.Fprintf(file, "# Stage Population Cost: %.6f\n", stagePopulationCost)
	fmt.Fprintf(file, "# Stage Scatter Cost: %.6f\n", stageScatterCost)
	fmt.Fprintf(file, "# Stage Golden Cost: %.6f\n", stageGoldenCost)
	fmt.Fprintf(file, "# Stage 3Opt Cost: %.6f\n", stageThreeOptCost)
	fmt.Fprintf(file, "# Stage Prolog Cost: %.6f\n", stagePrologCost)

	return nil
}
