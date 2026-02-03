package operators

import (
	"github.com/Migueldsc12/Tesis/internal/core"
)

func ThreeOpt(r *core.Route, dist [][]float64) {

	if r.Size < 5 {
		return
	}

	improved := true
	for improved {
		improved = false
		currentA := r.Head

		for i := 0; i < r.Size-3; i++ {
			a := currentA
			b := a.Next

			currentB := b
			for j := i + 1; j < r.Size-2; j++ {
				c := currentB
				d := c.Next

				currentC := d
				for k := j + 1; k < r.Size-1; k++ {
					e := currentC
					f := e.Next
					if f == nil {
						break
					}

					oldCost := dist[a.Location.ID][b.Location.ID] + dist[c.Location.ID][d.Location.ID] + dist[e.Location.ID][f.Location.ID]

					newCosts := [4]float64{
						dist[a.Location.ID][c.Location.ID] + dist[b.Location.ID][d.Location.ID] + dist[e.Location.ID][f.Location.ID], // Case 1
						dist[a.Location.ID][b.Location.ID] + dist[c.Location.ID][e.Location.ID] + dist[d.Location.ID][f.Location.ID], // Case 2
						dist[a.Location.ID][d.Location.ID] + dist[e.Location.ID][b.Location.ID] + dist[c.Location.ID][f.Location.ID], // Case 3
						dist[a.Location.ID][e.Location.ID] + dist[d.Location.ID][c.Location.ID] + dist[b.Location.ID][f.Location.ID], // Case 4
					}

					minNewCost := oldCost
					bestCase := -1
					for caseIdx, newCost := range newCosts {
						if newCost < minNewCost {
							minNewCost = newCost
							bestCase = caseIdx
						}
					}

					if bestCase != -1 {
						switch bestCase {
						case 0:
							startIndex := i + 1
							endIndex := j
							r.ReverseSegment(startIndex, endIndex)
						case 1:
							startIndex := j + 1
							endIndex := k
							r.ReverseSegment(startIndex, endIndex)
						case 2:
							startIndex1 := i + 1
							endIndex1 := j
							startIndex2 := j + 1
							endIndex2 := k
							r.ReverseSegment(startIndex1, endIndex1)
							r.ReverseSegment(startIndex2, endIndex2)
						case 3:
							startIndex := i + 1
							endIndex := k
							r.ReverseSegment(startIndex, endIndex)
						}

						improved = true
					}

					currentC = currentC.Next
				}
				if improved {
					break
				}
				currentB = currentB.Next
			}
			if improved {
				break
			}
			currentA = currentA.Next
		}
	}
}