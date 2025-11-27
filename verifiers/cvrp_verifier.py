import json, math, sys
from collections import Counter

def distance(l1, l2):
    dx = l1["X"] - l2["X"]
    dy = l1["Y"] - l2["Y"]
    return math.sqrt(dx*dx + dy*dy)

def total_distance(route, locations):
    if len(route) <= 1:
        return 0.0
    dist = 0.0
    for i in range(len(route)-1):
        from_id = route[i]
        to_id = route[i+1]
        dist += distance(locations[from_id], locations[to_id])
    return dist

## Lecturas de JSON
def read_instance(filename):
    with open(filename, "r") as f:
        data = json.load(f)
    return data["capacity"], data["nodes"]

def read_solution(filename):
    with open(filename, "r") as f:
        data = json.load(f)
    return data["routes"], data["value"], data["nodes"]

## Chequeo soluciones
def check_solution(instance_nodes, solution_nodes, routes, value, capacity):
    # Verifica que todos los nodos estén presentes
    instance_ids = sorted([n["ID"] for n in instance_nodes])
    solution_ids = sorted([n["ID"] for n in solution_nodes])
    if instance_ids != solution_ids:
        print("Error: nodos en la solución no coinciden con los de la instancia")
        missing = set(instance_ids) - set(solution_ids)
        extra = set(solution_ids) - set(instance_ids)
        if missing:
            print("Nodos faltantes:", missing)
        if extra:
            print("Nodos extra:", extra)
        return

    #  Verifica que no haya nodos repetidos en las rutas
    all_nodes_in_routes = [node_id for route in routes for node_id in route]
    counts = Counter(all_nodes_in_routes)
    duplicates = [node for node, count in counts.items() if count > 1 and node != 0]  # depot puede repetirse
    if duplicates:
        print("Error: nodos repetidos en rutas:", duplicates)

    total_dist = 0.0
    for route in routes:
        total_dist += total_distance(route, solution_nodes)

    total_dist = round(total_dist, 2)
    print("Distancia total declarada:", value)
    print("Distancia total calculada:", total_dist)
    
    if math.isclose(total_dist, value, abs_tol=1e-2):
        print("Distancia correcta")
    else:
        print("Distancia incorrecta")

    # Verifica capacidad de cada ruta
    for idx, route in enumerate(routes):
        load = 0
        for node_id in route:
            load += solution_nodes[node_id]["Demand"]
        if load > capacity:
            print(f"Ruta {idx} excede capacidad: {load} > {capacity}")
        else:
            print(f"Ruta {idx} dentro de capacidad: {load} <= {capacity}")


if __name__ == "__main__":
    if len(sys.argv) < 3:
        print("Uso: python cvrp_verifier.py instance.json solution.json")
        sys.exit(1)

    instance_file = sys.argv[1]
    solution_file = sys.argv[2]

    capacity, instance_nodes = read_instance(instance_file)
    routes, value, solution_nodes = read_solution(solution_file)
    check_solution(instance_nodes, solution_nodes, routes, value, capacity)
