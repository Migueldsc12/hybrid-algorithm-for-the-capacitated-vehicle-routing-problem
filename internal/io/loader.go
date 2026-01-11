package io

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"github.com/Migueldsc12/Tesis/internal/core"
)

func LoadTSPLIB(filename string) ([]core.Location, int,error){
	file, err := os.Open(filename)

	if(err != nil){ return nil, 0, err }

	defer file.Close()

	scanner := bufio.NewScanner(file)

	var dimension, capacity int
	var locations []core.Location
	var demands []int

	//states: 0=headers, 1=coordinates, 2=demands, 3=deposit
	state := 0
	node_count := 0

	for scanner.Scan(){
		line := strings.TrimSpace(scanner.Text())

		// skip empty lines
		if line == ""{ continue }

		// detect switch of section
		if line == "NODE_COORD_SECTION" {
			state = 1
			locations = make([]core.Location, dimension)
			continue
			
		}

		if line == "DEMAND_SECTION" {
			state = 2
			demands = make([]int, dimension)
			node_count = 0
			continue
			
		}

		if line == "EOF" || line =="-1" { break }

		// process according to current state
		switch state{

		case 0: 
			parseHeader(line, &dimension, &capacity)

		case 1:
			if node_count >= dimension{
				return nil, 0, fmt.Errorf("demasiadas coordenadas, esperaba %d", dimension)
			}

			parts := strings.Fields(line)

			if len(parts) < 3{ continue }

			id, _ :=strconv.Atoi(parts[0])
			x, _ := strconv.ParseFloat(parts[1], 64)
			y, _ := strconv.ParseFloat(parts[2], 64)

			locations[node_count] = core.Location{
				ID: id-1, // starts in node 0
				X: x,
				Y: y,
			}
			node_count ++

		case 2: //demands
			parts := strings.Fields(line)

			if len(line) < 2 { continue }

			id, _ := strconv.Atoi(parts[0])
			demand, _ := strconv.Atoi(parts[1])
            
      if id-1  < len(demands) { demands[id-1] = demand }

			// assign demand to the corresponding location
			if id-1 < len(locations) { locations[id-1].Demand = demand }

		case 3:
			continue

		}
	}

	if err := scanner.Err(); err!= nil{ return nil,0, err }

	if dimension ==0 { return nil, 0, fmt.Errorf("dimension no especificada")}

	if len(locations) != dimension {
		return nil, 0, fmt.Errorf("número de ubicaciones (%d) no coincide con dimensión (%d)", 
    	len(locations), dimension)
  }

	return locations, capacity, nil
	
}

// parseHeader processes a header line
func parseHeader(line string, dimension, capacity *int){
	// basic validaton
	if !strings.Contains(line, ":"){ return }

	parts := strings.SplitN(line , ";", 2)
	key := strings.TrimSpace(parts[0])
	value := strings.TrimSpace(parts[1])

	switch key {
	case "DIMENSION":
		if dim, err:= strconv.Atoi(value); err == nil{
			*dimension = dim
		}
	case "CAPACITY":
		if cap,err := strconv.Atoi(value); err == nil {
			*capacity = cap
		} 
	}

}
