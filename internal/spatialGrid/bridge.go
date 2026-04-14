package spatialGrid

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/Migueldsc12/Tesis/internal/core"
)

// projectRoot retorna la raíz del proyecto basándose en la ubicación de este
func projectRoot() string {
	_, thisFile, _, _ := runtime.Caller(0)
	// thisFile = .../internal/spatialGrid/bridge.go
	return filepath.Dir(filepath.Dir(filepath.Dir(thisFile)))
}

// PrologDataDir retorna la ruta absoluta al directorio de datos de Prolog.
func PrologDataDir() string {
	return filepath.Join(projectRoot(), "internal", "prolog", "data")
}

// PrologScriptPath retorna la ruta absoluta al script optimizer.pl.
func PrologScriptPath() string {
	return filepath.Join(projectRoot(), "internal", "prolog", "optimizer.pl")
}

// ExportToProlog exporta una zona de conflicto a un archivo .pl que el
// optimizador de Prolog puede cargar. Filtra el depósito (ID=0) ya que
// Prolog solo re-optimiza nodos clientes.
func distanceForProlog(a, b core.Location, distMatrix [][]float64) float64 {
	if distMatrix != nil &&
		a.ID >= 0 && a.ID < len(distMatrix) &&
		b.ID >= 0 && b.ID < len(distMatrix[a.ID]) {
		return distMatrix[a.ID][b.ID]
	}
	return a.Distance(b)
}

func ExportToProlog(zone ConflictZone, filename string, maxCap int, distMatrix [][]float64) error {
	dataDir := PrologDataDir()
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return fmt.Errorf("no se pudo crear directorio %s: %w", dataDir, err)
	}

	fullPath := filepath.Join(dataDir, filename)

	f, err := os.Create(fullPath)
	if err != nil {
		return fmt.Errorf("no se pudo crear archivo %s: %w", fullPath, err)
	}
	defer f.Close()

	// Filtrar el depósito: Prolog solo optimiza nodos-cliente
	clientNodes := make([]*core.Node, 0, len(zone.Nodes))
	for _, n := range zone.Nodes {
		if n.Location.ID != 0 {
			clientNodes = append(clientNodes, n)
		}
	}

	if len(clientNodes) < 2 {
		fmt.Printf("⚠️  Zona con menos de 2 clientes, omitiendo %s\n", filename)
		return fmt.Errorf("zona con menos de 2 clientes")
	}

	fmt.Fprintln(f, "% Data from the conflict zone")
	fmt.Fprintln(f, "% Auto-generated — do not edit manually")
	fmt.Fprintln(f)

	// Distancias entre nodos clientes de la zona.
	// Preferimos la matriz de la instancia (si fue precalculada o explícita),
	// y usamos distancia euclidiana solo como fallback seguro.
	for _, n1 := range clientNodes {
		for _, n2 := range clientNodes {
			if n1.Location.ID == n2.Location.ID {
				continue
			}
			dist := distanceForProlog(n1.Location, n2.Location, distMatrix)
			fmt.Fprintf(f, "dist(%d, %d, %.2f).\n", n1.Location.ID, n2.Location.ID, dist)
		}
	}

	// Demandas
	fmt.Fprintln(f, "\n%% Demand for each node")
	for _, n := range clientNodes {
		fmt.Fprintf(f, "demand(%d, %d).\n", n.Location.ID, n.Location.Demand)
	}

	// Configuración global
	fmt.Fprintf(f, "\nmax_capacity(%d).\n", maxCap)

	// Lista de IDs
	ids := make([]string, 0, len(clientNodes))
	for _, n := range clientNodes {
		ids = append(ids, fmt.Sprint(n.Location.ID))
	}
	fmt.Fprintf(f, "\nnode_list([%s]).\n", strings.Join(ids, ","))

	fmt.Printf("✅ Archivo %s generado (%d nodos clientes).\n", filename, len(clientNodes))
	return nil
}

// SolveWithProlog ejecuta el script optimizer.pl de SWI-Prolog sobre un
// archivo de datos y retorna la solución como string.
// Tiene un timeout de 10 segundos por zona.
func SolveWithProlog(prologScript string, dataFile string) (string, error) {
	absScript, err := filepath.Abs(prologScript)
	if err != nil {
		return "", fmt.Errorf("no se pudo resolver ruta del script: %w", err)
	}
	absData, err := filepath.Abs(dataFile)
	if err != nil {
		return "", fmt.Errorf("no se pudo resolver ruta de datos: %w", err)
	}

	query := fmt.Sprintf("solve('%s', Solution), write(Solution), halt.", absData)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "swipl", "-s", absScript, "-g", query)

	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = os.Stderr // Logs de Prolog visibles en tiempo real

	if err := cmd.Run(); err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return "", fmt.Errorf("timeout (10s) — zona demasiado compleja")
		}
		return "", fmt.Errorf("error de Prolog: %v", err)
	}

	result := strings.TrimSpace(out.String())
	if result == "" {
		return "", fmt.Errorf("Prolog no produjo salida")
	}
	return result, nil
}

// ApplyPrologSolution toma la salida de Prolog (una lista de IDs) y re-enlaza
// los nodos de la zona de conflicto en el orden sugerido.
//
// Retorna (rollbackFunc, error). El rollbackFunc permite deshacer los cambios
// si se determina que el costo total de la solución empeoró.
func ApplyPrologSolution(output string, zone ConflictZone, routes []*core.Route, capacity int) (func(), error) {
	clean := strings.Trim(output, "[] ")
	parts := strings.Split(clean, ",")

	if len(parts) < 2 {
		return func() {}, fmt.Errorf("solución de Prolog no válida: %s", output)
	}

	nodeMap := make(map[int]*core.Node)
	for _, n := range zone.Nodes {
		if n.Location.ID != 0 {
			nodeMap[n.Location.ID] = n
		}
	}

	orderedNodes := make([]*core.Node, 0, len(parts))
	for _, p := range parts {
		id, err := strconv.Atoi(strings.TrimSpace(p))
		if err == nil {
			if n, ok := nodeMap[id]; ok {
				orderedNodes = append(orderedNodes, n)
			}
		}
	}

	if len(orderedNodes) < 2 {
		return func() {}, fmt.Errorf("muy pocos nodos parseados")
	}

	// 3. Obtener boundaries únicos
	var prevBoundaries []*core.Node
	var nextBoundaries []*core.Node
	vp := make(map[int]bool)
	vn := make(map[int]bool)

	for _, n := range orderedNodes {
		if n.Prev != nil && nodeMap[n.Prev.Location.ID] == nil {
			if !vp[n.Prev.Location.ID] {
				prevBoundaries = append(prevBoundaries, n.Prev)
				vp[n.Prev.Location.ID] = true
			}
		}
		if n.Next != nil && nodeMap[n.Next.Location.ID] == nil {
			if !vn[n.Next.Location.ID] {
				nextBoundaries = append(nextBoundaries, n.Next)
				vn[n.Next.Location.ID] = true
			}
		}
	}

	// === BACKUP DE PUNTEROS ===
	type ptrBackup struct {
		prev *core.Node
		next *core.Node
	}
	backup := make(map[*core.Node]ptrBackup)
	saveBackup := func(n *core.Node) {
		if n != nil {
			if _, exists := backup[n]; !exists {
				backup[n] = ptrBackup{n.Prev, n.Next}
			}
		}
	}

	for _, n := range orderedNodes {
		saveBackup(n)
	}
	for _, b := range prevBoundaries {
		saveBackup(b)
	}
	for _, b := range nextBoundaries {
		saveBackup(b)
	}

	// Función para restaurar los punteros (rollback)
	rollback := func() {
		for n, b := range backup {
			n.Prev = b.prev
			n.Next = b.next
		}
		// Rerecalcular métricas de las rutas afectadas para volver al estado original
		affected := findAffectedRoutes(orderedNodes, routes)
		for _, r := range affected {
			if r.Head != nil {
				// Re-centrar el Head en el depósito
				currHead := r.Head
				for currHead.Prev != nil && currHead.Location.ID != 0 {
					currHead = currHead.Prev
				}
				r.Head = currHead
				
				curr := r.Head
				s := 0
				d := 0
				for curr != nil {
					s++
					d += curr.Location.Demand
					if curr.Next == nil || (curr.Next.Location.ID == 0 && curr != r.Head) {
						r.Tail = curr
						if curr.Next != nil {
							r.Tail = curr.Next
						}
						break
					}
					curr = curr.Next
				}
				r.Size = s
				r.TotalDemand = d
			}
		}
	}

	restoreAndFail := func(msg string) (func(), error) {
		rollback()
		return func() {}, fmt.Errorf("%s", msg)
	}

	// 4. Re-enlazar internos
	for i := 0; i < len(orderedNodes)-1; i++ {
		orderedNodes[i].Next = orderedNodes[i+1]
		orderedNodes[i+1].Prev = orderedNodes[i]
	}

	first := orderedNodes[0]
	last := orderedNodes[len(orderedNodes)-1]
	first.Prev = nil
	last.Next = nil

	for _, b := range prevBoundaries {
		b.Next = nil
	}
	for _, b := range nextBoundaries {
		b.Prev = nil
	}

	if len(prevBoundaries) > 0 {
		prevBoundaries[0].Next = first
		first.Prev = prevBoundaries[0]
	}
	if len(nextBoundaries) > 0 {
		last.Next = nextBoundaries[0]
		nextBoundaries[0].Prev = last
	}

	// Conectar el resto para no romper el grafo (bypassear la zona)
	minB := len(prevBoundaries)
	if len(nextBoundaries) < minB {
		minB = len(nextBoundaries)
	}
	for i := 1; i < minB; i++ {
		p := prevBoundaries[i]
		n := nextBoundaries[i]
		p.Next = n
		n.Prev = p
	}

	// 6. Validación de ciclos y recalculo de rutas
	affectedRoutes := findAffectedRoutes(orderedNodes, routes)

	for _, r := range affectedRoutes {
		if r.Head == nil {
			continue
		}

		// Encontrar el inicio real de la ruta yendo hacia atrás, con límite para evitar ciclos
		currHead := r.Head
		steps := 0
		for currHead.Prev != nil && currHead.Location.ID != 0 {
			currHead = currHead.Prev
			steps++
			if steps > 1000 {
				return restoreAndFail("ciclo detectado buscando el Head")
			}
		}
		r.Head = currHead

		if r.Head.Location.ID != 0 {
			continue
		}

		curr := r.Head
		visited := make(map[int]bool)
		size := 0
		demand := 0

		for curr != nil {
			if visited[curr.Location.ID] {
				return restoreAndFail("ciclo detectado en la topología tras Prolog")
			}
			visited[curr.Location.ID] = true
			size++
			demand += curr.Location.Demand

			if curr.Next == nil {
				r.Tail = curr
				if r.Tail.Location.ID != 0 {
					return restoreAndFail("ruta no termina en el depósito")
				}
				break
			}
			// Si el siguiente nodo es el depósito y no somos el head (ruta vacía)
			if curr.Next.Location.ID == 0 && curr != r.Head {
				r.Tail = curr.Next
				r.Tail.Next = nil // Forzar corte para limpiar
				break
			}
			curr = curr.Next
		}

		r.Size = size
		r.TotalDemand = demand
		if r.TotalDemand > capacity {
			return restoreAndFail(fmt.Sprintf("ruta excede capacidad (%d > %d)", demand, capacity))
		}
	}

	return rollback, nil
}

// findAffectedRoutes retorna las rutas que contienen al menos un nodo de la zona.
func findAffectedRoutes(zoneNodes []*core.Node, routes []*core.Route) []*core.Route {
	zoneIDs := make(map[int]bool)
	for _, n := range zoneNodes {
		zoneIDs[n.Location.ID] = true
	}

	var affected []*core.Route
	for _, r := range routes {
		curr := r.Head
		// Solo chequear los primeros 1000 nodos del Head para evitar ciclos
		// en caso de que la ruta *ya contenga* un ciclo (aunque recién lo validamos)
		steps := 0
		for curr != nil && steps < 1000 {
			if zoneIDs[curr.Location.ID] {
				affected = append(affected, r)
				break
			}
			curr = curr.Next
			steps++
		}
	}
	return affected
}