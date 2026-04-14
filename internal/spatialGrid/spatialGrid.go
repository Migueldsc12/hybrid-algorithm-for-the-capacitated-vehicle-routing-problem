package spatialGrid

import (
	"math"

	"github.com/Migueldsc12/Tesis/internal/core"
)

type SpatialGrid struct {
	MinX, MaxX float64
	MinY, MaxY float64
	CellSizeX  float64
	CellSizeY  float64
	NumCols    int
	NumRows    int
	Cells      [][][]*core.Node
}

type ConflictZone struct {
	Nodes []*core.Node
}

func NewSpatialGrid(inst *core.CVRPInstance) *SpatialGrid {
	if len(inst.Locations) == 0 {
		return nil
	}

	numCellsPerSide := int(math.Sqrt(float64(len(inst.Locations)) / 4.0))
	if numCellsPerSide < 1 {
		numCellsPerSide = 1
	}

	sg := &SpatialGrid{
		NumCols: numCellsPerSide,
		NumRows: numCellsPerSide,
	}

	// Calculate grid boundaries and cell sizes
	sg.MinX, sg.MaxX = inst.Locations[0].X, inst.Locations[0].X
	sg.MinY, sg.MaxY = inst.Locations[0].Y, inst.Locations[0].Y

	for _, loc := range inst.Locations {
		if loc.X < sg.MinX {
			sg.MinX = loc.X
		}
		if loc.X > sg.MaxX {
			sg.MaxX = loc.X
		}
		if loc.Y < sg.MinY {
			sg.MinY = loc.Y
		}
		if loc.Y > sg.MaxY {
			sg.MaxY = loc.Y
		}
	}

	// Define cell sizes with a small buffer to avoid edge cases
	sg.CellSizeX = (sg.MaxX - sg.MinX + 0.0001) / float64(sg.NumCols)
	sg.CellSizeY = (sg.MaxY - sg.MinY + 0.0001) / float64(sg.NumRows)

	// Initialize cells
	sg.Cells = make([][][]*core.Node, sg.NumRows)
	for i := range sg.Cells {
		sg.Cells[i] = make([][]*core.Node, sg.NumCols)
	}

	return sg
}

func (sg *SpatialGrid) IndexRoutes(routes []*core.Route) {
	for _, r := range routes {
		current := r.Head
		for current != nil {
			row, col := sg.GetCellIndices(current.Location.X, current.Location.Y)
			if row >= 0 && row < sg.NumRows && col >= 0 && col < sg.NumCols {
				sg.Cells[row][col] = append(sg.Cells[row][col], current)
			}
			current = current.Next
		}
	}
}

func (sg *SpatialGrid) GetCellIndices(x, y float64) (int, int) {
	col := int((x - sg.MinX) / sg.CellSizeX)
	row := int((y - sg.MinY) / sg.CellSizeY)
	if col >= sg.NumCols {
		col = sg.NumCols - 1
	}
	if row >= sg.NumRows {
		row = sg.NumRows - 1
	}
	if col < 0 {
		col = 0
	}
	if row < 0 {
		row = 0
	}
	return row, col
}

func orientation(p, q, r core.Location) int {
	val := (q.Y-p.Y)*(r.X-q.X) - (q.X-p.X)*(r.Y-q.Y)
	if val == 0 {
		return 0
	} // colineales
	if val > 0 {
		return 1
	} // horario
	return 2 // antihorario
}

func intersect(p1, q1, p2, q2 core.Location) bool {
	o1 := orientation(p1, q1, p2)
	o2 := orientation(p1, q1, q2)
	o3 := orientation(p2, q2, p1)
	o4 := orientation(p2, q2, q1)

	return o1 != o2 && o3 != o4
}

// Intersect is a public helper for external modules that have *core.Location pointers.
func Intersect(p1, q1, p2, q2 *core.Location) bool {
	if p1 == nil || q1 == nil || p2 == nil || q2 == nil {
		return false
	}
	return intersect(*p1, *q1, *p2, *q2)
}

func (sg *SpatialGrid) DetectConflictZones(limitZones int) []ConflictZone {
	var zones []ConflictZone
	
	// Track which node pairs have already been used as conflict seeds to avoid
	usedSeeds := make(map[[2]int]bool)

	for r := 0; r < sg.NumRows; r++ {
		for c := 0; c < sg.NumCols; c++ {
			nodesInCell := sg.Cells[r][c]
			if len(nodesInCell) < 2 {
				continue
			}

			for i := 0; i < len(nodesInCell); i++ {
				nodeA := nodesInCell[i]
				if nodeA.Next == nil {
					continue
				}

				for j := i + 1; j < len(nodesInCell); j++ {
					nodeB := nodesInCell[j]
					if nodeB.Next == nil || nodeA == nodeB {
						continue
					}

					// Skip if we already used this pair as a crossing seed
					idA, idB := nodeA.Location.ID, nodeB.Location.ID
					if idA > idB {
						idA, idB = idB, idA
					}
					seedKey := [2]int{idA, idB}
					if usedSeeds[seedKey] {
						continue
					}

					// If the edges intersect, we add the involved nodes to the conflict zone
					if intersect(nodeA.Location, nodeA.Next.Location, nodeB.Location, nodeB.Next.Location) {
						usedSeeds[seedKey] = true
						zone := sg.getVicinity(nodeA, nodeB, 10)
						if len(zone.Nodes) >= 3 {
							zones = append(zones, zone)
						}
						if len(zones) >= limitZones {
							return zones
						}
					}
				}
			}
		}
	}
	return zones
}

func (sg *SpatialGrid) getVicinity(a, b *core.Node, n int) ConflictZone {
	nodeSet := make(map[int]*core.Node)

	// We add the nodes of the initial crossing
	nodeSet[a.Location.ID] = a
	nodeSet[b.Location.ID] = b

	if a.Next != nil {
		nodeSet[a.Next.Location.ID] = a.Next
	}
	if b.Next != nil {
		nodeSet[b.Next.Location.ID] = b.Next
	}

	currA, currB := a, b

	// Balanced expansion to reach 'n' nodes
	for i := 0; i < n*2 && len(nodeSet) < n; i++ {
		if currA != nil && currA.Prev != nil {
			currA = currA.Prev
			nodeSet[currA.Location.ID] = currA
		}
		if len(nodeSet) >= n {
			break
		}

		if currB != nil && currB.Next != nil {
			currB = currB.Next
			nodeSet[currB.Location.ID] = currB
		}
		if currA == nil && currB == nil {
			break
		}
	}
	// We convert the set to a slice of pointers
	res := make([]*core.Node, 0, len(nodeSet))
	for _, node := range nodeSet {
		res = append(res, node)
	}

	return ConflictZone{Nodes: res}

}
