#!/bin/bash

# Directorio de instancias AGS
AGS_DIR="data/instances/AGS"

# Verificar que el directorio existe
if [ ! -d "$AGS_DIR" ]; then
  echo "El directorio $AGS_DIR no existe. Asegúrate de ejecutar este script desde la raíz del proyecto."
  exit 1
fi

# Orden solicitado:
# 1) Leuven1 y Leuven2
# 2) Instancias de Ghent
instances=(
  "$AGS_DIR/Leuven1.vrp"
  "$AGS_DIR/Leuven2.vrp"
  "$AGS_DIR/Ghent1.vrp"
  "$AGS_DIR/Ghent2.vrp"
)

echo "========================================"
echo "Ejecutando instancias AGS (orden personalizado)"
echo "========================================"

for file in "${instances[@]}"; do
  if [ -f "$file" ]; then
    echo "  -> Ejecutando algoritmo para $file"
    go run cmd/solver/main.go "$file"
    echo "----------------------------------------"
  else
    echo "  -> Advertencia: no se encontró $file"
    echo "----------------------------------------"
  fi
done

echo "Ejecución finalizada para Leuven y Ghent en AGS."
