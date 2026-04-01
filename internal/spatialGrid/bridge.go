package spatialGrid

import (
	"bytes"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"strconv"

	"github.com/Migueldsc12/Tesis/internal/core"
)

const PrologDataPath = "../../internal/prolog/data"

func ExportToProlog(zone ConflictZone, filename string, maxCap int) error{

	err:= os.MkdirAll(PrologDataPath, 0755)
	if err != nil {
		return err
	}

	fullPath := filepath.Join(PrologDataPath, filename)

	f,err := os.Create(fullPath)
	if err != nil {
		return err
	}
	defer f.Close()

	fmt.Fprintln(f, "% Data from the conflict zone")
	// Distance matrix between all nodes in the zone
	for i, n1 := range zone.Nodes {
		for j, n2 := range zone.Nodes {
			if i == j {
				continue
			}
			// Calculate Euclidean distance
			dist := math.Sqrt(math.Pow(n1.Location.X-n2.Location.X, 2) + math.Pow(n1.Location.Y-n2.Location.Y, 2))
			fmt.Fprintf(f, "dist(%d, %d, %.2f).\n", n1.Location.ID, n2.Location.ID, dist)
		}
	}
	// Demands
	fmt.Fprintln(f, "\n%% Demand for each node")
	for _, n := range zone.Nodes {
		fmt.Fprintf(f, "demand(%d, %d).\n", n.Location.ID, n.Location.Demand)
	}

	// Global configuration
	fmt.Fprintf(f, "\nmax_capacity(%d).\n", maxCap)

	var ids []string
	for _, n := range zone.Nodes {
		ids = append(ids, fmt.Sprint(n.Location.ID))
	}
	fmt.Fprintf(f, "\nnode_list([%s]).\n", strings.Join(ids, ","))

	fmt.Printf("Archivo %s generado con éxito.\n", filename)
	return nil
}

func SolveWithProlog(prologScript string, dataFile string) (string, error) {
	absScript, _ := filepath.Abs(prologScript)
	absData, _ := filepath.Abs(dataFile)

	query := fmt.Sprintf("solve('%s', Solution), write(Solution), halt.", absData)

	cmd := exec.Command("swipl", "-s", absScript, "-g", query)

	var out bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &out    
	cmd.Stderr = &stderr 

	err := cmd.Run()
	if err != nil {
		return "", fmt.Errorf("error de Prolog: %v - %s", err, stderr.String())
	}

	result := strings.TrimSpace(out.String())
	return result, nil
}

func ApplyPrologSolution(output string, zone ConflictZone) error {
	clean := strings.Trim(output, "[] ")
	parts := strings.Split(clean, ",")

	if len(parts) < 2 { 
		fmt.Println("Solución de Prolog no válida:", output)
		return nil }
	
	// Temporal map
	nodeMap := make(map[int]*core.Node)
	for _,n := range zone.Nodes {
		nodeMap[n.Location.ID] = n
	}

	for i := 0; i < len(parts)-1; i++ {
		idCurr, _ := strconv.Atoi(strings.TrimSpace(parts[i]))
		idNext, _ := strconv.Atoi(strings.TrimSpace(parts[i+1]))

		nodeCurr := nodeMap[idCurr]
		nodeNext := nodeMap[idNext]

		if nodeCurr != nil && nodeNext != nil {
			nodeCurr.Next = nodeNext
			nodeNext.Prev = nodeCurr
		}
	}



	return nil}