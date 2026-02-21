package operators

import (
	"github.com/Migueldsc12/Tesis/internal/core"
)

// func TwoOpt(routes []*core.Route, dist [][]float64) {
//     for _, r := range routes{
//         // Solo aplicamos si la ruta tiene nodos suficientes para un intercambio
//         if r != nil && r.Size >= 4 {
//             TwoOptInd(r, dist)
//         }
//     }
// }

func TwoOpt(r *core.Route, dist [][]float64) {

	// Edge case: if the route has less than 4 nodes, no improvement is possible
	if r.Size < 4 {
		return
	}

	// Main 2-opt loop
	improved := true
	for improved {
		improved = false
		currentA := r.Head

		for i := 0; i < r.Size-2; i++ { // up to Size-2 to ensure b and d exist
			a := currentA
			b := a.Next

			currentB := b
			for j := i + 1; j < r.Size-1; j++ { // up to Size-1 to ensure d exists
				c := currentB
				d := c.Next
				if d == nil {
					break
				}

				// Calculate the cost difference
				oldCost := dist[a.Location.ID][b.Location.ID] + dist[c.Location.ID][d.Location.ID]
				newCost := dist[a.Location.ID][c.Location.ID] + dist[b.Location.ID][d.Location.ID]

				// If the new cost is lower, perform the 2-opt swap
				if newCost < oldCost {
					// Perform the 2-opt swap by reversing the segment between currentA.Next and currentB
					startIndex := i + 1
					endIndex := j
					r.ReverseSegment(startIndex, endIndex) // Reverses the segment between b and c

					// Update node demands/head/tail after restructuring
					r.UpdateDemands()

					improved = true
					// break the inner loop immediately to avoid traversing invalidated pointers
					break
				}
				currentB = currentB.Next // Move to the next node
			}
			if improved { // If an improvement was made, restart the process
				break
			}
			currentA = currentA.Next // Move to the next node
		}
	}
}

func TwoOptStar(routes []*core.Route, dist [][]float64, capacity int) {
	improved := true

	for improved {
		improved = false
	restart_search:
		// Iterate over all pairs of routes
		for i := 0; i < len(routes)-1; i++ {
			routeA := routes[i]
			routeA.UpdateDemands()

			for j := i + 1; j < len(routes); j++ {
				routeB := routes[j]
				routeB.UpdateDemands()

				// Try all pairs of edges between routeA and routeB
				aCurrent := routeA.Head
				for aCurrent != nil && aCurrent.Next != nil {
					aNext := aCurrent.Next

					bCurrent := routeB.Head

					for bCurrent != nil && bCurrent.Next != nil {
						bNext := bCurrent.Next

						// Check capacity constraints
						if CapacityOk(routeA, routeB, capacity, aCurrent, aNext, bCurrent, bNext) {
							// Calculate the cost difference
							oldCost := dist[aCurrent.Location.ID][aNext.Location.ID] + dist[bCurrent.Location.ID][bNext.Location.ID]
							newCost := dist[aCurrent.Location.ID][bNext.Location.ID] + dist[bCurrent.Location.ID][aNext.Location.ID]

							if newCost < oldCost {
								// Perform the 2-opt* swap

								// Save tail
								tailA := routeA.Tail // end of routes

								// update segments
								aCurrent.Next = bNext
								bNext.Prev = aCurrent
								routeA.Tail = routeB.Tail

								bCurrent.Next = aNext
								aNext.Prev = bCurrent
								routeB.Tail = tailA

								// Recalculate sizes and demands for both routes
								routeA.RecalculateSizeAndDemand()
								routeA.UpdateDemands()
								routeB.RecalculateSizeAndDemand()
								routeB.UpdateDemands()

								improved = true
								// restart the search from the beginning of this outer iteration
								goto restart_search
							}
						}
						// Move to the next edge in routeB
						bCurrent = bCurrent.Next
					}
					// Move to the next edge in routeA
					aCurrent = aCurrent.Next
				}
			}
		}
	}
}

func CapacityOk(r1, r2 *core.Route, q int, a, b, c, d *core.Node) bool {

	// Update demands before checking
	r1.UpdateDemands()
	r2.UpdateDemands()

	// After swapping edges (a,b) and (c,d) into (a,d) and (c,b),
	// new route1 will contain: nodes up to and including `a`, plus nodes from `d` to the end.
	// new route2 will contain: nodes up to and including `c`, plus nodes from `b` to the end.

	newDemandR1 := a.HeadDemand + a.Location.Demand + d.TailDemand + d.Location.Demand
	newDemandR2 := c.HeadDemand + c.Location.Demand + b.TailDemand + b.Location.Demand

	return newDemandR1 <= q && newDemandR2 <= q
}
