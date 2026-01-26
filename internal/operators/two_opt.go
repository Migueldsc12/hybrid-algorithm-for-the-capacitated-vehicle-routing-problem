package operators

import (
	"github.com/Migueldsc12/Tesis/internal/core"
)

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

					improved = true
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

								// Update total demands
								routeA.TotalDemand = aCurrent.HeadDemand + bNext.TailDemand
								routeB.TotalDemand = bCurrent.HeadDemand + aNext.TailDemand
								
								// Update size
								routeA.RecalculateSizeAndDemand()
								routeB.RecalculateSizeAndDemand()

								improved = true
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
restart_search:
}

func CapacityOk(r1, r2 *core.Route, q int, a, b, c, d *core.Node) bool {

	// Update demands before checking
	r1.UpdateDemands()
	r2.UpdateDemands()

	headDemandA := a.HeadDemand
	headDemandC := c.HeadDemand

	tailDemandB := b.TailDemand
	tailDemandD := d.TailDemand

	newDemandR1 := headDemandA + tailDemandD
	newDemandR2 := headDemandC + tailDemandB

	return newDemandR1 <= q && newDemandR2 <= q
}

