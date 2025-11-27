import json
import math
import sys

# euclidean distance
def distance(a, b):
    dx = a["x"] - b["x"]
    dy = a["y"] - b["y"]
    return math.sqrt(dx * dx + dy * dy)


# read instance from JSON file
def read_instance(filename):
    with open(filename, "r") as f:
        data = json.load(f)

    # validate instance structure
    if "nodes" not in data or "capacity" not in data:
        raise ValueError("El archivo de instancia debe contener 'nodes' y 'capacity'.")

    nodes = {node["id"]: node for node in data["nodes"]}
    capacity = data["capacity"]

    return nodes, capacity


# read solution from JSON file
def read_solution(filename):
    with open(filename, "r") as f:
        data = json.load(f)

    if "routes" not in data or "value" not in data:
        raise ValueError("La solución debe contener 'routes' y 'value'.")

    return data["routes"], data["value"]


# ============ CVRP Verifier  ============
def check_cvrp(nodes, capacity, routes, claimed_value):
    visited = set()
    total_distance = 0.0

    depot = nodes[0]  # node 0 is the depot

    print("=== Verificación de rutas ===")

    for r_idx, route in enumerate(routes):
        print(f"\n→ Ruta {r_idx + 1}: {route}")

        # 1. Check start/end at depot
        if route[0] != 0 or route[-1] != 0:
            print("  ERROR: la ruta no inicia/termina en el depósito (0).")
            return

        # 2. Check capacity
        load = 0
        for node_id in route[1:-1]:
            if node_id not in nodes:
                print(f"  ERROR: nodo {node_id} no existe en la instancia.")
                return
            load += nodes[node_id]["demand"]

        print(f"  Carga usada: {load} / Capacidad: {capacity}")

        if load > capacity:
            print("  ERROR: capacidad excedida.")
            return

        # 3. Calculate route distance
        route_dist = 0.0
        for i in range(1, len(route)):
            a = nodes[route[i - 1]]
            b = nodes[route[i]]
            route_dist += distance(a, b)

        print(f"  Distancia de la ruta: {route_dist:.4f}")

        total_distance += route_dist

        # 4. Check for duplicate visits
        for node_id in route[1:-1]:
            if node_id in visited:
                print(f"  ERROR: nodo {node_id} fue visitado dos veces.")
                return
            visited.add(node_id)

    # 5. Check all customers visited
    expected_customers = set(n for n in nodes.keys() if n != 0)

    if visited != expected_customers:
        print("\nERROR:")
        print("Clientes esperados:", expected_customers)
        print("Clientes visitados:", visited)
        print("Faltan o sobran clientes.")
        return

    # 6. Check total distance
    print("\n=== RESULTADOS ===")
    print(f"Distancia total calculada = {total_distance:.4f}")
    print(f"Distancia declarada en solución = {claimed_value}")

    if abs(total_distance - claimed_value) < 1e-6:
        print("La solución es factible y la distancia coincide.")
    else:
        print("ERROR: la distancia declarada no coincide con la calculada.")



def main():
    if len(sys.argv) != 3:
        print("Uso: python cvrp_verifier.py instancia.json solucion.json")
        return

    instancefile = sys.argv[1]
    solutionfile = sys.argv[2]

    nodes, capacity = read_instance(instancefile)
    routes, claimed_value = read_solution(solutionfile)

    check_cvrp(nodes, capacity, routes, claimed_value)


if __name__ == "__main__":
    main()
