package io

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"github.com/Migueldsc12/Tesis/internal/core"
)

func LoadCVRPInstance(filename string) (*core.CVRPInstance, error){
	file, err := os.Open(filename)

	if err != nil { 
		return nil, err 
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	var name, comment, edgeWeightType, edgeWeightFormat, nodeCoordType string
	var dimension, capacity int
	var locations []core.Location
	var demands []int
	var distanceMatrix [][]float64
	var depotIds []int

	edgeWeightLineCount := 0
	state := 0		//states: 0=headers, 1=coordinates, 2=demands, 3=deposit
	coordCount := 0

	for scanner.Scan(){
		line := strings.TrimSpace(scanner.Text())

		// skip empty lines
		if line == ""{ continue }

		// convert to upper for easier matching
		upperLine := strings.ToUpper(line)

		if upperLine == "EOF" || strings.TrimSpace(line) == "-1" { // end of file
        break 
    }

		// detect switch of section
		switch {
			case upperLine =="EDGE_WEIGHT_SECTION":
				state = 1
				edgeWeightLineCount = 0
				continue

			case upperLine =="NODE_COORD_SECTION":
				state = 2
				locations = make([]core.Location, dimension)
				coordCount = 0
				continue
			
			case upperLine =="DEMAND_SECTION":
				state = 3
				demands = make([]int, dimension)
				continue

			case upperLine =="DEPOT_SECTION":
				state = 4
				depotIds = make([]int,0)
				continue

		}

		// process according to current state
		switch state{
		case 0: // Headers section
			if err:= parseHeader(line, &name, &dimension, &capacity, &edgeWeightType, &edgeWeightFormat, &nodeCoordType, &comment); err != nil {
				return nil, err
			}

		case 1: // edge weights section (only if EDGE_WEIGHT_TYPE: EXPLICIT)
			if edgeWeightType != "EXPLICIT" {
				return nil, fmt.Errorf("unexpected EDGE_WEIGHT_SECTION for type %s", edgeWeightType)
			}
			
			if distanceMatrix == nil {
				distanceMatrix = initializeDistanceMatrix(dimension)
			}

			if err:= parseEdgeWeightLine(line, edgeWeightFormat, dimension, &edgeWeightLineCount, distanceMatrix); err !=nil{return nil,err}

		case 2: // coordinates section (only if EDGE_WEIGHT_TYPE: EUC_2D)
			if coordCount >= dimension {
				return nil, fmt.Errorf("too many coordinates, expected %d", dimension)
			}

			loc, err := parseCoordinateLine(line, nodeCoordType)
			if err != nil {
				return nil, err
			}
			
			locations[coordCount] = loc
			coordCount++
			
		case 3: // demand section
			if err := parseDemandLine(line, dimension, demands, locations); err != nil {
				return nil, err
			}

		case 4: // depot section
			depotID, err := strconv.Atoi(strings.TrimSpace(line))
			if err != nil {
				return nil, fmt.Errorf("invalid depot ID: %s", line)
			}
			
			if depotID == -1 {
				break // end of depot section
			}

			// normalize to 0-based index
			normalizedID := depotID -1
			if normalizedID <0 || normalizedID >= dimension {
				return nil, fmt.Errorf("depot ID out of range: %d", depotID)
			}
			depotIds = append(depotIds, normalizedID)
		}
	}

	if err := scanner.Err(); err!= nil{ 
		return nil, fmt.Errorf("error leyendo archivo: %w", err)
	}

	// ===== POST-READ VALIDATIONS =====

	// validate dimension
	if dimension == 0 { return nil, fmt.Errorf("dimension no especificada")}

	//validate capacity for CVRP
	if capacity ==0 {
		return nil, fmt.Errorf("capacity no especificada o inválida")
	}

	// validate consistency between distance type and provided data
	if edgeWeightType == "EXPLICIT" {
		if distanceMatrix == nil {
			return nil, fmt.Errorf("EDGE_WEIGHT_TYPE es EXPLICIT pero no hay EDGE_WEIGHT_SECTION")
		}
		// we don't need coordinates if we have explicit matrix
	}else if edgeWeightType == "EUC_2D" {
		// types that require coordinates
		if len(locations) != dimension {
			return nil, fmt.Errorf("faltan coordenadas para tipo %s", edgeWeightType)
		}
	} else{
		return nil, fmt.Errorf("EDGE_WEIGHT_TYPE no soportado: %s", edgeWeightType)
	}

	// validate demands (should be for all nodes except maybe depots)
	if len(demands) >0 {
		if len(demands) != dimension {
			return nil, fmt.Errorf("número de demandas (%d) no coincide con dimensión (%d)", 
			len(demands), dimension)
		}

		// assign demands to locations if not already done
		for i:= range locations {
			if i < len(demands){
				locations[i].Demand = demands[i]
			}
		}
	}

	// validate depots
	if len(depotIds) ==0 {
		// by default, node 0 is depot
		depotIds = []int{0}
	}
	// ensure depots have demand 0
	for _, depotID := range depotIds {
		if depotID < len(locations) && locations[depotID].Demand !=0 {
			return nil, fmt.Errorf("depósito ID %d tiene demanda %d (debe ser 0)", 
			depotID+1, locations[depotID].Demand)
		}
	}

	// ===== CREATE INSTANCE =====
	instance := &core.CVRPInstance{
		Filename:         filename,
		Name:             name,
		Comment:          comment,
		Locations:        locations,
		Capacity:         capacity,
		Dimension:        dimension,
		EdgeWeightType:   edgeWeightType,
		EdgeWeightFormat: edgeWeightFormat,
		NodeCoordType:    nodeCoordType,
		DepotIDs:         depotIds,
	}

	// calculate total demand
	instance.TotalDemand = 0
	for _, loc := range locations {
		instance.TotalDemand += loc.Demand
	}

	// set distance matrix according to type
	if edgeWeightType == "EXPLICIT" {
		// use explicit matrix read from file
		instance.SetExplicitDistanceMatrix(distanceMatrix)
	} else {
		instance.PrecalculateDistanceMatrix()
	}
	return instance, nil
}

// ===== AUXILIARY FUNCTIONS =====

// parseHeader processes a header line and updates the corresponding fields
func parseHeader(line string, name *string, dimension *int, capacity *int, edgeWeightType *string, edgeWeightFormat *string, nodeCoordType *string, comment *string) error{
	
	if !strings.Contains(line, ":") {
		parts := strings.Fields(line)
		if len(parts) >= 2 {
			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(strings.Join(parts[1:], " "))
			return setHeaderValue(key, value, name, dimension, capacity, edgeWeightType, edgeWeightFormat, nodeCoordType, comment)
		}
		return nil // ignore lines without colon
	}

	parts := strings.SplitN(line, ":", 2)
	if len(parts) != 2 {
		return nil
	}

	key := strings.TrimSpace(parts[0])
	value := strings.TrimSpace(parts[1])

	return setHeaderValue(key, value, name, dimension, capacity, edgeWeightType, edgeWeightFormat, nodeCoordType, comment)

}

// setHeaderValue assigns the value to the appropriate variable based on the key
func setHeaderValue(key, value string, name *string, dimension *int, capacity *int, edgeWeightType *string, edgeWeightFormat *string, nodeCoordType *string, comment *string) error{
	
	key = strings.ToUpper(key) // normalize key to upper case

	// set the corresponding variable
	switch key{
		case "NAME":
			*name = value

		case "COMMENT":
			*comment = value

		case "DIMENSION":
			dim, err := strconv.Atoi(value)
			if err != nil {
				return fmt.Errorf("invalid DIMENSION value: %s", value)
			}
			*dimension = dim

		case "CAPACITY":
			if cap, err := strconv.Atoi(value); err == nil && cap > 0 {
				*capacity = cap
			} else {
				return fmt.Errorf("CAPACITY inválida: %s", value)
			}

		case "EDGE_WEIGHT_TYPE":
			*edgeWeightType = strings.ToUpper(value)

		case "EDGE_WEIGHT_FORMAT":
			*edgeWeightFormat = strings.ToUpper(value)
		
		case "NODE_COORD_TYPE":
			*nodeCoordType = strings.ToUpper(value)
	}
	return nil
}

func initializeDistanceMatrix(dimension int) [][]float64 {
	matrix := make([][]float64, dimension)
	for i := range matrix {
		matrix[i] = make([]float64, dimension)
	}
	return matrix
}

func parseEdgeWeightLine(line,format string, dimension int, lineCount *int, matrix [][]float64) error{

	// depending on format, parse accordingly
	parts := strings.Fields(line)
		
	switch format {
		case "LOWER_ROW", "LOWER_DIAG_ROW":
			return parseTriangularMatrix(parts, matrix, false, lineCount)

		case "UPPER_ROW", "UPPER_DIAG_ROW":
			return parseTriangularMatrix(parts, matrix, true, lineCount)

		case "FULL_MATRIX":
			return parseFullMatrix(parts, matrix, lineCount, dimension)
		
		default:
			return fmt.Errorf("EDGE_WEIGHT_FORMAT no soportado: %s", format)
	}
}


// upper = true for UPPER_ROW, false for LOWER_ROW
func parseTriangularMatrix(parts []string, matrix [][]float64, 
	upper bool, lineCount *int) error {
	
	n := len(matrix)
	valuesRead := 0 // values readed in this line
	
	globalIndex := *lineCount
	
	for _, part := range parts {
		value, err := strconv.ParseFloat(part, 64)
		if err != nil {
			return fmt.Errorf("valor no numérico en matriz: %s", part)
		}
		

		var i, j int
		
		if upper {

			i = 0
			remaining := globalIndex
			for i < n-1 {
				elementsInThisRow := n - (i + 1)
				if remaining < elementsInThisRow {
					break
				}
				remaining -= elementsInThisRow
				i++
			}
			
			// j = i + 1 + remaining
			j = i + 1 + remaining
			
			if j >= n {
				return fmt.Errorf("index out of range")
			}
			
		} else {

			i = 1
			remaining := globalIndex
			for i < n {
				elementsInThisRow := i  // i elementos en fila i
				if remaining < elementsInThisRow {
					break
				}
				remaining -= elementsInThisRow
				i++
			}
			
			// j = remaining
			j = remaining
			
			if i >= n || j >= i {
				return fmt.Errorf("index out of range")
			}
		}

		matrix[i][j] = value
		matrix[j][i] = value
		
		globalIndex++
		valuesRead++
	}
	
	*lineCount = globalIndex
	
	return nil
}


func parseFullMatrix(parts []string, matrix [][]float64, lineCount *int, dimension int) error{
	
	n:= len(matrix)
	idx := 0

	for row := *lineCount; row < n && idx < len(parts); row++ {
		for col := 0; col < n && idx < len(parts); col++ {
			value, err := strconv.ParseFloat(parts[idx], 64)
			if err != nil {
				return fmt.Errorf("not numeric value in position (%d,%d): %s", row, col, parts[idx])
			}
			matrix[row][col] = value
			idx++
		}
		*lineCount++
	}
	return nil
}

func parseCoordinateLine(line, coordType string) (core.Location, error){
	
	parts := strings.Fields(line)
	if len(parts) < 3 {
		return core.Location{}, fmt.Errorf("invalid coordinate line: %s", line)
	}
	
	id, err := strconv.Atoi(parts[0])
	if err != nil {
		return core.Location{}, fmt.Errorf("invalid node ID in coordinate line: %s", parts[0])
	}

	x, err := strconv.ParseFloat(parts[1], 64)
	if err != nil {
		return core.Location{}, fmt.Errorf("invalid X coordinate for node %d: %s", id, parts[1])
	}

	y, err := strconv.ParseFloat(parts[2], 64)
	if err != nil {
		return core.Location{}, fmt.Errorf("invalid Y coordinate for node %d: %s", id, parts[2])
	}
	return core.Location{
		ID: id -1, // normalize to 0-based index
		X:  x,
		Y:  y,
	}, nil
}

func parseDemandLine(line string, dimension int, demands []int, locations []core.Location) error{

	parts := strings.Fields(line)
	if len(parts) < 2 {
		return fmt.Errorf("invalid demand line: %s", line)
	}

	id, err := strconv.Atoi(parts[0])
	if err != nil {
		return fmt.Errorf("invalid node ID in demand line: %s", parts[0])
	}

	if id < 1 || id > dimension {
		return fmt.Errorf("node ID %d is out of bounds for dimension %d", id, dimension)
	}

	demand, err := strconv.Atoi(parts[1])
	if err != nil {
		return fmt.Errorf("invalid demand value for node %d: %s", id, parts[1])
	}

	demands[id-1] = demand // adjust to 0-based index

	return nil
}