package principal

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
	"time"

	"github.com/Migueldsc12/Tesis/internal/core"
	"github.com/Migueldsc12/Tesis/internal/operators"
)

// Estructuras de Datos
type Player struct {
	ID            int
	Quality       float64 
	Routes        []*core.Route
	Team          *Team
	noImprovement int
}

type Team struct {
	ID        int
	Captain   *Player
	Players   []*Player
	Quality   float64
	MatchWins int
}

// Estructura para controlar el criterio de parada
type SeasonStats struct {
	SumTeamQuality    float64
	SumCaptainQuality float64
	BestGlobalQuality float64
}

// ============================================================================
// FUNCIÓN PRINCIPAL: GOLDEN BALL
// ============================================================================

func GoldenBall(initialSolutions [][]*core.Route, inst *core.CVRPInstance, maxSeasons int) []*core.Route {
	startTime := time.Now()

	fmt.Println("=== ⚽ INICIO DE TEMPORADA GOLDEN BALL ⚽ ===")

	// 1. Inicialización de Equipos
	teams := initializeTeams(initialSolutions)
	
	// Variables de Estado Global
	var globalBestRoutes []*core.Route
	globalBestCost := math.MaxFloat64
	
	// Variables para Criterio de Terminación
	var prevStats SeasonStats
	stagnationCounter := 0
	const maxStagnation = 10 // Número de temporadas sin mejora permitidas

	// 2. Bucle de Temporadas (Seasons)
	for s := 0; s < maxSeasons; s++ {
		// Ejecutar la temporada 
		ExecuteSeason(teams, inst, s)

		// Recalcular estadísticas globales tras la temporada
		currentStats := calculateSeasonStats(teams)
		
		// Actualizar el Mejor Global
		if currentStats.BestGlobalQuality < globalBestCost {
			globalBestCost = currentStats.BestGlobalQuality
			// Buscamos quién tiene esa solución para guardarla
			bestP := findBestPlayerInLeague(teams)
			globalBestRoutes = deepCopyRoutes(bestP.Routes)
			
			fmt.Printf("🏆 Temporada %d: Nuevo Récord Global -> %.4f\n", s+1, globalBestCost)
			stagnationCounter = 0 // Reiniciar contador si hay mejora global
		}

		// 3. Verificación del Criterio de Terminación
		if s > 0 { // Empezamos a comparar desde la segunda temporada
			if isStagnated(prevStats, currentStats) {
				stagnationCounter++
			} else {
				// Si hubo mejora en promedios de equipo o capitanes, reseteamos
				if stagnationCounter > 0 { stagnationCounter-- }
			}
		}

		if stagnationCounter >= maxStagnation {
			fmt.Printf("\n🛑 CRITERIO DE TERMINACIÓN ALCANZADO en temporada %d.\n", s+1)
			fmt.Println("   (No hubo mejoras significativas en Equipos, Capitanes ni Global)")
			break
		}

		prevStats = currentStats
	}

	elapsed := time.Since(startTime)
	fmt.Printf("=== 🏁 FIN DE LA LIGA (Tiempo: %s) ===\n", elapsed)
	return globalBestRoutes
}

// ============================================================================
// LÓGICA DE LA TEMPORADA
// ============================================================================

func ExecuteSeason(teams []*Team, inst *core.CVRPInstance, seasonNum int) {

	fmt.Printf("\n--- 📆 Temporada %d ---\n", seasonNum+1)

	// Resetear puntos de la liga
	for _, t := range teams {
		t.MatchWins = 0
	}

	// Aquí simulamos ida y vuelta simple
	for part := 1; part <= 2; part++ {
		fmt.Printf("▶ Fase de Entrenamiento y Partidos %d/2\n", part)

		// --- FASE 1: ENTRENAMIENTO ---
		for _, team := range teams {
			strategyNames := []string{"2-OPT", "3-OPT", "SWAP", "OX-TRAINER"}
			stratName := strategyNames[team.ID % 4]
			fmt.Printf("   🏋️ Equipo %d (%s) - %d jugadores\n", team.ID, stratName, len(team.Players))
			teamStart := time.Now()

			for _, player := range team.Players {
				oldQ := player.Quality
				playerStart := time.Now()

				// A. Entrenamiento Técnico
				TrainPlayer(player, team, inst)
				trainTime := time.Since(playerStart)

				// B. Entrenamiento Táctico (Aprendizaje Social con Capitán)
				trainedSocially := false
				var socialTime time.Duration
				if player.noImprovement > 5 && player != team.Captain {
					trainedSocially = true
					socialStart := time.Now()
					if team.ID % 4 == 2 {
						operators.SwapOperator(player.Routes, inst.GetDistanceMatrix(), inst.Capacity)
					} else {
						CustomTraining(player, team.Captain, inst)
					}
					socialTime = time.Since(socialStart)
				}

				// Perturbación: si el jugador lleva demasiado sin mejorar, perturbar su solución
				if player.noImprovement > 10 {
					perturbSolution(player.Routes)
					player.noImprovement = 0
				}

				// Actualizar métricas del jugador
				UpdatePlayerQuality(player)

				// Mostrar detalle del jugador
				if player.Quality < oldQ-0.001 {
					improvement := oldQ - player.Quality
					if trainedSocially {
						fmt.Printf("      💪 Jugador %d: Q %.2f → %.2f (↓%.2f) [Técnica: %s | Táctica: %s]\n", player.ID, oldQ, player.Quality, improvement, trainTime, socialTime)
					} else {
						fmt.Printf("      🏃 Jugador %d: Q %.2f → %.2f (↓%.2f) [Técnica: %s]\n", player.ID, oldQ, player.Quality, improvement, trainTime)
					}
				} else {
					if trainedSocially {
						fmt.Printf("      ⏸️  Jugador %d: Q %.2f (sin mejora, estancado %d) [Técnica: %s | Táctica: %s]\n", player.ID, player.Quality, player.noImprovement, trainTime, socialTime)
					} else {
						fmt.Printf("      ⏸️  Jugador %d: Q %.2f (sin mejora, estancado %d) [Técnica: %s]\n", player.ID, player.Quality, player.noImprovement, trainTime)
					}
				}

				// Gestión de estancamiento individual
				if player.Quality >= oldQ-0.001 {
					player.noImprovement++
				} else {
					player.noImprovement = 0
				}
			}
			// Actualizar estado del Equipo tras entrenamientos
			UpdateCaptain(team)
			UpdateTeamQuality(team)
			fmt.Printf("   ✅ Equipo %d completado en %s (Mejor: %.2f)\n", team.ID, time.Since(teamStart), team.Captain.Quality)
		}

		// --- FASE 2: PARTIDOS ---
		// Calendario simple tipo torneo
		if part == 1 {
			playMatch(teams[0], teams[1])
			playMatch(teams[2], teams[3])
		} else {
			playMatch(teams[0], teams[2])
			playMatch(teams[1], teams[3])
		}
	}

	// Mostrar posiciones antes de transferencias
	fmt.Println("📊 Posiciones (Pts | Calidad):")
	for _, t := range teams {
		fmt.Printf("   Equipo %d: %d pts | Q: %.2f | Cap: %.2f\n", t.ID, t.MatchWins, t.Quality, t.Captain.Quality)
	}

	// --- FASE 3: TRANSFERENCIAS ---
	ExecuteTransfers(teams)
}

// ============================================================================
// ENTRENAMIENTO Y OPERADORES
// ============================================================================

func TrainPlayer(player *Player, team *Team, inst *core.CVRPInstance) {
	dist := inst.GetDistanceMatrix()
	cap := inst.Capacity

	strategy := team.ID % 4
	numRoutes := len(player.Routes)

	switch strategy {
		case 0:
			// --- EQUIPO 1: 2-OPT (intra-ruta) ---
			for ri, r := range player.Routes {
				if r.Size >= 4 {
					rStart := time.Now()
					operators.TwoOpt(r, dist)
					if time.Since(rStart) > 2*time.Second {
						fmt.Printf("         ⚠️ 2-OPT lenta en ruta %d/%d (tamaño %d): %s\n", ri+1, numRoutes, r.Size, time.Since(rStart))
					}
				}
			}
			// El Capitán recibe entrenamiento especial inter-ruta
			if player == team.Captain {
				operators.TwoOptStar(player.Routes, dist, cap)
			}

		case 1:
			// --- EQUIPO 2: RELOCATE + 3-OPT ---
			player.Routes, _ = operators.Relocate(player.Routes, dist, cap)
			for ri, r := range player.Routes {
				if r.Size >= 5 {
					rStart := time.Now()
					operators.ThreeOpt(r, dist) 
					if time.Since(rStart) > 2*time.Second {
						fmt.Printf("         ⚠️ 3-OPT lenta en ruta %d/%d (tamaño %d): %s\n", ri+1, numRoutes, r.Size, time.Since(rStart))
					}
				}
			}

		case 2:
			// --- EQUIPO 3: RELOCATE + SWAP (inter-ruta) ---
			player.Routes, _ = operators.Relocate(player.Routes, dist, cap)
			operators.SwapOperator(player.Routes, dist, cap)
			// El Capitán recibe entrenamiento especial inter-ruta
			if player == team.Captain {
				operators.TwoOptStar(player.Routes, dist, cap)
			}

		case 3:
			// --- EQUIPO 4: OX TRAINER + 2-OPT ---
			
			// Si no es el capitán -> Aprende del Capitán
			if player != team.Captain && team.Captain != nil {
				newRoutes := operators.OXTrainer(player.Routes, team.Captain.Routes, inst.Locations, cap, dist)
				player.Routes = newRoutes
			}
			// Mejora inter-ruta e intra-ruta
			player.Routes, _ = operators.Relocate(player.Routes, dist, cap)
			for _, r := range player.Routes {
				operators.TwoOpt(r, dist)
			}
	}
}

func CustomTraining(player, captain *Player, inst *core.CVRPInstance) {
	dist := inst.GetDistanceMatrix()
	
	// Cruzamos al jugador con el capitán
	childRoutes := operators.OXTrainer(player.Routes, captain.Routes, inst.Locations, inst.Capacity, dist)
	
	// Aplicamos Swap + 2-opt al hijo para asegurar consistencia local
	operators.SwapOperator(childRoutes, dist, inst.Capacity)
	for _, r := range childRoutes {
		operators.TwoOpt(r, dist)
	}

	// Reemplazamos las rutas del jugador
	player.Routes = childRoutes
	// Reseteamos su contador de estancamiento ya que es una solución "nueva"
	player.noImprovement = 0 
}

// perturbSolution aplica una perturbación tipo double-bridge para escapar de óptimos locales.
// Selecciona una ruta aleatoria y revierte un segmento aleatorio.
func perturbSolution(routes []*core.Route) {
	if len(routes) == 0 { return }
	
	// Seleccionar una ruta aleatoria con tamaño suficiente
	candidates := []*core.Route{}
	for _, r := range routes {
		if r.Size >= 6 {
			candidates = append(candidates, r)
		}
	}
	if len(candidates) == 0 { return }
	
	r := candidates[rand.Intn(len(candidates))]
	
	// Elegir dos posiciones aleatorias para reversar un segmento (evitando depósitos)
	maxIdx := r.Size - 2 // evitamos el último nodo (depósito)
	if maxIdx <= 2 { return }
	
	start := 1 + rand.Intn(maxIdx-1)
	end := start + 1 + rand.Intn(maxIdx-start)
	if end >= r.Size-1 { end = r.Size - 2 }
	if start >= end { return }
	
	r.ReverseSegment(start, end)
}

// ============================================================================
// COMPETENCIA Y GESTIÓN
// ============================================================================

func playMatch(t1, t2 *Team) {
	goalsTeam1 := 0
	goalsTeam2 := 0

	// Alineamos a los jugadores
	size := len(t1.Players)
	if len(t2.Players) < size { size = len(t2.Players) }

	for i := 0; i < size; i++ {
		// Menor costo
		if t1.Players[i].Quality < t2.Players[i].Quality {
			goalsTeam1++
		} else if t2.Players[i].Quality < t1.Players[i].Quality {
			goalsTeam2++
		}
	}

	// El equipo con más duelos ganados gana el partido
	if goalsTeam1 > goalsTeam2 {
		t1.MatchWins += 3
		fmt.Printf("   ⚽ Partido: Equipo %d (%d) vs Equipo %d (%d) -> Ganador: Equipo %d\n", t1.ID, goalsTeam1, t2.ID, goalsTeam2, t1.ID)
	} else if goalsTeam2 > goalsTeam1 {
		t2.MatchWins += 3
		fmt.Printf("   ⚽ Partido: Equipo %d (%d) vs Equipo %d (%d) -> Ganador: Equipo %d\n", t1.ID, goalsTeam1, t2.ID, goalsTeam2, t2.ID)
	} else {
		t1.MatchWins += 1
		t2.MatchWins += 1
		fmt.Printf("   ⚽ Partido: Equipo %d (%d) vs Equipo %d (%d) -> Empate\n", t1.ID, goalsTeam1, t2.ID, goalsTeam2)
	}
}

func ExecuteTransfers(teams []*Team) {
	// Ordenamos la tabla de posiciones por Puntos y luego Calidad
	leaderboard := make([]*Team, len(teams))
	copy(leaderboard, teams)

	sort.Slice(leaderboard, func(i, j int) bool {
		if leaderboard[i].MatchWins != leaderboard[j].MatchWins {
			return leaderboard[i].MatchWins > leaderboard[j].MatchWins // Más puntos primero
		}
		return leaderboard[i].Quality < leaderboard[j].Quality // Menor costo desempata
	})

	bestTeam := leaderboard[0]
	worstTeam := leaderboard[len(leaderboard)-1]

	starOfWorst := GetBestPlayer(worstTeam)
	worstOfBest := GetWorstPlayer(bestTeam)

	if starOfWorst == nil || worstOfBest == nil { return }

	fmt.Printf("🔄 TRANSFERENCIA: Equipo Mejor (%d) ↔ Equipo Peor (%d)\n", bestTeam.ID, worstTeam.ID)
	fmt.Printf("   El Equipo %d recibe a la estrella rival (Q: %.2f)\n", bestTeam.ID, starOfWorst.Quality)
	fmt.Printf("   El Equipo %d recibe al peor del campeón (Q: %.2f)\n", worstTeam.ID, worstOfBest.Quality)

	// Intercambio Físico con DeepCopy para evitar referencias compartidas
	// Creamos clones para el intercambio
	
	newPlayerForBestTeam := &Player{
		ID: worstOfBest.ID,
		Routes: deepCopyRoutes(starOfWorst.Routes),
		Quality: starOfWorst.Quality,
		Team: bestTeam,
	}

	newPlayerForWorstTeam := &Player{
		ID: starOfWorst.ID,
		Routes: deepCopyRoutes(worstOfBest.Routes),
		Quality: worstOfBest.Quality,
		Team: worstTeam,
	}

	// Reemplazamos en los slices
	replacePlayerInTeam(bestTeam, worstOfBest.ID, newPlayerForBestTeam)
	replacePlayerInTeam(worstTeam, starOfWorst.ID, newPlayerForWorstTeam)
}

// ============================================================================
// CRITERIO DE TERMINACIÓN
// ============================================================================

func calculateSeasonStats(teams []*Team) SeasonStats {
	stats := SeasonStats{BestGlobalQuality: math.MaxFloat64}
	for _, t := range teams {
		stats.SumTeamQuality += t.Quality
		if t.Captain != nil {
			stats.SumCaptainQuality += t.Captain.Quality
			if t.Captain.Quality < stats.BestGlobalQuality {
				stats.BestGlobalQuality = t.Captain.Quality
			}
		}
	}
	return stats
}

// isStagnated retorna true si no hay mejoras en ninguna de las 3 métricas
func isStagnated(prev, curr SeasonStats) bool {
	// Tolerancia pequeña para errores de punto flotante
	const epsilon = 0.0001

	teamsImproved := curr.SumTeamQuality < (prev.SumTeamQuality - epsilon)
	
	captainsImproved := curr.SumCaptainQuality < (prev.SumCaptainQuality - epsilon)
	
	globalImproved := curr.BestGlobalQuality < (prev.BestGlobalQuality - epsilon)

	// Si ninguno mejoró, estamos estancados
	return !teamsImproved && !captainsImproved && !globalImproved
}

// ============================================================================
// UTILIDADES Y AYUDANTES
// ============================================================================

func initializeTeams(solutions [][]*core.Route) []*Team {
	numTeams := 4
	teams := make([]*Team, numTeams)
	for i := 0; i < numTeams; i++ {
		teams[i] = &Team{ID: i, Players: make([]*Player, 0)}
	}

	// Reparto Round-Robin
	for i, r := range solutions {
		teamIdx := i % numTeams
		// Deep Copy al inicio para seguridad
		p := &Player{
			ID:     i,
			Routes: deepCopyRoutes(r),
			Team:   teams[teamIdx],
		}
		UpdatePlayerQuality(p)
		teams[teamIdx].Players = append(teams[teamIdx].Players, p)
	}

	// Calcular estados iniciales
	for _, t := range teams {
		UpdateCaptain(t)
		UpdateTeamQuality(t)
	}
	return teams
}

func UpdatePlayerQuality(player *Player) {
	totalDist := 0.0
	for _, r := range player.Routes {
		totalDist += r.TotalDistance()
	}
	player.Quality = totalDist
}

func UpdateCaptain(t *Team) {
	// Ordenamos jugadores por calidad (Menor costo primero)
	sort.Slice(t.Players, func(i, j int) bool {
		return t.Players[i].Quality < t.Players[j].Quality
	})
	if len(t.Players) > 0 {
		t.Captain = t.Players[0]
	}
}

func UpdateTeamQuality(team *Team) {
	if len(team.Players) == 0 { return }
	sum := 0.0
	for _, p := range team.Players {
		sum += p.Quality
	}
	team.Quality = sum / float64(len(team.Players))
}

func GetBestPlayer(t *Team) *Player {
	// Como ya ordenamos en UpdateCaptain, el 0 es el mejor
	if len(t.Players) > 0 { return t.Players[0] }
	return nil
}

func GetWorstPlayer(t *Team) *Player {
	if len(t.Players) > 0 { return t.Players[len(t.Players)-1] }
	return nil
}

func findBestPlayerInLeague(teams []*Team) *Player {
	var best *Player
	minQ := math.MaxFloat64
	for _, t := range teams {
		p := GetBestPlayer(t)
		if p != nil && p.Quality < minQ {
			minQ = p.Quality
			best = p
		}
	}
	return best
}

func replacePlayerInTeam(t *Team, oldID int, newPlayer *Player) {
	for i, p := range t.Players {
		if p.ID == oldID {
			t.Players[i] = newPlayer
			return
		}
	}
}

// deepCopyRoutes crea copias profundas para evitar memory aliasing
func deepCopyRoutes(src []*core.Route) []*core.Route {
    if src == nil {
        return nil
    }

    dest := make([]*core.Route, len(src))
    for i, r := range src {
        // Simplemente llamamos al método del core
        if r != nil {
            dest[i] = r.Clone()
        } else {
            // Por seguridad, si hay una ruta nil, inicializamos una vacía
            dest[i] = core.NewRoute() 
        }
    }
    return dest
}