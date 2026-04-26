import sys
import os
import re

def get_cost_from_file(filepath):
    """Extrae el valor del costo de un archivo .sol"""
    if not os.path.exists(filepath):
        return None
    
    try:
        with open(filepath, 'r') as f:
            content = f.read()
            # Buscar la línea que dice "Cost X" (puede ser float o int)
            match = re.search(r'Cost\s+([\d\.]+)', content)
            if match:
                return float(match.group(1))
    except Exception as e:
        print(f"Error leyendo {filepath}: {e}")
    
    return None


def get_dimension_from_instance(filepath):
    """Extrae DIMENSION de un archivo .vrp."""
    if not os.path.exists(filepath):
        return None

    try:
        with open(filepath, 'r', encoding='utf-8') as f:
            for raw_line in f:
                line = raw_line.strip()
                match = re.match(r'^DIMENSION\s*:\s*(\d+)\s*$', line, re.IGNORECASE)
                if match:
                    return int(match.group(1))
    except Exception as e:
        print(f"Error leyendo {filepath}: {e}")

    return None


def get_timings_from_solution(filepath):
    """
    Extrae tiempos de etapas desde el .sol.
    Formato esperado:
      # Time Population Seconds: 1.234567
      # Time Scatter Seconds: 2.345678
      # Time Golden Seconds: 3.456789
      # Time 3Opt Seconds: 0.765432
      # Time Prolog Seconds: 4.321098
    """
    timings = {
        "Population": None,
        "Scatter": None,
        "Golden": None,
        "3Opt": None,
        "Prolog": None,
    }

    if not os.path.exists(filepath):
        return timings

    pattern = re.compile(
        r"^#\s*Time\s+(Population|Scatter|Golden|3Opt|Prolog)\s+Seconds:\s*([0-9]+(?:\.[0-9]+)?)\s*$"
    )

    try:
        with open(filepath, 'r', encoding='utf-8') as f:
            for raw_line in f:
                line = raw_line.strip()
                match = pattern.match(line)
                if match:
                    timings[match.group(1)] = float(match.group(2))
    except Exception as e:
        print(f"Error leyendo tiempos desde {filepath}: {e}")

    return timings


def get_stage_costs_from_solution(filepath):
    """
    Extrae costos resultado por etapa desde el .sol.
    Formato esperado:
      # Stage Population Cost: 123.456
      # Stage Scatter Cost: 120.111
      # Stage Golden Cost: 118.222
      # Stage 3Opt Cost: 117.999
      # Stage Prolog Cost: 117.500
    """
    stage_costs = {
        "Population": None,
        "Scatter": None,
        "Golden": None,
        "3Opt": None,
        "Prolog": None,
    }

    if not os.path.exists(filepath):
        return stage_costs

    pattern = re.compile(
        r"^#\s*Stage\s+(Population|Scatter|Golden|3Opt|Prolog)\s+Cost:\s*([0-9]+(?:\.[0-9]+)?)\s*$"
    )

    try:
        with open(filepath, 'r', encoding='utf-8') as f:
            for raw_line in f:
                line = raw_line.strip()
                match = pattern.match(line)
                if match:
                    stage_costs[match.group(1)] = float(match.group(2))
    except Exception as e:
        print(f"Error leyendo costos por etapa desde {filepath}: {e}")

    return stage_costs

def main():
    if len(sys.argv) < 3:
        print("Uso: python3 compare_solutions.py <carpeta_optima> <nombre_instancia>")
        print("Ejemplo: python3 compare_solutions.py Golden Leuven1")
        sys.exit(1)

    opt_folder = sys.argv[1]
    instance = sys.argv[2].replace('.vrp', '').replace('.sol', '')
    
    # Rutas de los archivos
    our_sol_path = os.path.join("data", "our_solutions", f"{instance}.sol")
    opt_sol_path = os.path.join("data", "optimal_solutions", opt_folder, f"{instance}.sol")
    instance_path = os.path.join("data", "instances", opt_folder, f"{instance}.vrp")

    print(f"--- Comparando Instancia: {instance} ---")
    
    our_cost = get_cost_from_file(our_sol_path)
    opt_cost = get_cost_from_file(opt_sol_path)
    dimension = get_dimension_from_instance(instance_path)
    timings = get_timings_from_solution(our_sol_path)
    stage_costs = get_stage_costs_from_solution(our_sol_path)

    if our_cost is None:
        print(f"❌ No se encontró la solución propia en: {our_sol_path}")
        sys.exit(1)
    
    if opt_cost is None:
        print(f"⚠️ No se encontró la solución óptima en: {opt_sol_path}")
        print(f"Costo Actual: {our_cost:,.2f}")
        sys.exit(1)

    # Cálculo de desviación (Gap)
    gap = ((our_cost - opt_cost) / opt_cost) * 100

    print(f"Costo Óptimo:   {opt_cost:,.2f}")
    print(f"Costo Actual:   {our_cost:,.2f}")
    print(f"Gap (Desvío):   {gap:.4f}%")
    if dimension is not None:
        print(f"Nodos:          {dimension}")
    else:
        print("Nodos:          N/D")
    print(
        "Tiempo Población: "
        + (f"{timings['Population']:.6f}s" if timings["Population"] is not None else "N/D")
    )
    print(
        "Tiempo Scatter:   "
        + (f"{timings['Scatter']:.6f}s" if timings["Scatter"] is not None else "N/D")
    )
    print(
        "Tiempo Golden:    "
        + (f"{timings['Golden']:.6f}s" if timings["Golden"] is not None else "N/D")
    )
    print(
        "Tiempo Prolog:    "
        + (f"{timings['Prolog']:.6f}s" if timings["Prolog"] is not None else "N/D")
    )
    print(
        "Tiempo 3-opt:     "
        + (f"{timings['3Opt']:.6f}s" if timings["3Opt"] is not None else "N/D")
    )
    print(
        "Resultado Población: "
        + (f"{stage_costs['Population']:,.2f}" if stage_costs["Population"] is not None else "N/D")
    )
    print(
        "Resultado Scatter:   "
        + (f"{stage_costs['Scatter']:,.2f}" if stage_costs["Scatter"] is not None else "N/D")
    )
    print(
        "Resultado Golden:    "
        + (f"{stage_costs['Golden']:,.2f}" if stage_costs["Golden"] is not None else "N/D")
    )
    print(
        "Resultado Prolog:    "
        + (f"{stage_costs['Prolog']:,.2f}" if stage_costs["Prolog"] is not None else "N/D")
    )
    print(
        "Resultado 3-opt:     "
        + (f"{stage_costs['3Opt']:,.2f}" if stage_costs["3Opt"] is not None else "N/D")
    )

    def pct_improvement(prev_value, next_value):
        if prev_value is None or next_value is None or prev_value <= 0:
            return None
        return ((prev_value - next_value) / prev_value) * 100.0

    imp_pop_scatter = pct_improvement(stage_costs["Population"], stage_costs["Scatter"])
    imp_scatter_golden = pct_improvement(stage_costs["Scatter"], stage_costs["Golden"])
    imp_golden_prolog = pct_improvement(stage_costs["Golden"], stage_costs["Prolog"])
    imp_prolog_3opt = pct_improvement(stage_costs["Prolog"], stage_costs["3Opt"])
    imp_total = pct_improvement(stage_costs["Population"], stage_costs["3Opt"])

    print(
        "Mejora Población→Scatter: "
        + (f"{imp_pop_scatter:.4f}%" if imp_pop_scatter is not None else "N/D")
    )
    print(
        "Mejora Scatter→Golden:   "
        + (f"{imp_scatter_golden:.4f}%" if imp_scatter_golden is not None else "N/D")
    )
    print(
        "Mejora Golden→Prolog:    "
        + (f"{imp_golden_prolog:.4f}%" if imp_golden_prolog is not None else "N/D")
    )
    print(
        "Mejora Prolog→3-opt:     "
        + (f"{imp_prolog_3opt:.4f}%" if imp_prolog_3opt is not None else "N/D")
    )
    print(
        "Mejora Total (Población→3-opt): "
        + (f"{imp_total:.4f}%" if imp_total is not None else "N/D")
    )

    if gap <= 0:
        print("🏆 ¡Increíble! Has alcanzado o mejorado la solución óptima.")
    elif gap < 5:
        print("✅ Excelente resultado (Gap < 5%)")
    elif gap < 10:
        print("🟡 Buen resultado, pero hay margen de mejora (Gap < 10%)")
    else:
        print("🔴 El Gap es alto (> 10%), se recomienda revisar el algoritmo.")

if __name__ == "__main__":
    main()
