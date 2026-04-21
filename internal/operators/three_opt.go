package operators

import (
	"github.com/Migueldsc12/Tesis/internal/core"
)

// ThreeOpt aplica busqueda local 3-opt intra-ruta sobre una Route.
// Se asume matriz de distancias simetrica.
//
// Detalle: dadas tres aristas eliminadas (a,b), (c,d), (e,f) sobre la ruta
//
//	... a - b ... c - d ... e - f ...
//
// (con B = b..c y C = d..e como subsegmentos), se evaluan las 7 variantes
// no triviales de reconexion y se aplica la que mas reduzca el costo.
//
// Casos evaluados (en matriz simetrica):
//
//  0. reverse(B)        -> a, rev(B), C, f                (= 2-opt en aristas a-b, c-d)
//  1. reverse(C)        -> a, B, rev(C), f                (= 2-opt en aristas c-d, e-f)
//  2. reverse(B) + reverse(C) -> a, rev(B), rev(C), f     (3-opt real)
//  3. reverse(B union C)-> a, rev(B u C), f               (= 2-opt en aristas a-b, e-f)
//  4. swap              -> a, C, B, f                     (3-opt real, sin reversales)
//  5. rev(C) + B        -> a, rev(C), B, f                (3-opt real)
//  6. C + rev(B)        -> a, C, rev(B), f                (3-opt real)
//
// El operador aplica first-improvement y reinicia la busqueda al detectar
// una mejora (estrategia estable y compatible con el windowing).
func ThreeOpt(r *core.Route, dist [][]float64) {
	if r == nil || r.Size < 5 {
		return
	}

	const (
		maxPasses    = 5
		neighborhood = 25
		epsilon      = 1e-9
	)

	improved := true
	pass := 0

	for improved && pass < maxPasses {
		pass++
		improved = false

		a := r.Head
	outer:
		for a != nil && a.Next != nil {
			b := a.Next
			if b == nil || b.Next == nil {
				a = a.Next
				continue
			}

			// c recorre el final del segmento B (b..c) hasta neighborhood saltos.
			c := b
			for jSteps := 0; jSteps < neighborhood && c != nil; jSteps++ {
				d := c.Next
				if d == nil || d.Next == nil {
					c = c.Next
					continue
				}

				// e recorre el final del segmento C (d..e) hasta neighborhood saltos.
				e := d
				for kSteps := 0; kSteps < neighborhood && e != nil; kSteps++ {
					f := e.Next
					if f == nil {
						break
					}

					aID, bID := a.Location.ID, b.Location.ID
					cID, dID := c.Location.ID, d.Location.ID
					eID, fID := e.Location.ID, f.Location.ID

					oldEdges := dist[aID][bID] + dist[cID][dID] + dist[eID][fID]

					// Se calcula el costo de las 3 aristas resultantes en cada caso
					// (las aristas internas invertidas mantienen el mismo costo en
					// matriz simetrica, por lo que solo basta con las 3 aristas de
					// "frontera" del nuevo ordenamiento).
					candidates := [7]float64{
						dist[aID][cID] + dist[bID][dID] + dist[eID][fID], // 0
						dist[aID][bID] + dist[cID][eID] + dist[dID][fID], // 1
						dist[aID][cID] + dist[bID][eID] + dist[dID][fID], // 2
						dist[aID][eID] + dist[cID][dID] + dist[bID][fID], // 3
						dist[aID][dID] + dist[eID][bID] + dist[cID][fID], // 4
						dist[aID][eID] + dist[dID][bID] + dist[cID][fID], // 5
						dist[aID][dID] + dist[eID][cID] + dist[bID][fID], // 6
					}

					bestCase := -1
					bestCost := oldEdges - epsilon
					for idx, cand := range candidates {
						if cand < bestCost {
							bestCost = cand
							bestCase = idx
						}
					}

					if bestCase != -1 {
						applyThreeOptMove(r, a, b, c, d, e, f, bestCase)
						improved = true
						break outer
					}

					e = e.Next
				}

				c = c.Next
			}

			a = a.Next
		}
	}

	// Los movimientos intra-ruta no cambian la demanda total pero sí pueden
	// alterar la posicion de cada nodo dentro de la ruta, invalidando
	// HeadDemand/TailDemand usados por otros operadores (p.ej. 2-opt*).
	r.UpdateDemands()
}

// applyThreeOptMove reconecta el segmento (a, f) de la ruta segun el caso.
//
// Antes: a -> b ... c -> d ... e -> f
// Donde B = b..c, C = d..e.
//
// Reconstruye el tramo central con el ordenamiento indicado por moveID y
// actualiza los punteros/tail sin invalidar los nodos. Toma O(|B| + |C|).
func applyThreeOptMove(r *core.Route, a, b, c, d, e, f *core.Node, moveID int) {
	segB := collectSegment(b, c)
	segC := collectSegment(d, e)

	var middle []*core.Node
	switch moveID {
	case 0:
		middle = append(middle, reverseNodes(segB)...)
		middle = append(middle, segC...)
	case 1:
		middle = append(middle, segB...)
		middle = append(middle, reverseNodes(segC)...)
	case 2:
		middle = append(middle, reverseNodes(segB)...)
		middle = append(middle, reverseNodes(segC)...)
	case 3:
		whole := make([]*core.Node, 0, len(segB)+len(segC))
		whole = append(whole, segB...)
		whole = append(whole, segC...)
		middle = reverseNodes(whole)
	case 4:
		middle = append(middle, segC...)
		middle = append(middle, segB...)
	case 5:
		middle = append(middle, reverseNodes(segC)...)
		middle = append(middle, segB...)
	case 6:
		middle = append(middle, segC...)
		middle = append(middle, reverseNodes(segB)...)
	default:
		return
	}

	prev := a
	for _, n := range middle {
		prev.Next = n
		n.Prev = prev
		prev = n
	}
	prev.Next = f
	if f != nil {
		f.Prev = prev
	} else {
		r.Tail = prev
	}
}

// collectSegment devuelve los nodos desde start hasta end (inclusive) en orden
// siguiendo los punteros Next. Se asume que end es alcanzable desde start.
func collectSegment(start, end *core.Node) []*core.Node {
	var out []*core.Node
	cur := start
	for cur != nil {
		out = append(out, cur)
		if cur == end {
			break
		}
		cur = cur.Next
	}
	return out
}

// reverseNodes retorna un slice con los mismos nodos en orden inverso.
func reverseNodes(s []*core.Node) []*core.Node {
	n := len(s)
	out := make([]*core.Node, n)
	for i, v := range s {
		out[n-1-i] = v
	}
	return out
}
