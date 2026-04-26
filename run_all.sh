#!/bin/bash

# Directorio base de las instancias
TARGET_DIR="data/instances"

# Verificar que el directorio existe
if [ ! -d "$TARGET_DIR" ]; then
  echo "El directorio $TARGET_DIR no existe. Asegúrate de ejecutar este script desde la raíz del proyecto."
  exit 1
fi

run_directory() {
  local dir="$1"
  local sort_by_nodes="$2"
  local dirname
  dirname=$(basename "$dir")

  echo "========================================"
  echo "Procesando directorio: $dirname"
  echo "========================================"

  if [ "$sort_by_nodes" = "true" ]; then
    # En AGS, ordenar por cantidad de nodos (número) de menor a mayor.
    while IFS= read -r file; do
      [ -z "$file" ] && continue
      echo "  -> Ejecutando algoritmo para $file"
      go run cmd/solver/main.go "$file"
      echo "----------------------------------------"
    done < <(
      for file in "$dir"/*.vrp; do
        [ -f "$file" ] || continue
        filename=$(basename "$file")
        if [[ "$filename" =~ ([0-9]+) ]]; then
          nodes="${BASH_REMATCH[1]}"
        else
          nodes=999999
        fi
        printf "%s|%s\n" "$nodes" "$file"
      done | sort -t'|' -k1,1n -k2,2 | cut -d'|' -f2-
    )
  else
    for file in "$dir"/*.vrp; do
      [ -f "$file" ] || continue
      echo "  -> Ejecutando algoritmo para $file"
      go run cmd/solver/main.go "$file"
      echo "----------------------------------------"
    done
  fi
}

# Primero procesar todas las carpetas excepto AGS.
for dir in "$TARGET_DIR"/*/; do
  dir=${dir%/}
  dirname=$(basename "$dir")
  [ "$dirname" = "AGS" ] && continue
  run_directory "$dir" "false"
done

# Finalmente, procesar AGS por nodos de menor a mayor.
AGS_DIR="$TARGET_DIR/AGS"
if [ -d "$AGS_DIR" ]; then
  run_directory "$AGS_DIR" "true"
fi

echo "Ejecución finalizada en todas las instancias requeridas."
