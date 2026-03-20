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

    print(f"--- Comparando Instancia: {instance} ---")
    
    our_cost = get_cost_from_file(our_sol_path)
    opt_cost = get_cost_from_file(opt_sol_path)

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
