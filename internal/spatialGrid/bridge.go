package spatialGrid

import (
	"bytes"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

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
func ExportToProlog(zone ConflictZone, filename string, maxCap int) error {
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

	// Matriz de distancias entre todos los nodos clientes de la zona
	for _, n1 := range clientNodes {
		for _, n2 := range clientNodes {
			if n1.Location.ID == n2.Location.ID {
				continue
			}
			dist := math.Sqrt(
				math.Pow(n1.Location.X-n2.Location.X, 2) +
					math.Pow(n1.Location.Y-n2.Location.Y, 2),
			)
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
	cmd := exec.Command("swipl", "-s", absScript, "-g", query)

	var out bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("error de Prolog: %v — %s", err, stderr.String())
	}

	result := strings.TrimSpace(out.String())
	if result == "" {
		return "", fmt.Errorf("Prolog no produjo salida")
	}
	return result, nil
}

// ApplyPrologSolution toma la salida de Prolog (una lista de IDs) y re-enlaza
// los nodos de la zona de conflicto en el orden sugerido.
func ApplyPrologSolution(output string, zone ConflictZone, routes []*core.Route, capacity int) error {
	clean := strings.Trim(output, "[] ")
	parts := strings.Split(clean, ",")

	if len(parts) < 2 {
		return fmt.Errorf("solución de Prolog no válida: %s", output)
	}

	// 1. Mapa de nodos de la zona (solo clientes, sin depósito)
	nodeMap := make(map[int]*core.Node)
	for _, n := range zone.Nodes {
		if n.Location.ID != 0 {
			nodeMap[n.Location.ID] = n
		}
	}

	// 2. Parsear la secuencia propuesta por Prolog
	orderedNodes := make([]*core.Node, 0, len(parts))
	for _, p := range parts {
		id, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil {
			continue
		}
		if n, ok := nodeMap[id]; ok {
			orderedNodes = append(orderedNodes, n)
		}
	}

	if len(orderedNodes) < 2 {
		return fmt.Errorf("muy pocos nodos parseados de la solución Prolog")
	}

	// 3. Encontrar los puntos de conexión exterior
	type boundaryInfo struct {
		zoneNode *core.Node // nodo de la zona
		external *core.Node // nodo fuera de la zona
		isPrev   bool       // true si external == zoneNode.Prev
	}

	var boundaries []boundaryInfo
	for _, n := range orderedNodes {
		if n.Prev != nil {
			if _, inZone := nodeMap[n.Prev.Location.ID]; !inZone {
				boundaries = append(boundaries, boundaryInfo{
					zoneNode: n,
					external: n.Prev,
					isPrev:   true,
				})
			}
		}
		if n.Next != nil {
			if _, inZone := nodeMap[n.Next.Location.ID]; !inZone {
				boundaries = append(boundaries, boundaryInfo{
					zoneNode: n,
					external: n.Next,
					isPrev:   false,
				})
			}
		}
	}

	// 4. Re-enlazar los nodos internos en el nuevo orden
	for i := 0; i < len(orderedNodes)-1; i++ {
		orderedNodes[i].Next = orderedNodes[i+1]
		orderedNodes[i+1].Prev = orderedNodes[i]
	}

	// 5. Reconectar con los nodos exteriores
	first := orderedNodes[0]
	last := orderedNodes[len(orderedNodes)-1]

	// Limpiar enlaces exteriores temporalmente
	first.Prev = nil
	last.Next = nil

	for _, b := range boundaries {
		if b.isPrev {
			// b.external era el previo de b.zoneNode → conectar external.Next = first
			b.external.Next = first
			first.Prev = b.external
		} else {
			// b.external era el siguiente de b.zoneNode → conectar external.Prev = last
			b.external.Prev = last
			last.Next = b.external
		}
	}

	// 6. Recalcular las rutas afectadas
	affectedRoutes := findAffectedRoutes(orderedNodes, routes)
	for _, r := range affectedRoutes {
		// Reajustar Head: caminar hacia atrás hasta encontrar el inicio
		for r.Head.Prev != nil {
			r.Head = r.Head.Prev
		}
		// Reajustar Tail: caminar hacia adelante hasta encontrar el final
		for r.Tail.Next != nil {
			r.Tail = r.Tail.Next
		}
		r.RecalculateSizeAndDemand()
	}

	// 7. Validar que ninguna ruta exceda la capacidad
	for _, r := range affectedRoutes {
		if r.TotalDemand > capacity {
			return fmt.Errorf("ruta excede capacidad tras Prolog: demanda=%d, capacidad=%d",
				r.TotalDemand, capacity)
		}
	}

	return nil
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
		for curr != nil {
			if zoneIDs[curr.Location.ID] {
				affected = append(affected, r)
				break
			}
			curr = curr.Next
		}
	}
	return affected
}