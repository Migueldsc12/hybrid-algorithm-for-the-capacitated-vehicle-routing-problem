package main

import (
	"bufio"
	"flag"
	"fmt"
	"math/rand"
	"os"
	"regexp"
	"strconv"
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
	for i, sol := range initialSolutions {
		assertSolutionValid(fmt.Sprintf("población inicial solución %d", i+1), sol, instance.Dimension)
	}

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
	for i, sol := range refinedSolutions {
		assertSolutionValid(fmt.Sprintf("scatter search solución %d", i+1), sol, instance.Dimension)
	}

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
	assertSolutionValid("golden ball", bestSolution, instance.Dimension)

	// =====================================================================
	// PASO 4.5: OPTIMIZACIÓN CON PROLOG (B&B exacto inter-ruta + TSP intra)
	// Razonamiento: Prolog hace movimientos estructurales que 3-opt no puede
	// (reasignaciones inter-ruta con capacidad). Lo ejecutamos antes de 3-opt
	// para que después 3-opt pueda pulir cualquier sub-óptimo intra-ruta que
	// haya quedado tras los cambios estructurales de Prolog.
	// =====================================================================
	fmt.Println("\n══════════════════════════════════════════════════")
	fmt.Println("  PASO 4.5: OPTIMIZACIÓN CON PROLOG")
	fmt.Println("══════════════════════════════════════════════════")

	startProlog := time.Now()
	prePrologCost := calculateTotalCost(bestSolution, distMatrix)

	prologScript := spatialGrid.PrologScriptPath()
	// Timeout duro por zona (Go side). Debe ser ≥ Limit interno de Prolog (1.5s).
	prologTimeout := 3 * time.Second
	maxOuterIters := 5
	totalZonesTried := 0
	totalZonesApplied := 0

	// Umbral de promesa: solo mandamos a Prolog zonas con score ≥ minPromise.
	//   - Inter-ruta (2+ slots): score = #cruces + ratio max/avg edge.
	//   - Intra-ruta (1 slot):    score = ratio max/avg edge + nodeBoost.
	// Con 1.5 exigimos zonas con cruces reales o aristas claramente anómalas,
	// evitando inundar Prolog con zonas localmente óptimas.
	const minPromise = 1.5

	for outerIter := 1; outerIter <= maxOuterIters; outerIter++ {
		spatial := spatialGrid.NewSpatialGrid(instance)
		spatial.IndexRoutes(bestSolution)
		allZones := spatial.DetectInterRouteZones(bestSolution, distMatrix, spatialGrid.DefaultZoneParams())
		if len(allZones) == 0 {
			fmt.Printf("  Iter %d: no se detectaron zonas — terminando.\n", outerIter)
			break
		}

		// Filtrar zonas con baja promesa y separar por tipo para logging.
		zones := make([]spatialGrid.Zone, 0, len(allZones))
		discarded := 0
		intraCount, interCount := 0, 0
		for _, z := range allZones {
			if z.PromiseScore(distMatrix) >= minPromise {
				zones = append(zones, z)
				if len(z.Slots) == 1 {
					intraCount++
				} else {
					interCount++
				}
			} else {
				discarded++
			}
		}
		fmt.Printf("\n  Iter %d: %d zonas (%d inter-ruta + %d intra-ruta, %d descartadas)\n",
			outerIter, len(allZones), interCount, intraCount, discarded)
		if len(zones) == 0 {
			fmt.Printf("  Iter %d: ninguna zona prometedora — terminando.\n", outerIter)
			break
		}

		iterApplied := 0
		for idx, zone := range zones {
			totalZonesTried++
			zoneLabel := fmt.Sprintf("iter%d_zone%d", outerIter, idx+1)
			filename := fmt.Sprintf("zone_%s.pl", zoneLabel)

			if err := spatialGrid.ExportZoneToProlog(zone, filename, instance.Capacity, distMatrix); err != nil {
				fmt.Fprintf(os.Stderr, "    ⚠️  %s: error exportando — %v\n", zoneLabel, err)
				continue
			}

			prologData := filepath.Join(spatialGrid.PrologDataDir(), filename)
			costBefore := calculateTotalCost(bestSolution, distMatrix)

			startZone := time.Now()
			output, err := spatialGrid.SolveZoneWithProlog(prologScript, prologData, prologTimeout)
			zoneElapsed := time.Since(startZone)
			if err != nil {
				fmt.Fprintf(os.Stderr, "    ⚠️  %s [%s]: error Prolog — %v\n", zoneLabel, zoneElapsed, err)
				continue
			}

			rollback, err := spatialGrid.ApplyZoneSolution(output, zone, bestSolution, instance.Dimension, instance.Capacity, distMatrix)
			if err != nil {
				fmt.Fprintf(os.Stderr, "    ⚠️  %s: error aplicando — %v\n", zoneLabel, err)
				continue
			}

			costAfter := calculateTotalCost(bestSolution, distMatrix)
			delta := costBefore - costAfter

			if delta > 0.01 {
				fmt.Printf("    ✅ %s (%d slots, %s): %.2f → %.2f (mejora: %.2f)\n",
					zoneLabel, len(zone.Slots), zoneElapsed, costBefore, costAfter, delta)
				iterApplied++
				totalZonesApplied++
			} else {
				rollback()
				if delta < -0.01 {
					fmt.Printf("    ↺ %s revertido (empeoraba %.2f) [%s]\n", zoneLabel, -delta, zoneElapsed)
				}
			}
		}

		if iterApplied == 0 {
			fmt.Printf("  Iter %d: 0 zonas aplicadas — convergencia.\n", outerIter)
			break
		}
	}

	elapsedProlog := time.Since(startProlog)
	postPrologCost := calculateTotalCost(bestSolution, distMatrix)
	prologImprovement := prePrologCost - postPrologCost
	prologImprovementPct := 0.0
	if prePrologCost > 0 {
		prologImprovementPct = (prologImprovement / prePrologCost) * 100
	}

	fmt.Printf("\n✅ Prolog completado en %s\n", elapsedProlog)
	fmt.Printf("   Zonas aplicadas: %d/%d | Costo: %.4f → %.4f (%.4f%% mejora)\n",
		totalZonesApplied, totalZonesTried, prePrologCost, postPrologCost, prologImprovementPct)
	assertSolutionValid("prolog", bestSolution, instance.Dimension)

	// =====================================================================
	// PASO 5: REFINAMIENTO 3-OPT (Intra-ruta)
	// Pule cualquier sub-óptimo local intra-ruta tras los movimientos
	// estructurales de Prolog.
	// =====================================================================
	fmt.Println("\n══════════════════════════════════════════════════")
	fmt.Println("  PASO 5: REFINAMIENTO 3-OPT")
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
	assertSolutionValid("3-opt", bestSolution, instance.Dimension)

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
	fmt.Printf("  Prolog:              %s\n", elapsedProlog)
	fmt.Printf("  3-opt:               %s\n", elapsedThreeOpt)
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

	// ── Persistencia: solo guardar si mejora la solución previa ──
	// Esto protege contra la variabilidad estocástica: una corrida con mala
	// suerte no debe sobrescribir un mejor resultado ya guardado.
	solDir := filepath.Join("data", "our_solutions")
	solPath := filepath.Join(solDir, fmt.Sprintf("%s.sol", instance.Name))
	prevCost, hasPrev := readExistingSolutionCost(solPath)

	shouldSave := !hasPrev || finalCost < prevCost
	switch {
	case !hasPrev:
		fmt.Printf("\n📝 Sin solución previa para %s — guardando nueva.\n", instance.Name)
	case shouldSave:
		delta := prevCost - finalCost
		pct := 0.0
		if prevCost > 0 {
			pct = (delta / prevCost) * 100
		}
		fmt.Printf("\n📈 Mejora aceptada: %.4f → %.4f (Δ=%.4f, %.4f%%) — sobrescribiendo %s.sol\n",
			prevCost, finalCost, delta, pct, instance.Name)
	default:
		delta := finalCost - prevCost
		pct := 0.0
		if prevCost > 0 {
			pct = (delta / prevCost) * 100
		}
		fmt.Printf("\n🛡️  Solución descartada: %.4f no mejora a %.4f (Δ=+%.4f, +%.4f%%) — %s.sol intacto\n",
			finalCost, prevCost, delta, pct, instance.Name)
	}

	if shouldSave {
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
			fmt.Printf("✅ Solución guardada en %s.sol\n", instance.Name)
		}
	}
}

// readExistingSolutionCost lee un archivo .sol y extrae el campo `Cost X`.
// Retorna (cost, true) si lo encontró, (0, false) si el archivo no existe
// o no se pudo parsear. Usa regex tolerante: acepta enteros y decimales.
func assertSolutionValid(stage string, routes []*core.Route, dimension int) {
	if err := core.ValidateSolution(routes, dimension); err != nil {
		fmt.Fprintf(os.Stderr, "❌ Corrupción detectada tras %s: %v\n", stage, err)
		os.Exit(1)
	}
}

func readExistingSolutionCost(path string) (float64, bool) {
	f, err := os.Open(path)
	if err != nil {
		return 0, false
	}
	defer f.Close()

	costRe := regexp.MustCompile(`^\s*Cost\s+([0-9]+(?:\.[0-9]+)?)\s*$`)
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		m := costRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		v, perr := strconv.ParseFloat(m[1], 64)
		if perr != nil {
			return 0, false
		}
		return v, true
	}
	return 0, false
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
	fmt.Fprintf(file, "# Time Prolog Seconds: %.6f\n", elapsedProlog.Seconds())
	fmt.Fprintf(file, "# Time 3Opt Seconds: %.6f\n", elapsedThreeOpt.Seconds())
	fmt.Fprintf(file, "# Stage Population Cost: %.6f\n", stagePopulationCost)
	fmt.Fprintf(file, "# Stage Scatter Cost: %.6f\n", stageScatterCost)
	fmt.Fprintf(file, "# Stage Golden Cost: %.6f\n", stageGoldenCost)
	fmt.Fprintf(file, "# Stage Prolog Cost: %.6f\n", stagePrologCost)
	fmt.Fprintf(file, "# Stage 3Opt Cost: %.6f\n", stageThreeOptCost)

	return nil
}
