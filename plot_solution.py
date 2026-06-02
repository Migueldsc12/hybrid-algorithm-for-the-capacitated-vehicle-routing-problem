import matplotlib.pyplot as plt
import argparse
import os

def parse_vrp(file_path):
    """
    Parse the VRP file to extract node coordinates and depot.
    """
    coordinates = {}
    depot = None
    with open(file_path, 'r') as f:
        lines = f.readlines()
    
    in_coord_section = False
    in_depot_section = False
    for line in lines:
        line = line.strip()
        if line.startswith('NODE_COORD_SECTION'):
            in_coord_section = True
            in_depot_section = False
            continue
        elif line.startswith('DEPOT_SECTION'):
            in_depot_section = True
            in_coord_section = False
            continue
        elif line.startswith('DEMAND_SECTION') or line.startswith('EOF'):
            break
        if in_coord_section:
            parts = line.split()
            if len(parts) == 3:
                node_id = int(parts[0])
                x = float(parts[1])
                y = float(parts[2])
                coordinates[node_id] = (x, y)
        if in_depot_section:
            if line.isdigit():
                depot = int(line)
                break  # Assuming single depot
    return coordinates, depot

def parse_sol(file_path):
    """
    Parse the solution file to extract routes.
    """
    routes = []
    with open(file_path, 'r') as f:
        for line in f:
            line = line.strip()
            if line.startswith('Route'):
                # Extract the route numbers
                route_str = line.split(':')[1].strip()
                nodes = [int(n) for n in route_str.split()]
                routes.append(nodes)
    return routes

def plot_solution(vrp_path, sol_path, output_path=None, show=True):
    """
    Plot the VRP solution.
    """
    coordinates, depot = parse_vrp(vrp_path)
    routes = parse_sol(sol_path)
    
    if not coordinates:
        print("No coordinates found in VRP file.")
        return
    
    # Depot is node 1
    depot = 1
    depot_x, depot_y = coordinates[depot]
    
    # Plot depot in red
    plt.scatter(depot_x, depot_y, color='red', s=30, label='Depot', zorder=5)
    
    # Use a colormap for routes
    cmap = plt.get_cmap('tab20')
    
    for i, route in enumerate(routes):
        color = cmap(i % 20)  # Cycle through colors
        
        # Map solution IDs to VRP IDs: sol_id + 1 = vrp_id
        real_nodes = [node + 1 for node in route]
        
        # Plot nodes in the route (all are clients)
        for node in real_nodes:
            if node in coordinates:
                plt.scatter(coordinates[node][0], coordinates[node][1], color=color, s=20, zorder=4)
        
        # Plot edges between consecutive nodes
        if len(real_nodes) > 1:
            x_coords = [coordinates[node][0] for node in real_nodes if node in coordinates]
            y_coords = [coordinates[node][1] for node in real_nodes if node in coordinates]
            plt.plot(x_coords, y_coords, color=color, linewidth=1, alpha=0.7)
    
    plt.xlabel('X Coordinate')
    plt.ylabel('Y Coordinate')
    plt.title('VRP Solution Visualization')
    plt.legend()
    plt.grid(False)
    plt.axis('equal')
    
    if output_path:
        output_dir = os.path.dirname(output_path)
        if output_dir and not os.path.exists(output_dir):
            os.makedirs(output_dir, exist_ok=True)
        plt.savefig(output_path, dpi=200, bbox_inches='tight')
        print(f"Saved plot: {output_path}")
    if show:
        plt.show()
    plt.close()

if __name__ == "__main__":
    parser = argparse.ArgumentParser(description='Plot VRP solution.')
    parser.add_argument('vrp_file', help='Path to the VRP instance file')
    parser.add_argument('sol_file', help='Path to the solution file')
    parser.add_argument('--output', help='If provided, save the plot to this file')
    parser.add_argument('--no-show', action='store_true', help='Do not display the plot interactively')
    
    args = parser.parse_args()
    
    if not os.path.exists(args.vrp_file):
        print(f"VRP file {args.vrp_file} does not exist.")
        exit(1)
    
    if not os.path.exists(args.sol_file):
        print(f"Solution file {args.sol_file} does not exist.")
        exit(1)
    
    plot_solution(args.vrp_file, args.sol_file, output_path=args.output, show=not args.no_show)
