#!/bin/bash

# Directorio objetivo con las instancias AGS
TARGET_DIR="data/instances/AGS"

# Verificar que el directorio existe
if [ ! -d "$TARGET_DIR" ]; then
  echo "El directorio $TARGET_DIR no existe. Asegurate de ejecutar este script desde la raiz del proyecto."
  exit 1
fi

echo "========================================"
echo "Procesando solo instancias AGS"
echo "========================================"

# Guardar pares "nodos|ruta" para luego ordenar por nodos (ascendente)
ordered_entries=()

for file in "$TARGET_DIR"/*.vrp; do
  if [ -f "$file" ]; then
    # Busca la dimension de la instancia (cantidad de nodos)
    node_count=$(awk -F'[: ]+' '/^[[:space:]]*DIMENSION[[:space:]]*:/{print $NF; exit}' "$file")

    if [[ -z "$node_count" ]]; then
      echo "  -> Advertencia: no se pudo leer DIMENSION en $file. Se omite."
      continue
    fi

    ordered_entries+=("${node_count}|${file}")
  fi
done

if [ ${#ordered_entries[@]} -eq 0 ]; then
  echo "No se encontraron archivos .vrp validos en $TARGET_DIR."
  exit 1
fi

# Ordenar ascendentemente por cantidad de nodos
sorted_entries=()
while IFS= read -r entry; do
  [ -z "$entry" ] && continue
  sorted_entries+=("$entry")
done < <(printf '%s\n' "${ordered_entries[@]}" | sort -t'|' -k1,1n)

echo ""
echo "Orden de ejecucion (de menor a mayor cantidad de nodos):"
index=1
for entry in "${sorted_entries[@]}"; do
  IFS='|' read -r nodes file <<< "$entry"
  echo "  $index) $file (nodos: $nodes)"
  index=$((index + 1))
done

echo ""
echo "Iniciando ejecucion..."
echo "----------------------------------------"

# Ejecutar en el orden ya calculado
for entry in "${sorted_entries[@]}"; do
  IFS='|' read -r nodes file <<< "$entry"
  [ -z "$file" ] && continue

  echo "  -> Ejecutando algoritmo para $file (nodos: $nodes)"
  go run cmd/solver/main.go "$file"
  echo "----------------------------------------"
done

echo "Ejecucion finalizada en instancias AGS ordenadas por cantidad de nodos."
