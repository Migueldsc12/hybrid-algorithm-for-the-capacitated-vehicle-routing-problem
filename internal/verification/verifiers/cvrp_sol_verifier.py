import sys
import math
import re

def parse_vrp(filename):
    with open(filename, 'r') as f:
        lines = f.readlines()
    
    capacity = 0
    dimension = 0
    edge_weight_type = 'EUC_2D'
    edge_weight_format = ''
    coords = {}
    demands = {}
    dist_matrix = None
    
    section = None
    edge_weight_line_count = 0
    for line in lines:
        line = line.strip()
        if not line:
            continue
        
        upper = line.upper()
        if ':' in line and section is None:
            parts = line.split(':', 1)
            key = parts[0].strip().upper()
            value = parts[1].strip()
            if key == 'CAPACITY':
                capacity = int(value)
            elif key == 'DIMENSION':
                dimension = int(value)
            elif key == 'EDGE_WEIGHT_TYPE':
                edge_weight_type = value.upper()
            elif key == 'EDGE_WEIGHT_FORMAT':
                edge_weight_format = value.upper()
        elif upper == 'NODE_COORD_SECTION':
            section = 'COORD'
            continue
        elif upper == 'DEMAND_SECTION':
            section = 'DEMAND'
            continue
        elif upper == 'EDGE_WEIGHT_SECTION':
            section = 'EDGE_WEIGHT'
            edge_weight_line_count = 0
            if dimension > 0:
                dist_matrix = [[0.0] * dimension for _ in range(dimension)]
            continue
        elif upper == 'DEPOT_SECTION' or upper == 'EOF' or line == '-1':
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
        elif section == 'EDGE_WEIGHT' and dist_matrix is not None:
            parts = line.split()
            _parse_edge_weight_line(parts, edge_weight_format, dimension, dist_matrix, edge_weight_line_count)
            edge_weight_line_count += len(parts)
                
    return capacity, dimension, coords, demands, edge_weight_type, dist_matrix

def _parse_edge_weight_line(parts, fmt, n, matrix, line_count_start):
    global_index = line_count_start
    for part in parts:
        try:
            value = float(part)
        except ValueError:
            continue
        i, j = _triangular_index(fmt, n, global_index)
        if i is not None and j is not None:
            matrix[i][j] = value
            matrix[j][i] = value
        global_index += 1

def _triangular_index(fmt, n, global_index):
    if fmt in ('LOWER_ROW', 'LOWER_DIAG_ROW'):
        i = 1
        remaining = global_index
        while i < n:
            elements_in_row = i
            if remaining < elements_in_row:
                break
            remaining -= elements_in_row
            i += 1
        j = remaining
        if i >= n or j >= i:
            return None, None
        return i, j
    if fmt in ('UPPER_ROW', 'UPPER_DIAG_ROW'):
        i = 0
        remaining = global_index
        while i < n - 1:
            elements_in_row = n - (i + 1)
            if remaining < elements_in_row:
                break
            remaining -= elements_in_row
            i += 1
        j = i + 1 + remaining
        if j >= n:
            return None, None
        return i, j
    if fmt == 'FULL_MATRIX':
        row = global_index // n
        col = global_index % n
        if row < n and col < n:
            return row, col
        return None, None
    return None, None

def parse_sol(filename):
    with open(filename, 'r') as f:
        lines = f.readlines()
        
    routes = []
    reported_cost = 0
    
    route_pattern = re.compile(r'Route #\d+: (.+)')
    cost_pattern = re.compile(r'Cost (\d+(?:\.\d+)?)')
    
    for line in lines:
        line = line.strip()
        if not line:
            continue
        
        route_match = route_pattern.match(line)
        if route_match:
            node_str = route_match.group(1).strip()
            if node_str:
                node_ids = [int(x) for x in node_str.split()]
                routes.append(node_ids)
            else:
                routes.append([])
            continue
            
        cost_match = cost_pattern.match(line)
        if cost_match:
            reported_cost = float(cost_match.group(1))
            
    return routes, reported_cost

def calculate_distance(c1, c2, dist_matrix=None):
    if dist_matrix is not None:
        # VRP node IDs are 1-based; matrix is 0-based
        i, j = c1 - 1, c2 - 1
        n = len(dist_matrix)
        if 0 <= i < n and 0 <= j < n and dist_matrix[i][j] > 0:
            return dist_matrix[i][j]
        if 0 <= i < n and 0 <= j < n:
            return dist_matrix[i][j]
    return math.sqrt((c1[0]-c2[0])**2 + (c1[1]-c2[1])**2)

def node_distance(from_id, to_id, coords, dist_matrix):
    if dist_matrix is not None:
        i, j = from_id - 1, to_id - 1
        n = len(dist_matrix)
        if 0 <= i < n and 0 <= j < n:
            return dist_matrix[i][j]
    if from_id in coords and to_id in coords:
        c1, c2 = coords[from_id], coords[to_id]
        return math.sqrt((c1[0]-c2[0])**2 + (c1[1]-c2[1])**2)
    return 0.0

def verify(vrp_file, sol_file):
    print(f"VERIFYING SOLUTION")
    print(f"Instance: {vrp_file}")
    print(f"Solution: {sol_file}")
    print("-" * 40)

    try:
        capacity, dimension, coords, demands, edge_weight_type, dist_matrix = parse_vrp(vrp_file)
        routes, reported_cost = parse_sol(sol_file)
    except Exception as e:
        print(f"ERROR parsing files: {e}")
        return

    use_matrix = edge_weight_type == 'EXPLICIT' and dist_matrix is not None
    depot_id = 1
    
    errors = []
    
    all_clients_in_sol = []
    for route in routes:
        all_clients_in_sol.extend(route)
        
    client_counts = {}
    for client in all_clients_in_sol:
        client_counts[client] = client_counts.get(client, 0) + 1
        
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
        
    total_calculated_cost = 0
    capacity_errors = 0
    
    for i, route in enumerate(routes):
        route_demand = sum(demands.get(c, 0) for c in route)
        if route_demand > capacity:
            capacity_errors += 1
            if capacity_errors <= 5:
                errors.append(f"Route #{i+1} exceeds capacity: {route_demand} > {capacity}")
            
        prev_node = depot_id
        route_dist = 0
        for current_node in route:
            if not use_matrix and current_node not in coords:
                errors.append(f"Node {current_node} not found in coordinates")
                continue
            route_dist += node_distance(prev_node, current_node, coords, dist_matrix if use_matrix else None)
            prev_node = current_node
        route_dist += node_distance(prev_node, depot_id, coords, dist_matrix if use_matrix else None)
        total_calculated_cost += route_dist
        
    if capacity_errors > 5:
        errors.append(f"... and {capacity_errors - 5} more capacity errors")

    print(f"Reported Cost:   {reported_cost}")
    print(f"Calculated Cost: {total_calculated_cost:.2f}")
    if use_matrix:
        print(f"Distance metric: EXPLICIT matrix ({edge_weight_type})")
    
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
