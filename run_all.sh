#!/bin/bash

# Directorio base de las instancias
TARGET_DIR="data/instances"
OUR_SOLUTIONS_DIR="data/our_solutions"

# Verificar que el directorio existe
if [ ! -d "$TARGET_DIR" ]; then
  echo "El directorio $TARGET_DIR no existe. Asegúrate de ejecutar este script desde la raíz del proyecto."
  exit 1
fi

# Iterar sobre las carpetas dentro de data/instances
for dir in "$TARGET_DIR"/*/; do
  # Remover el trailing slash para obtener el nombre base correctamente
  dir=${dir%/}
  dirname=$(basename "$dir")

  echo "========================================"
  echo "Procesando directorio: $dirname"
  echo "========================================"
  
  # Iterar sobre los archivos en el directorio
  for file in "$dir"/*; do
    if [ -f "$file" ] && [ "${file##*.}" = "vrp" ]; then
      filename=$(basename "$file")
      instance_name="${filename%.vrp}"
      solution_path="$OUR_SOLUTIONS_DIR/${instance_name}.sol"

      if [ -f "$solution_path" ]; then
        echo "  -> Saltando $file (ya existe: $solution_path)"
        echo "----------------------------------------"
        continue
      fi

      echo "  -> Ejecutando algoritmo para $file"
      # Ejecutar el main pasándole la instancia como argumento
      go run cmd/solver/main.go "$file"
      
      # Opcional: imprimir una separación para que la terminal sea más legible entre instancias
      echo "----------------------------------------"
    fi
  done
done

echo "Ejecución finalizada en todas las instancias requeridas."
