package spatialGrid

import (
	"sort"

	"github.com/Migueldsc12/Tesis/internal/core"
)

// ZoneSlot representa un segmento contiguo de una ruta concreta que se
// re-optimizará dentro de una zona. Sus fronteras (PrevBoundary y NextBoundary)
// quedan fijas y solo el contenido interior puede cambiar de orden o de slot.
type ZoneSlot struct {
	Route        *core.Route
	SlotIdx      int          // 1-based index dentro de la zona
	Nodes        []*core.Node // nodos actuales del slot (ordenados como aparecen)
	PrevBoundary *core.Node   // nodo anterior al slot (nunca nil; puede ser depósito)
	NextBoundary *core.Node   // nodo siguiente al slot (nunca nil; puede ser depósito)
	LoadOutside  int          // demanda total de la ruta fuera de este slot
}

// Zone agrupa varios slots vecinos espacialmente. Prolog optimizará la
// reasignación y orden de los nodos respetando los límites de cada slot.
type Zone struct {
	Slots    []*ZoneSlot
	AllNodes []*core.Node // unión de Nodes de todos los slots
}

// AffectedRoutes devuelve las rutas únicas tocadas por la zona.
func (z *Zone) AffectedRoutes() []*core.Route {
	seen := make(map[*core.Route]bool)
	var out []*core.Route
	for _, s := range z.Slots {
		if !seen[s.Route] {
			seen[s.Route] = true
			out = append(out, s.Route)
		}
	}
	return out
}

// PromiseScore estima de manera barata si la zona tiene potencial de mejora.
//
// Para zonas multi-ruta (2+ slots): #cruces inter-ruta + ratio max/avg.
// Para zonas intra-ruta (1 slot): solo ratio max/avg, escalado por nodos.
// Una zona con score muy bajo está localmente bien y Prolog no mejorará mucho.
func (z *Zone) PromiseScore(distMatrix [][]float64) float64 {
	if len(z.Slots) == 0 {
		return 0
	}

	type edgeRef struct {
		from, to *core.Node
		slot     *ZoneSlot
	}
	var edges []edgeRef
	for _, s := range z.Slots {
		ext := append([]*core.Node{s.PrevBoundary}, s.Nodes...)
		ext = append(ext, s.NextBoundary)
		for i := 0; i < len(ext)-1; i++ {
			edges = append(edges, edgeRef{ext[i], ext[i+1], s})
		}
	}
	if len(edges) == 0 {
		return 0
	}

	// Cruces inter-ruta (solo aplica a multi-slot).
	crossings := 0
	if len(z.Slots) >= 2 {
		for i := 0; i < len(edges); i++ {
			for j := i + 1; j < len(edges); j++ {
				if edges[i].slot == edges[j].slot {
					continue
				}
				if intersect(edges[i].from.Location, edges[i].to.Location,
					edges[j].from.Location, edges[j].to.Location) {
					crossings++
				}
			}
		}
	}

	// Ratio max/avg edge: detecta aristas anómalamente largas (TSP local malo).
	var sum, maxD float64
	for _, e := range edges {
		d := distanceForProlog(e.from.Location, e.to.Location, distMatrix)
		sum += d
		if d > maxD {
			maxD = d
		}
	}
	avg := sum / float64(len(edges))
	ratio := 0.0
	if avg > 0 {
		ratio = (maxD / avg) - 1.0
	}
	if ratio < 0 {
		ratio = 0
	}
	if ratio > 5 {
		ratio = 5
	}

	// Para zonas intra-ruta (1 slot), incluso ratios moderados son interesantes
	// porque TSP exacto puede pulirlas. Escalamos por #nodos para preferir
	// zonas con más material para reordenar.
	if len(z.Slots) == 1 {
		nodeBoost := float64(len(z.AllNodes)) / 4.0
		return ratio + nodeBoost
	}

	return float64(crossings) + ratio
}

// ZoneDetectionParams parametriza la detección de zonas inter e intra-ruta.
type ZoneDetectionParams struct {
	MaxZones        int     // máximo de zonas devueltas (suma de inter + intra)
	MinSlotsPerZone int     // mínimo de slots por zona (1 = intra-ruta, 2+ = inter-ruta)
	MaxSlotsPerZone int     // máximo de slots por zona
	MinNodesPerSlot int     // mínimo de nodos por slot
	MaxNodesPerSlot int     // máximo de nodos por slot inter-ruta
	MaxNodesIntra   int     // máximo de nodos por slot intra-ruta (TSP exacto puro)
	MaxTotalNodes   int     // máximo total de nodos en una zona
	LongEdgePercent float64 // top % de aristas más largas a considerar como semilla
	MaxIntraZones   int     // máximo de zonas intra-ruta a generar
}

// DefaultZoneParams retorna parámetros razonables para instancias de mediano tamaño.
//
// Compromiso intencional:
//   - MaxNodesPerSlot=5 inter → 5! = 120 perms (TSP barato) + B&B sobre asignaciones.
//   - MaxNodesIntra=7 → 7! = 5040 perms, suficiente para pulir clusters intra-ruta.
//   - MaxSlotsPerZone=3 → hasta 3 rutas a la vez en inter-ruta.
//   - MaxTotalNodes=12 → cota de combinatoria global.
//   - LongEdgePercent=0.05 → seed de aristas más largas para zonas inter.
//   - MaxIntraZones=10 → zonas intra-ruta complementan a las inter-ruta.
func DefaultZoneParams() ZoneDetectionParams {
	return ZoneDetectionParams{
		MaxZones:        14,
		MinSlotsPerZone: 1,
		MaxSlotsPerZone: 3,
		MinNodesPerSlot: 2,
		MaxNodesPerSlot: 5,
		MaxNodesIntra:   7,
		MaxTotalNodes:   12,
		LongEdgePercent: 0.05,
		MaxIntraZones:   10,
	}
}

// DetectInterRouteZones identifica zonas donde nodos de varias rutas se
// entrecruzan, donde existen aristas anómalamente largas, y zonas intra-ruta
// (clusters densos en una sola ruta). Las zonas inter-ruta usan B&B sobre
// asignaciones de nodos a slots; las intra-ruta usan TSP exacto puro.
func (sg *SpatialGrid) DetectInterRouteZones(routes []*core.Route, distMatrix [][]float64, params ZoneDetectionParams) []Zone {
	if sg == nil {
		return nil
	}

	nodeRoute := buildNodeRouteMap(routes)
	if len(nodeRoute) == 0 {
		return nil
	}

	var zones []Zone
	usedNodes := make(map[*core.Node]bool)

	// Estrategia 1: celdas con nodos de múltiples rutas mezclados.
	cellSeeds := sg.collectMixingSeeds(nodeRoute)
	for _, seed := range cellSeeds {
		if len(zones) >= params.MaxZones {
			break
		}
		z, ok := sg.buildZoneFromSeed(seed.routeNodes, nodeRoute, usedNodes, params)
		if ok {
			zones = append(zones, z)
		}
	}

	// Estrategia 2: aristas largas. Cada arista larga (a, a.Next) sugiere que
	// el extremo está mal conectado; tomar nodos cercanos de otras rutas.
	if len(zones) < params.MaxZones {
		edgeSeeds := sg.collectLongEdgeSeeds(routes, nodeRoute, distMatrix, params.LongEdgePercent)
		for _, seed := range edgeSeeds {
			if len(zones) >= params.MaxZones {
				break
			}
			z, ok := sg.buildZoneFromSeed(seed.routeNodes, nodeRoute, usedNodes, params)
			if ok {
				zones = append(zones, z)
			}
		}
	}

	// Estrategia 3: cruces clásicos como respaldo.
	if len(zones) < params.MaxZones {
		crossSeeds := sg.collectCrossingSeeds(nodeRoute)
		for _, seed := range crossSeeds {
			if len(zones) >= params.MaxZones {
				break
			}
			z, ok := sg.buildZoneFromSeed(seed.routeNodes, nodeRoute, usedNodes, params)
			if ok {
				zones = append(zones, z)
			}
		}
	}

	// Estrategia 4: zonas intra-ruta. Para cada ruta, busca segmentos
	// contiguos donde el TSP exacto puede mejorar el orden actual (3-opt
	// no es óptimo). Importante para instancias donde los clusters están
	// dentro de la misma ruta, no inter-ruta.
	if len(zones) < params.MaxZones && params.MaxIntraZones > 0 {
		intraZones := sg.collectIntraRouteZones(routes, distMatrix, usedNodes, params)
		for _, z := range intraZones {
			if len(zones) >= params.MaxZones {
				break
			}
			zones = append(zones, z)
		}
	}

	return zones
}

// collectIntraRouteZones genera zonas de 1 slot por ruta para hacer TSP
// exacto sobre los segmentos con mayor potencial de mejora (mayor relación
// max_edge / avg_edge dentro del segmento).
func (sg *SpatialGrid) collectIntraRouteZones(routes []*core.Route, distMatrix [][]float64, usedNodes map[*core.Node]bool, params ZoneDetectionParams) []Zone {
	type cand struct {
		route   *core.Route
		segment []*core.Node
		score   float64
	}
	var pool []cand

	winSize := params.MaxNodesIntra
	if winSize < 3 {
		winSize = 3
	}

	for _, r := range routes {
		if r == nil || r.Head == nil {
			continue
		}
		// Recolectar nodos cliente (sin depósitos) en orden.
		var clients []*core.Node
		curr := r.Head
		for curr != nil {
			if curr.Location.ID != 0 {
				clients = append(clients, curr)
			}
			curr = curr.Next
		}
		if len(clients) < params.MinNodesPerSlot+1 {
			continue
		}

		// Sliding window: para cada ventana de winSize nodos consecutivos,
		// calcular su score (max/avg edge ratio dentro del segmento + boundaries).
		for start := 0; start+winSize <= len(clients); start++ {
			seg := clients[start : start+winSize]
			anyUsed := false
			for _, n := range seg {
				if usedNodes[n] {
					anyUsed = true
					break
				}
			}
			if anyUsed {
				continue
			}
			score := segmentScore(seg, distMatrix)
			if score <= 0 {
				continue
			}
			pool = append(pool, cand{r, seg, score})
		}
	}

	if len(pool) == 0 {
		return nil
	}

	// Ordenar por score descendente; tomar los mejores N.
	sort.Slice(pool, func(i, j int) bool { return pool[i].score > pool[j].score })

	var out []Zone
	for _, c := range pool {
		if len(out) >= params.MaxIntraZones {
			break
		}
		// Re-verificar que ningún nodo fue marcado por un candidato anterior.
		stillFresh := true
		for _, n := range c.segment {
			if usedNodes[n] {
				stillFresh = false
				break
			}
		}
		if !stillFresh {
			continue
		}
		slot, ok := buildSlot(c.route, c.segment, 1)
		if !ok {
			continue
		}
		zone := Zone{
			Slots:    []*ZoneSlot{slot},
			AllNodes: append([]*core.Node(nil), c.segment...),
		}
		for _, n := range c.segment {
			usedNodes[n] = true
		}
		out = append(out, zone)
	}
	return out
}

// segmentScore mide qué tan "anómalo" es el orden actual de un segmento.
// Score alto = aristas muy desbalanceadas dentro del segmento, candidato a TSP.
func segmentScore(seg []*core.Node, distMatrix [][]float64) float64 {
	if len(seg) < 2 {
		return 0
	}
	prev := seg[0].Prev
	next := seg[len(seg)-1].Next
	if prev == nil || next == nil {
		return 0
	}
	ext := append([]*core.Node{prev}, seg...)
	ext = append(ext, next)

	var sum, maxD float64
	count := 0
	for i := 0; i < len(ext)-1; i++ {
		d := distanceForProlog(ext[i].Location, ext[i+1].Location, distMatrix)
		sum += d
		if d > maxD {
			maxD = d
		}
		count++
	}
	if count == 0 || sum == 0 {
		return 0
	}
	avg := sum / float64(count)
	if avg <= 0 {
		return 0
	}
	ratio := maxD / avg
	if ratio < 1.2 {
		return 0
	}
	return ratio - 1.0
}

// buildNodeRouteMap arma un mapa de cada nodo a su ruta dueña.
func buildNodeRouteMap(routes []*core.Route) map[*core.Node]*core.Route {
	m := make(map[*core.Node]*core.Route)
	for _, r := range routes {
		curr := r.Head
		for curr != nil {
			m[curr] = r
			curr = curr.Next
		}
	}
	return m
}

// seed describe nodos candidatos agrupados por ruta para construir una zona.
type seed struct {
	routeNodes map[*core.Route][]*core.Node
}

// collectMixingSeeds escanea celdas con nodos de varias rutas y devuelve
// semillas ordenadas por riqueza (más rutas + más nodos primero).
func (sg *SpatialGrid) collectMixingSeeds(nodeRoute map[*core.Node]*core.Route) []seed {
	type scored struct {
		s     seed
		score int
	}
	var pool []scored

	for r := 0; r < sg.NumRows; r++ {
		for c := 0; c < sg.NumCols; c++ {
			cellNodes := sg.Cells[r][c]
			if len(cellNodes) < 4 {
				continue
			}
			byRoute := make(map[*core.Route][]*core.Node)
			for _, n := range cellNodes {
				if rt, ok := nodeRoute[n]; ok {
					byRoute[rt] = append(byRoute[rt], n)
				}
			}
			if len(byRoute) < 2 {
				continue
			}
			score := len(byRoute)*100 + len(cellNodes)
			pool = append(pool, scored{seed{byRoute}, score})
		}
	}

	sort.Slice(pool, func(i, j int) bool { return pool[i].score > pool[j].score })
	out := make([]seed, len(pool))
	for i, p := range pool {
		out[i] = p.s
	}
	return out
}

// collectLongEdgeSeeds toma las aristas más largas relativas y las usa
// como semillas de zona, tomando vecindario de otras rutas alrededor.
func (sg *SpatialGrid) collectLongEdgeSeeds(routes []*core.Route, nodeRoute map[*core.Node]*core.Route, distMatrix [][]float64, topPct float64) []seed {
	type edge struct {
		from   *core.Node
		dist   float64
		route  *core.Route
	}
	var edges []edge

	for _, r := range routes {
		curr := r.Head
		for curr != nil && curr.Next != nil {
			d := distanceForProlog(curr.Location, curr.Next.Location, distMatrix)
			edges = append(edges, edge{curr, d, r})
			curr = curr.Next
		}
	}
	if len(edges) == 0 {
		return nil
	}

	sort.Slice(edges, func(i, j int) bool { return edges[i].dist > edges[j].dist })

	limit := int(float64(len(edges)) * topPct)
	if limit < 5 {
		limit = 5
	}
	if limit > len(edges) {
		limit = len(edges)
	}

	var seeds []seed
	for i := 0; i < limit; i++ {
		e := edges[i]
		row, col := sg.GetCellIndices(e.from.Location.X, e.from.Location.Y)
		byRoute := make(map[*core.Route][]*core.Node)
		// Tomamos las celdas vecinas (3x3) para enriquecer la mezcla.
		for dr := -1; dr <= 1; dr++ {
			for dc := -1; dc <= 1; dc++ {
				rr, cc := row+dr, col+dc
				if rr < 0 || rr >= sg.NumRows || cc < 0 || cc >= sg.NumCols {
					continue
				}
				for _, n := range sg.Cells[rr][cc] {
					if rt, ok := nodeRoute[n]; ok {
						byRoute[rt] = append(byRoute[rt], n)
					}
				}
			}
		}
		// Garantizamos incluir al endpoint y su sucesor.
		if rt, ok := nodeRoute[e.from]; ok {
			byRoute[rt] = appendUnique(byRoute[rt], e.from)
			if e.from.Next != nil {
				byRoute[rt] = appendUnique(byRoute[rt], e.from.Next)
			}
		}
		if len(byRoute) >= 2 {
			seeds = append(seeds, seed{byRoute})
		}
	}
	return seeds
}

// collectCrossingSeeds detecta cruces clásicos (intersección de aristas)
// pero retornándolos como semillas multi-ruta agrupadas por ruta.
func (sg *SpatialGrid) collectCrossingSeeds(nodeRoute map[*core.Node]*core.Route) []seed {
	var seeds []seed
	used := make(map[[2]int]bool)

	for r := 0; r < sg.NumRows; r++ {
		for c := 0; c < sg.NumCols; c++ {
			nodesInCell := sg.Cells[r][c]
			if len(nodesInCell) < 2 {
				continue
			}
			for i := 0; i < len(nodesInCell); i++ {
				a := nodesInCell[i]
				if a.Next == nil {
					continue
				}
				for j := i + 1; j < len(nodesInCell); j++ {
					b := nodesInCell[j]
					if b.Next == nil || a == b {
						continue
					}
					if nodeRoute[a] == nodeRoute[b] {
						continue
					}
					idA, idB := a.Location.ID, b.Location.ID
					if idA > idB {
						idA, idB = idB, idA
					}
					key := [2]int{idA, idB}
					if used[key] {
						continue
					}
					if !intersect(a.Location, a.Next.Location, b.Location, b.Next.Location) {
						continue
					}
					used[key] = true
					byRoute := make(map[*core.Route][]*core.Node)
					addPair(byRoute, nodeRoute, a)
					addPair(byRoute, nodeRoute, a.Next)
					addPair(byRoute, nodeRoute, b)
					addPair(byRoute, nodeRoute, b.Next)
					if len(byRoute) >= 2 {
						seeds = append(seeds, seed{byRoute})
					}
				}
			}
		}
	}
	return seeds
}

func addPair(byRoute map[*core.Route][]*core.Node, nodeRoute map[*core.Node]*core.Route, n *core.Node) {
	if rt, ok := nodeRoute[n]; ok {
		byRoute[rt] = appendUnique(byRoute[rt], n)
	}
}

func appendUnique(s []*core.Node, n *core.Node) []*core.Node {
	for _, e := range s {
		if e == n {
			return s
		}
	}
	return append(s, n)
}

// buildZoneFromSeed convierte un mapa ruta->candidatos en una Zone consolidada.
// Para cada ruta selecciona el segmento contiguo más rico de candidatos,
// limita el tamaño y calcula PrevBoundary/NextBoundary y LoadOutside.
func (sg *SpatialGrid) buildZoneFromSeed(routeNodes map[*core.Route][]*core.Node, nodeRoute map[*core.Node]*core.Route, usedNodes map[*core.Node]bool, params ZoneDetectionParams) (Zone, bool) {
	type rs struct {
		route *core.Route
		nodes []*core.Node
	}
	var rss []rs
	for r, nodes := range routeNodes {
		clean := filterValid(nodes, usedNodes)
		seg := longestContiguousSegment(r, clean)
		if len(seg) < params.MinNodesPerSlot {
			continue
		}
		if len(seg) > params.MaxNodesPerSlot {
			seg = seg[:params.MaxNodesPerSlot]
		}
		rss = append(rss, rs{r, seg})
	}

	if len(rss) < params.MinSlotsPerZone {
		return Zone{}, false
	}

	// Ordenar por tamaño descendente y tomar los mejores MaxSlotsPerZone.
	sort.Slice(rss, func(i, j int) bool { return len(rss[i].nodes) > len(rss[j].nodes) })
	if len(rss) > params.MaxSlotsPerZone {
		rss = rss[:params.MaxSlotsPerZone]
	}

	totalNodes := 0
	for _, x := range rss {
		totalNodes += len(x.nodes)
	}
	if totalNodes > params.MaxTotalNodes {
		// Recortar proporcionalmente.
		over := totalNodes - params.MaxTotalNodes
		for over > 0 {
			// recortar del slot más grande
			sort.Slice(rss, func(i, j int) bool { return len(rss[i].nodes) > len(rss[j].nodes) })
			if len(rss[0].nodes) <= params.MinNodesPerSlot {
				break
			}
			rss[0].nodes = rss[0].nodes[:len(rss[0].nodes)-1]
			over--
		}
	}

	zone := Zone{}
	zone.Slots = make([]*ZoneSlot, 0, len(rss))
	for idx, x := range rss {
		slot, ok := buildSlot(x.route, x.nodes, idx+1)
		if !ok {
			continue
		}
		zone.Slots = append(zone.Slots, slot)
		for _, n := range x.nodes {
			zone.AllNodes = append(zone.AllNodes, n)
			usedNodes[n] = true
		}
	}

	if len(zone.Slots) < params.MinSlotsPerZone {
		return Zone{}, false
	}
	return zone, true
}

// filterValid descarta nodos ya usados, depósitos y nodos sin rutas.
func filterValid(nodes []*core.Node, used map[*core.Node]bool) []*core.Node {
	var out []*core.Node
	for _, n := range nodes {
		if n == nil || used[n] {
			continue
		}
		if n.Location.ID == 0 {
			continue
		}
		out = append(out, n)
	}
	return out
}

// longestContiguousSegment toma un conjunto de candidatos y devuelve el
// subconjunto más grande que aparece como secuencia contigua en la ruta.
// Recorremos la ruta linealmente, acumulando rachas de nodos presentes en el set.
func longestContiguousSegment(r *core.Route, candidates []*core.Node) []*core.Node {
	if r == nil || len(candidates) == 0 {
		return nil
	}
	set := make(map[*core.Node]bool, len(candidates))
	for _, n := range candidates {
		set[n] = true
	}

	var best []*core.Node
	var current []*core.Node
	curr := r.Head
	for curr != nil {
		if set[curr] && curr.Location.ID != 0 {
			current = append(current, curr)
			if len(current) > len(best) {
				best = append([]*core.Node(nil), current...)
			}
		} else {
			current = nil
		}
		curr = curr.Next
	}
	return best
}

// buildSlot calcula las fronteras y carga externa para un segmento dado.
// Si la ruta es demasiado pequeña como para tener fronteras válidas (depósito
// virtual), usamos el depósito real (Head/Tail) como frontera.
func buildSlot(r *core.Route, segment []*core.Node, slotIdx int) (*ZoneSlot, bool) {
	if r == nil || len(segment) == 0 {
		return nil, false
	}
	first := segment[0]
	last := segment[len(segment)-1]
	prev := first.Prev
	next := last.Next
	if prev == nil || next == nil {
		// Slot sin frontera real (toca el extremo de la lista). Buscamos el
		// depósito virtual (asumido como Head/Tail) o cualquier nodo válido.
		if prev == nil {
			prev = r.Head
			if prev == first {
				return nil, false
			}
		}
		if next == nil {
			next = r.Tail
			if next == last {
				return nil, false
			}
		}
	}

	loadOutside := r.TotalDemand
	for _, n := range segment {
		loadOutside -= n.Location.Demand
	}
	if loadOutside < 0 {
		loadOutside = 0
	}

	return &ZoneSlot{
		Route:        r,
		SlotIdx:      slotIdx,
		Nodes:        append([]*core.Node(nil), segment...),
		PrevBoundary: prev,
		NextBoundary: next,
		LoadOutside:  loadOutside,
	}, true
}
