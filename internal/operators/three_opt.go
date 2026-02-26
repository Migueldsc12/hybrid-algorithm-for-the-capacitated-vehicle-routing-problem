package operators

import (
	"github.com/Migueldsc12/Tesis/internal/core"
)

func ThreeOpt(r *core.Route, dist [][]float64) {

	if r.Size < 5 {
		return
	}

	// Restringimos las ejecuciones a 1 o 2 máximo para acelerar
	maxPasses := 1
	
	for pass := 0; pass < maxPasses; pass++ {
		improved := false
		currentA := r.Head

		for i := 0; i < r.Size-3; i++ {
			a := currentA
			if a == nil { break }
			b := a.Next
			if b == nil { break }

			currentB := b
			// Límite de búsqueda (Neighborhood windowing) para evitar O(N³)
			// Limitamos j a mirar solo los siguientes 40 nodos
			limitJ := i + 40
			if limitJ > r.Size-2 {
				limitJ = r.Size - 2
			}

			for j := i + 1; j < limitJ; j++ {
				c := currentB
				if c == nil { break }
				d := c.Next
				if d == nil { break }

				currentC := d
				
				// Limitamos k a mirar solo los siguientes 40 nodos respecto a j
				limitK := j + 40
				if limitK > r.Size-1 {
					limitK = r.Size - 1
				}

				for k := j + 1; k < limitK; k++ {
					e := currentC
					if e == nil { break }
					f := e.Next
					if f == nil { break }

					// Costo actual
					oldCost := dist[a.Location.ID][b.Location.ID] + dist[c.Location.ID][d.Location.ID] + dist[e.Location.ID][f.Location.ID]

					// Costos posibles (4 variaciones de recombinación en 3-opt puro)
					newCosts := [4]float64{
						dist[a.Location.ID][c.Location.ID] + dist[b.Location.ID][d.Location.ID] + dist[e.Location.ID][f.Location.ID], // Case 1
						dist[a.Location.ID][b.Location.ID] + dist[c.Location.ID][e.Location.ID] + dist[d.Location.ID][f.Location.ID], // Case 2
						dist[a.Location.ID][d.Location.ID] + dist[e.Location.ID][b.Location.ID] + dist[c.Location.ID][f.Location.ID], // Case 3
						dist[a.Location.ID][e.Location.ID] + dist[d.Location.ID][c.Location.ID] + dist[b.Location.ID][f.Location.ID], // Case 4
					}

					minNewCost := oldCost
					bestCase := -1
					for caseIdx, newCost := range newCosts {
						// Si mejora de manera significativa (> 0.001)
						if newCost < minNewCost-0.001 {
							minNewCost = newCost
							bestCase = caseIdx
						}
					}

					if bestCase != -1 {
						switch bestCase {
						case 0:
							r.ReverseSegment(i+1, j)
						case 1:
							r.ReverseSegment(j+1, k)
						case 2:
							r.ReverseSegment(i+1, j)
							r.ReverseSegment(j+1, k)
						case 3:
							r.ReverseSegment(i+1, k)
						}

						improved = true
					}

					currentC = currentC.Next
				}
				currentB = currentB.Next
			}
			currentA = currentA.Next
		}
		
		if !improved {
			break
		}
	}
}