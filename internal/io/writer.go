package io

import (
	"fmt"
	"math"
	"os"
	"strings"
	"github.com/Migueldsc12/Tesis/internal/core"
)

func SaveSolution(routes []*core.Route, filename string) error {
    var solution strings.Builder
    var totalCost float64
    
    for i, route := range routes {
        solution.WriteString(fmt.Sprintf("Route #%d:", i+1))
        totalCost += route.TotalDistance()
        
        current := route.Head
				// skip the depot
        if current != nil && current.Location.ID == 0 {
            current = current.Next
        }
        
        for current != nil {
            // skip depot
            if current.Next == nil && current.Location.ID == 0 {
                break
            }
            solution.WriteString(fmt.Sprintf(" %d", current.Location.ID))
            current = current.Next
        }
        solution.WriteString("\n")
    }
    
    roundedCost := int(math.Round(totalCost))
    solution.WriteString(fmt.Sprintf("\nCost %d", roundedCost))
    
    if !strings.HasSuffix(filename, ".sol") {
        filename += ".sol"
    }
    
    return os.WriteFile(filename, []byte(solution.String()), 0644)
}