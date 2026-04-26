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

// projectRoot retorna la raíz del proyecto basándose en la ubicación de este archivo.
func projectRoot() string {
	_, thisFile, _, _ := runtime.Caller(0)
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

func distanceForProlog(a, b core.Location, distMatrix [][]float64) float64 {
	if distMatrix != nil &&
		a.ID >= 0 && a.ID < len(distMatrix) &&
		b.ID >= 0 && b.ID < len(distMatrix[a.ID]) {
		return distMatrix[a.ID][b.ID]
	}
	return a.Distance(b)
}

// ExportZoneToProlog escribe la zona como archivo Prolog consultable. Incluye:
//   - slot(SlotIdx, RouteID, PrevID, NextID, Capacity, LoadOutside).
//   - zone_node(NodeID, OrigSlotIdx, Demand).
//   - dist(A, B, Distance) para todos los pares relevantes (nodos zona + boundaries).
//   - all_nodes([...]) y all_slots([...]) como índices auxiliares.
func ExportZoneToProlog(zone Zone, filename string, capacity int, distMatrix [][]float64) error {
	if len(zone.Slots) == 0 {
		return fmt.Errorf("zona vacía, no hay slots para exportar")
	}
	if len(zone.AllNodes) == 0 {
		return fmt.Errorf("zona sin nodos")
	}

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

	fmt.Fprintln(f, "% Auto-generated multi-route conflict zone — do not edit")
	fmt.Fprintf(f, "%% Slots: %d, Total nodes: %d, Capacity: %d\n\n", len(zone.Slots), len(zone.AllNodes), capacity)

	// Conjunto de IDs (nodos + boundaries) para emitir distancias completas.
	idSet := make(map[int]bool)
	for _, n := range zone.AllNodes {
		idSet[n.Location.ID] = true
	}
	for _, s := range zone.Slots {
		idSet[s.PrevBoundary.Location.ID] = true
		idSet[s.NextBoundary.Location.ID] = true
	}

	// IDs ordenados para reproducibilidad
	allIDs := make([]int, 0, len(idSet))
	for id := range idSet {
		allIDs = append(allIDs, id)
	}
	sortInts(allIDs)

	// Slots: slot(SlotIdx, RouteIdx, PrevID, NextID, Capacity, LoadOutside)
	// Usamos SlotIdx 1-based como en el Go.
	fmt.Fprintln(f, "% slot(SlotIdx, RouteIdx, PrevID, NextID, Capacity, LoadOutside)")
	for _, s := range zone.Slots {
		fmt.Fprintf(f, "slot(%d, %d, %d, %d, %d, %d).\n",
			s.SlotIdx, s.SlotIdx, s.PrevBoundary.Location.ID, s.NextBoundary.Location.ID, capacity, s.LoadOutside)
	}
	fmt.Fprintln(f)

	// Zone nodes
	fmt.Fprintln(f, "% zone_node(NodeID, OrigSlotIdx, Demand)")
	for _, s := range zone.Slots {
		for _, n := range s.Nodes {
			fmt.Fprintf(f, "zone_node(%d, %d, %d).\n", n.Location.ID, s.SlotIdx, n.Location.Demand)
		}
	}
	fmt.Fprintln(f)

	// Distancias entre todos los IDs relevantes.
	fmt.Fprintln(f, "% dist(From, To, Distance)")
	idsByLocation := make(map[int]core.Location, len(allIDs))
	collectLocation := func(n *core.Node) {
		if n != nil {
			idsByLocation[n.Location.ID] = n.Location
		}
	}
	for _, n := range zone.AllNodes {
		collectLocation(n)
	}
	for _, s := range zone.Slots {
		collectLocation(s.PrevBoundary)
		collectLocation(s.NextBoundary)
	}
	for _, a := range allIDs {
		for _, b := range allIDs {
			if a == b {
				continue
			}
			la, okA := idsByLocation[a]
			lb, okB := idsByLocation[b]
			if !okA || !okB {
				continue
			}
			d := distanceForProlog(la, lb, distMatrix)
			fmt.Fprintf(f, "dist(%d, %d, %.4f).\n", a, b, d)
		}
	}
	fmt.Fprintln(f)

	// Listas auxiliares
	idStrs := make([]string, 0, len(zone.AllNodes))
	for _, n := range zone.AllNodes {
		idStrs = append(idStrs, strconv.Itoa(n.Location.ID))
	}
	fmt.Fprintf(f, "all_nodes([%s]).\n", strings.Join(idStrs, ","))

	slotStrs := make([]string, 0, len(zone.Slots))
	for _, s := range zone.Slots {
		slotStrs = append(slotStrs, strconv.Itoa(s.SlotIdx))
	}
	fmt.Fprintf(f, "all_slots([%s]).\n", strings.Join(slotStrs, ","))

	return nil
}

func sortInts(xs []int) {
	for i := 1; i < len(xs); i++ {
		for j := i; j > 0 && xs[j-1] > xs[j]; j-- {
			xs[j-1], xs[j] = xs[j], xs[j-1]
		}
	}
}

// SolveZoneWithProlog ejecuta el optimizador SWI-Prolog sobre el archivo de
// datos exportado y devuelve la salida cruda (string). Hace timeout duro
// configurable; si Prolog se cuelga lo mata.
func SolveZoneWithProlog(prologScript string, dataFile string, timeout time.Duration) (string, error) {
	absScript, err := filepath.Abs(prologScript)
	if err != nil {
		return "", fmt.Errorf("no se pudo resolver ruta del script: %w", err)
	}
	absData, err := filepath.Abs(dataFile)
	if err != nil {
		return "", fmt.Errorf("no se pudo resolver ruta de datos: %w", err)
	}

	query := fmt.Sprintf("solve('%s', Solution), write(Solution), halt.", absData)

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "swipl", "-q", "-s", absScript, "-g", query)

	var out bytes.Buffer
	var errBuf bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errBuf

	if err := cmd.Run(); err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return "", fmt.Errorf("timeout (%s) — zona demasiado compleja", timeout)
		}
		return "", fmt.Errorf("error de Prolog: %v — stderr:\n%s", err, errBuf.String())
	}

	result := strings.TrimSpace(out.String())
	if result == "" {
		return "", fmt.Errorf("Prolog no produjo salida — stderr:\n%s", errBuf.String())
	}
	return result, nil
}

// ApplyZoneSolution toma la salida multi-ruta de Prolog (formato `[[id,...],[id,...]]`)
// y empalma cada lista de IDs en su slot correspondiente, respetando las fronteras.
//
// Devuelve (rollback, error). El rollback restaura punteros y métricas.
func ApplyZoneSolution(output string, zone Zone, capacity int, distMatrix [][]float64) (func(), error) {
	if len(zone.Slots) == 0 {
		return func() {}, fmt.Errorf("zona sin slots")
	}

	perSlot, err := parseMultiRouteOutput(output, len(zone.Slots))
	if err != nil {
		return func() {}, err
	}

	// Validar que la unión exacta de IDs coincida con los nodos de la zona.
	expected := make(map[int]bool)
	for _, n := range zone.AllNodes {
		expected[n.Location.ID] = true
	}
	got := make(map[int]bool)
	for _, list := range perSlot {
		for _, id := range list {
			if got[id] {
				return func() {}, fmt.Errorf("ID %d duplicado en salida Prolog", id)
			}
			got[id] = true
		}
	}
	if len(got) != len(expected) {
		return func() {}, fmt.Errorf("Prolog devolvió %d nodos, esperados %d", len(got), len(expected))
	}
	for id := range expected {
		if !got[id] {
			return func() {}, fmt.Errorf("ID %d esperado pero no devuelto por Prolog", id)
		}
	}

	// Mapa NodeID -> *core.Node
	nodeByID := make(map[int]*core.Node, len(zone.AllNodes))
	for _, n := range zone.AllNodes {
		nodeByID[n.Location.ID] = n
	}

	// Backup de punteros y métricas para rollback.
	type ptrBackup struct {
		prev, next *core.Node
	}
	type routeBackup struct {
		head        *core.Node
		tail        *core.Node
		size        int
		totalDemand int
	}
	ptrBackups := make(map[*core.Node]ptrBackup)
	routeBackups := make(map[*core.Route]routeBackup)

	saveNode := func(n *core.Node) {
		if n == nil {
			return
		}
		if _, ok := ptrBackups[n]; !ok {
			ptrBackups[n] = ptrBackup{n.Prev, n.Next}
		}
	}
	saveRoute := func(r *core.Route) {
		if r == nil {
			return
		}
		if _, ok := routeBackups[r]; !ok {
			routeBackups[r] = routeBackup{r.Head, r.Tail, r.Size, r.TotalDemand}
		}
	}

	for _, s := range zone.Slots {
		saveRoute(s.Route)
		saveNode(s.PrevBoundary)
		saveNode(s.NextBoundary)
		for _, n := range s.Nodes {
			saveNode(n)
		}
	}
	// Backup adicional: para cualquier nodo que pueda terminar movido, salvar
	// preventivamente sus vecinos (cobertura adicional).
	for _, n := range zone.AllNodes {
		if n.Prev != nil {
			saveNode(n.Prev)
		}
		if n.Next != nil {
			saveNode(n.Next)
		}
	}

	rollback := func() {
		for n, b := range ptrBackups {
			n.Prev = b.prev
			n.Next = b.next
		}
		for r, rb := range routeBackups {
			r.Head = rb.head
			r.Tail = rb.tail
			r.Size = rb.size
			r.TotalDemand = rb.totalDemand
		}
	}

	// Paso 1: desconectar todos los nodos de la zona de sus posiciones actuales.
	// Esto deja a las rutas fragmentadas; las re-empalmaremos al final.
	for _, s := range zone.Slots {
		for _, n := range s.Nodes {
			n.Prev = nil
			n.Next = nil
		}
	}

	// Paso 2: Para cada slot, ensamblar la cadena nueva entre PrevBoundary y NextBoundary.
	// La estructura de cada ruta fuera de los slots permanece intacta.
	// Si dos slots de la misma ruta comparten boundaries, esto sigue funcionando porque
	// nuestras zonas garantizan slots por ruta sin solaparse.
	for i, s := range zone.Slots {
		idsForSlot := perSlot[i]
		newChain := make([]*core.Node, 0, len(idsForSlot))
		for _, id := range idsForSlot {
			n, ok := nodeByID[id]
			if !ok {
				rollback()
				return func() {}, fmt.Errorf("ID %d devuelto por Prolog no pertenece a la zona", id)
			}
			newChain = append(newChain, n)
		}

		prev := s.PrevBoundary
		next := s.NextBoundary

		if len(newChain) == 0 {
			// Slot vacío: prev se conecta directamente con next.
			prev.Next = next
			next.Prev = prev
			continue
		}

		prev.Next = newChain[0]
		newChain[0].Prev = prev
		for k := 0; k < len(newChain)-1; k++ {
			newChain[k].Next = newChain[k+1]
			newChain[k+1].Prev = newChain[k]
		}
		last := newChain[len(newChain)-1]
		last.Next = next
		next.Prev = last
	}

	// Paso 3: Recalcular métricas de las rutas afectadas y validar.
	affected := zone.AffectedRoutes()
	for _, r := range affected {
		if !rebuildRouteMetrics(r) {
			rollback()
			return func() {}, fmt.Errorf("ruta corrupta tras aplicar Prolog (head/tail no termina en depósito)")
		}
		if r.TotalDemand > capacity {
			rollback()
			return func() {}, fmt.Errorf("ruta excede capacidad (%d > %d) tras aplicar Prolog", r.TotalDemand, capacity)
		}
	}

	return rollback, nil
}

// parseMultiRouteOutput acepta strings de la forma `[[1,2,3],[4,5],[6]]` y
// devuelve `[][]int` con K slots.
func parseMultiRouteOutput(out string, expectedSlots int) ([][]int, error) {
	out = strings.TrimSpace(out)
	if !strings.HasPrefix(out, "[[") || !strings.HasSuffix(out, "]]") {
		// Aceptamos también el formato `[]` para slot vacío
		if strings.HasPrefix(out, "[") && strings.HasSuffix(out, "]") && strings.Count(out, "[") == 1 {
			return nil, fmt.Errorf("salida en formato single-list, esperado multi-route: %s", out)
		}
		return nil, fmt.Errorf("salida con formato inesperado: %s", out)
	}

	inner := out[1 : len(out)-1]
	depth := 0
	var current strings.Builder
	var lists []string
	for _, ch := range inner {
		if ch == '[' {
			depth++
			if depth == 1 {
				current.Reset()
				continue
			}
		}
		if ch == ']' {
			depth--
			if depth == 0 {
				lists = append(lists, current.String())
				continue
			}
		}
		if depth == 1 {
			current.WriteRune(ch)
		}
	}
	if len(lists) != expectedSlots {
		return nil, fmt.Errorf("Prolog devolvió %d listas, esperado %d", len(lists), expectedSlots)
	}

	out2 := make([][]int, len(lists))
	for i, raw := range lists {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			out2[i] = []int{}
			continue
		}
		parts := strings.Split(raw, ",")
		ids := make([]int, 0, len(parts))
		for _, p := range parts {
			p = strings.TrimSpace(p)
			if p == "" {
				continue
			}
			id, err := strconv.Atoi(p)
			if err != nil {
				return nil, fmt.Errorf("token inválido %q en lista %d: %w", p, i, err)
			}
			ids = append(ids, id)
		}
		out2[i] = ids
	}
	return out2, nil
}

// rebuildRouteMetrics recorre la ruta desde Head, encuentra el depósito (ID=0)
// como inicio real, y recalcula Head/Tail/Size/TotalDemand. Devuelve false si
// la ruta no termina en depósito o se detecta ciclo.
func rebuildRouteMetrics(r *core.Route) bool {
	if r == nil || r.Head == nil {
		return false
	}

	// Buscar el depósito retrocediendo desde el Head actual con guardia anti-ciclo.
	curr := r.Head
	steps := 0
	for curr.Prev != nil && curr.Location.ID != 0 {
		curr = curr.Prev
		steps++
		if steps > 100000 {
			return false
		}
	}
	r.Head = curr

	visited := make(map[int]int)
	size := 0
	demand := 0

	for n := r.Head; n != nil; n = n.Next {
		visited[n.Location.ID]++
		if visited[n.Location.ID] > 2 {
			return false
		}
		size++
		demand += n.Location.Demand

		if n.Next == nil {
			r.Tail = n
			break
		}
	}

	r.Size = size
	r.TotalDemand = demand

	if r.Tail == nil || r.Tail.Location.ID != 0 {
		return false
	}
	if r.Head.Location.ID != 0 {
		return false
	}
	return true
}
