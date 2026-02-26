import sys
import math
import re

def parse_vrp(filename):
    with open(filename, 'r') as f:
        lines = f.readlines()
    
    capacity = 0
    dimension = 0
    coords = {}
    demands = {}
    
    section = None
    for line in lines:
        line = line.strip()
        if not line: continue
        
        if ':' in line and section is None:
            parts = line.split(':', 1)
            key = parts[0].strip().upper()
            value = parts[1].strip()
            if key == 'CAPACITY':
                capacity = int(value)
            elif key == 'DIMENSION':
                dimension = int(value)
        elif line.upper() == 'NODE_COORD_SECTION':
            section = 'COORD'
            continue
        elif line.upper() == 'DEMAND_SECTION':
            section = 'DEMAND'
            continue
        elif line.upper() == 'DEPOT_SECTION' or line.upper() == 'EOF' or line == '-1':
            section = None
            continue
            
        if section == 'COORD':
            parts = line.split()
            if len(parts) >= 3:
                try:
                    node_id = int(parts[0])
                    x = float(parts[1])
                    y = float(parts[2])
                    coords[node_id] = (x, y)
                except ValueError:
                    continue
        elif section == 'DEMAND':
            parts = line.split()
            if len(parts) >= 2:
                try:
                    node_id = int(parts[0])
                    demand = int(parts[1])
                    demands[node_id] = demand
                except ValueError:
                    continue
                
    return capacity, dimension, coords, demands

def parse_sol(filename):
    with open(filename, 'r') as f:
        lines = f.readlines()
        
    routes = []
    reported_cost = 0
    
    route_pattern = re.compile(r'Route #\d+: (.+)')
    cost_pattern = re.compile(r'Cost (\d+)')
    
    for line in lines:
        line = line.strip()
        if not line: continue
        
        route_match = route_pattern.match(line)
        if route_match:
            node_ids = [int(x) for x in route_match.group(1).split()]
            routes.append(node_ids)
            continue
            
        cost_match = cost_pattern.match(line)
        if cost_match:
            reported_cost = float(cost_match.group(1))
            
    return routes, reported_cost

def calculate_distance(c1, c2):
    return math.sqrt((c1[0]-c2[0])**2 + (c1[1]-c2[1])**2)

def verify(vrp_file, sol_file):
    print(f"VERIFYING SOLUTION")
    print(f"Instance: {vrp_file}")
    print(f"Solution: {sol_file}")
    print("-" * 40)

    try:
        capacity, dimension, coords, demands = parse_vrp(vrp_file)
        routes, reported_cost = parse_sol(sol_file)
    except Exception as e:
        print(f"ERROR parsing files: {e}")
        return

    depot_id = 1 # Assuming node 1 is always the depot
    
    errors = []
    
    # 1. Check all clients are visited exactly once
    all_clients_in_sol = []
    for route in routes:
        all_clients_in_sol.extend(route)
        
    client_counts = {}
    for client in all_clients_in_sol:
        client_counts[client] = client_counts.get(client, 0) + 1
        
    # Standard CVRP: clients are 2 to DIMENSION
    expected_clients = set(range(2, dimension + 1))
    actual_clients = set(all_clients_in_sol)
    
    missing = expected_clients - actual_clients
    if missing:
        errors.append(f"Missing clients: {len(missing)} nodes (e.g., {list(missing)[:5]})")
        
    extra = actual_clients - expected_clients
    if extra:
        errors.append(f"Extra/Invalid clients: {len(extra)} nodes (e.g., {list(extra)[:5]})")
        
    duplicates = [c for c, count in client_counts.items() if count > 1]
    if duplicates:
        errors.append(f"Duplicate clients: {len(duplicates)} nodes (e.g., {duplicates[:5]})")
        
    # 2. Check capacity and distance
    total_calculated_cost = 0
    total_routes = len(routes)
    capacity_errors = 0
    
    for i, route in enumerate(routes):
        # Capacity
        route_demand = sum(demands.get(c, 0) for c in route)
        if route_demand > capacity:
            capacity_errors += 1
            if capacity_errors <= 5:
                errors.append(f"Route #{i+1} exceeds capacity: {route_demand} > {capacity}")
            
        # Distance (Depot -> C1 -> C2 -> ... -> Cn -> Depot)
        prev_node = depot_id
        route_dist = 0
        for current_node in route:
            if current_node not in coords:
                errors.append(f"Node {current_node} not found in coordinates")
                continue
            route_dist += calculate_distance(coords[prev_node], coords[current_node])
            prev_node = current_node
        route_dist += calculate_distance(coords[prev_node], coords[depot_id]) # Back to depot
        total_calculated_cost += route_dist
        
    if capacity_errors > 5:
        errors.append(f"... and {capacity_errors - 5} more capacity errors")

    # 3. Summary output
    print(f"Reported Cost:   {reported_cost}")
    print(f"Calculated Cost: {total_calculated_cost:.2f}")
    
    cost_diff = abs(total_calculated_cost - reported_cost)
    if cost_diff > 1.0:
        print(f"WARNING: Cost mismatch! Difference: {cost_diff:.2f}")
    
    print("-" * 40)
    if not errors:
        print("✅ SUCCESS: Solution is VALID.")
    else:
        print("❌ FAILED: Solution is INVALID.")
        for err in errors:
            print(f"  - {err}")

if __name__ == "__main__":
    if len(sys.argv) < 3:
        print("Usage: python cvrp_sol_verifier.py <instance.vrp> <solution.sol>")
        sys.exit(1)
    verify(sys.argv[1], sys.argv[2])
