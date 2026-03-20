#!/bin/bash

# Directorios de interés
INSTANCES_DIR="data/instances"
OUR_SOLUTIONS_DIR="data/our_solutions"
PYTHON_SCRIPT="internal/verification/verifiers/compare_solutions.py"
REPORT_FILE="comparisons_report.txt"

if [ ! -d "$OUR_SOLUTIONS_DIR" ]; then
  echo "No se encontró el directorio de soluciones generadas ($OUR_SOLUTIONS_DIR)."
  echo "Asegúrate de haber ejecutado el algoritmo primero con run_all.sh."
  exit 1
fi

echo "Iniciando comparador... Generando archivo de reporte: $REPORT_FILE"

# Iniciar archivo de reporte
echo "========================================" > "$REPORT_FILE"
echo " REPORTE DE COMPARACIÓN DE SOLUCIONES" >> "$REPORT_FILE"
echo " Fecha: $(date)" >> "$REPORT_FILE"
echo "========================================" >> "$REPORT_FILE"
echo "" >> "$REPORT_FILE"

total_global_comparisons=0
total_global_gap=0

for dir in "$INSTANCES_DIR"/*/; do
  # Remover el último slash y obtener el nombre de la carpeta
  dir=${dir%/}
  dirname=$(basename "$dir")
  
  # Omitir AGS y DIMACS al igual que con la ejecución
  if [ "$dirname" = "AGS" ] || [ "$dirname" = "DIMACS" ]; then
    continue
  fi

  echo "========================================" | tee -a "$REPORT_FILE"
  echo "Carpeta: $dirname" | tee -a "$REPORT_FILE"
  echo "========================================" | tee -a "$REPORT_FILE"

  folder_comparisons=0
  folder_gap_sum=0

  for filepath in "$dir"/*; do
    if [ -f "$filepath" ]; then
      filename=$(basename "$filepath")
      instance_name="${filename%.vrp}"
      
      # Si tenemos una solución nuestra para esta instancia en específico, la comparamos
      if [ -f "$OUR_SOLUTIONS_DIR/${instance_name}.sol" ]; then
         output=$(python3 "$PYTHON_SCRIPT" "$dirname" "$instance_name")
         
         # Guardar salida completa en el archivo
         echo "$output" >> "$REPORT_FILE"
         echo "----------------------------------------" >> "$REPORT_FILE"

         # Imprimir a la terminal
         echo "$output"
         echo "----------------------------------------"
         
         # Extraer GAP. Asume que la línea tiene el formato: "Gap (Desvío):   X.XXXX%"
         gap=$(echo "$output" | grep "Gap (Desvío)" | awk '{print $3}' | tr -d '%')
         
         if [[ ! -z "$gap" ]]; then
           # Sumar gap usando awk (permite manejar decimales en bash)
           folder_gap_sum=$(awk "BEGIN {print $folder_gap_sum + $gap; exit}")
           folder_comparisons=$((folder_comparisons + 1))
           
           total_global_gap=$(awk "BEGIN {print $total_global_gap + $gap; exit}")
           total_global_comparisons=$((total_global_comparisons + 1))
         fi
      fi
    fi
  done
  
  # Imprimir y guardar el promedio de la carpeta
  if [ $folder_comparisons -gt 0 ]; then
    folder_avg_gap=$(awk "BEGIN {printf \"%.4f\", $folder_gap_sum / $folder_comparisons; exit}")
    summary_msg=">> Resumen Carpeta $dirname: $folder_comparisons instancias | Gap Promedio = $folder_avg_gap%"
    echo -e "\n$summary_msg\n" | tee -a "$REPORT_FILE"
  else
    echo -e "\n>> Resumen Carpeta $dirname: No se encontraron soluciones.\n" | tee -a "$REPORT_FILE"
  fi
done

echo "========================================" | tee -a "$REPORT_FILE"
echo " RESUMEN GLOBAL" | tee -a "$REPORT_FILE"
echo "========================================" | tee -a "$REPORT_FILE"
echo "Total de comparaciones realizadas: $total_global_comparisons" | tee -a "$REPORT_FILE"

if [ $total_global_comparisons -gt 0 ]; then
  global_avg_gap=$(awk "BEGIN {printf \"%.4f\", $total_global_gap / $total_global_comparisons; exit}")
  echo "Gap Promedio Global: $global_avg_gap%" | tee -a "$REPORT_FILE"
fi

echo "========================================" | tee -a "$REPORT_FILE"

echo -e "\n¡Completado! El reporte completo con todos los Gaps se ha guardado en: $REPORT_FILE"
