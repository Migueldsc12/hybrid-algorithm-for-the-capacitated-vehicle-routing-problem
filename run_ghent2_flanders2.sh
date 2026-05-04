#!/bin/bash

# Igual que run_all.sh, pero solo Ghent2 y Flanders2 (AGS).

TARGET_DIR="data/instances"
AGS_DIR="$TARGET_DIR/AGS"

if [ ! -d "$AGS_DIR" ]; then
  echo "El directorio $AGS_DIR no existe. Asegúrate de ejecutar este script desde la raíz del proyecto."
  exit 1
fi

INSTANCES=(
  "$AGS_DIR/Ghent2.vrp"
  "$AGS_DIR/Flanders2.vrp"
)

for file in "${INSTANCES[@]}"; do
  if [ ! -f "$file" ]; then
    echo "No se encontró el archivo: $file"
    exit 1
  fi
  echo "========================================"
  echo "  -> Ejecutando algoritmo para $file"
  echo "========================================"
  go run cmd/solver/main.go "$file"
  echo "----------------------------------------"
done

echo "Ejecución finalizada (Ghent2 y Flanders2)."
