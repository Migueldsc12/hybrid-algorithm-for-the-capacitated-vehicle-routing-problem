# Tesis - Solver Hibrido CVRP (Go + Prolog)

Este repositorio implementa un solver para CVRP que combina metaheuristicas en Go con una etapa opcional de refinamiento en SWI-Prolog para zonas de conflicto.

## Estructura principal

- `cmd/solver`: punto de entrada CLI del solver.
- `internal/algorithms/population`: generacion de soluciones iniciales (`Christofides`, `GreedyProbabilistic`).
- `internal/algorithms/principal`: `ScatterSearchPool` y `GoldenBall`.
- `internal/operators`: operadores de mejora (`2-opt`, `3-opt`, `relocate`, `swap`, `two-opt*`, etc.).
- `internal/spatialGrid`: deteccion de zonas de conflicto y puente con Prolog.
- `internal/prolog`: script `optimizer.pl` y datos temporales de zonas.
- `internal/io`: carga de instancias y escritura de resultados.
- `data`: instancias, soluciones optimas y soluciones generadas.

## Requisitos

- Go (version definida en `go.mod`).
- SWI-Prolog (`swipl`) para la fase Prolog.
- Python 3 para scripts de verificacion/comparacion.

## Ejecucion

Ejecutar una instancia:

`go run cmd/solver/main.go [opciones] <archivo.vrp>`

Ejemplo:

`go run cmd/solver/main.go -n 50 -k 20 -s 50 data/instances/A/A-n33-k5.vrp`

Opciones:

- `-n`: numero de soluciones iniciales.
- `-k`: maximo de iteraciones de Scatter Search.
- `-s`: maximo de temporadas de Golden Ball.

## Lote y comparacion

- `./run_all.sh`: ejecuta el solver sobre el conjunto de instancias configurado.
- `./compare_all.sh`: compara soluciones generadas y crea `comparisons_report.txt`.

## Calidad y pruebas

Ejecutar chequeos locales:

- `go test ./...`
- `go vet ./...`

El proyecto incluye tests base para:

- carga de instancias `EUC_2D` y `EXPLICIT`,
- calculo de costo consistente con matriz de distancias.
