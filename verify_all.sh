#!/bin/bash

INSTANCES_DIR="data/instances"
OUR_SOLUTIONS_DIR="data/our_solutions"
DEFAULT_VERIFIER="internal/verification/verifiers/cvrp_sol_verifier.py"
ALT_VERIFIER="internal/verification/verifiers/cvrp_verifier.py"
REPORT_FILE="verification_report.txt"

if [ -f "$DEFAULT_VERIFIER" ]; then
  PYTHON_SCRIPT="$DEFAULT_VERIFIER"
elif [ -f "$ALT_VERIFIER" ]; then
  PYTHON_SCRIPT="$ALT_VERIFIER"
else
  echo "No se encontro el script de verificacion."
  echo "Busque en:"
  echo "  - $DEFAULT_VERIFIER"
  echo "  - $ALT_VERIFIER"
  exit 1
fi

if [ ! -d "$INSTANCES_DIR" ]; then
  echo "No se encontro el directorio de instancias: $INSTANCES_DIR"
  exit 1
fi

if [ ! -d "$OUR_SOLUTIONS_DIR" ]; then
  echo "No se encontro el directorio de soluciones: $OUR_SOLUTIONS_DIR"
  exit 1
fi

echo "Iniciando verificacion masiva con: $PYTHON_SCRIPT"
echo "Generando reporte en: $REPORT_FILE"

echo "========================================" > "$REPORT_FILE"
echo " REPORTE DE VERIFICACION DE SOLUCIONES" >> "$REPORT_FILE"
echo " Fecha: $(date)" >> "$REPORT_FILE"
echo "========================================" >> "$REPORT_FILE"
echo "" >> "$REPORT_FILE"

total=0
valid=0
invalid=0
missing_instance=0

shopt -s nullglob
solution_files=("$OUR_SOLUTIONS_DIR"/*.sol)

if [ ${#solution_files[@]} -eq 0 ]; then
  echo "No hay archivos .sol en $OUR_SOLUTIONS_DIR"
  exit 1
fi

for sol_file in "${solution_files[@]}"; do
  sol_name=$(basename "$sol_file")
  instance_name="${sol_name%.sol}"
  instance_matches=("$INSTANCES_DIR"/*/"$instance_name.vrp")

  if [ ${#instance_matches[@]} -eq 0 ]; then
    msg="No se encontro instancia para $sol_name (esperado: $instance_name.vrp)"
    echo "[WARN] $msg"
    echo "[WARN] $msg" >> "$REPORT_FILE"
    echo "----------------------------------------" >> "$REPORT_FILE"
    missing_instance=$((missing_instance + 1))
    continue
  fi

  instance_file="${instance_matches[0]}"
  total=$((total + 1))

  echo "========================================"
  echo "Verificando: $sol_name"
  echo "Instancia:   $instance_file"
  echo "========================================"

  output=$(python3 "$PYTHON_SCRIPT" "$instance_file" "$sol_file" 2>&1)
  exit_code=$?

  echo "$output"
  echo "----------------------------------------"

  {
    echo "========================================"
    echo "SOLUCION: $sol_file"
    echo "INSTANCIA: $instance_file"
    echo "========================================"
    echo "$output"
    echo "----------------------------------------"
  } >> "$REPORT_FILE"

  if [ $exit_code -eq 0 ] && [[ "$output" == *"SUCCESS: Solution is VALID."* ]]; then
    valid=$((valid + 1))
  else
    invalid=$((invalid + 1))
  fi
done

echo "" | tee -a "$REPORT_FILE"
echo "========================================" | tee -a "$REPORT_FILE"
echo " RESUMEN FINAL" | tee -a "$REPORT_FILE"
echo "========================================" | tee -a "$REPORT_FILE"
echo "Soluciones verificadas: $total" | tee -a "$REPORT_FILE"
echo "Validas: $valid" | tee -a "$REPORT_FILE"
echo "Invalidas: $invalid" | tee -a "$REPORT_FILE"
echo "Sin instancia asociada: $missing_instance" | tee -a "$REPORT_FILE"
echo "========================================" | tee -a "$REPORT_FILE"

echo ""
echo "Proceso terminado. Revisa el detalle en: $REPORT_FILE"
