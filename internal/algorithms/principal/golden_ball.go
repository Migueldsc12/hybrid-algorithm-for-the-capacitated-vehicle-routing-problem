package principal

import (
	"github.com/Migueldsc12/Tesis/internal/core"
	"github.com/Migueldsc12/Tesis/internal/operators"
	"sort"
)

type Player struct {
	ID 			int
	Quality int
	Routes  []*core.Route
	Team 		*Team
	noImprovement int
}

type Team struct{
	ID 					int
	Captain 		*Player
	Players			[]*Player
	Quality			int
	MatchWins		int 
}



func GoldenBall(initialSolutions [][]*core.Route, inst *core.CVRPInstance, totalSeasons int){
	dist := inst.GetDistanceMatrix()

	// Initialization of 4 teams
	teams := make([]*Team, 4)
	for i := 0; i < 4; i++ {
			teams[i] = &Team{ID: i, Players: make([]*Player, 0)}
	}

	// Distribution of players
	for i, r := range initialSolutions {
		teamIdx := i % 4
		p := &Player{
						ID: i,
						Routes: r,
						Team: teams[teamIdx],
						}
			UpdatePlayerQuality(p, dist)
			teams[teamIdx].Players = append(teams[teamIdx].Players, p)
	}

	// Repeat until termination criteria
	for s:= 0; s< totalSeasons; s++{
		ExecuteSeason(teams, inst)
	}
}

func TrainPlayer(player *Player, dist [][]float64, operatorType int, capacity int){
	for _,r:= range player.Routes{
		if r.Size <4 && operatorType != 2{
			continue
		}
		switch operatorType{
		case 0:
			operators.TwoOpt(r, dist)
		case 1:
			operators.ThreeOpt(r,dist)
		}
	}
	if operatorType ==2{
		operators.SwapOperator(player.Routes, dist, capacity)
	}
}

func CustomTraining(player, captain *Player, inst *core.CVRPInstance){ // ??
	operators.OXTrainer(player.Routes, captain.Routes, inst.Locations, inst.Capacity )
}


func playMatch(t1, t2 *Team) {
    goalsTeam1 := 0
    goalsTeam2 := 0

    size1 := len(t1.Players)
    size2 := len(t2.Players)
    
    minPlayers := size1
    if size2 < minPlayers {
        minPlayers = size2
    }

    for i := 0; i < minPlayers; i++ {
        q1 := t1.Players[i].Quality
        q2 := t2.Players[i].Quality

        if q1 < q2 {
            goalsTeam1++
        } else if q2 < q1 {
            goalsTeam2++
        }
    }

    if size1 > size2 {
        goalsTeam1 += (size1 - size2)
    } else if size2 > size1 {
        goalsTeam2 += (size2 - size1)
    }

    if goalsTeam1 > goalsTeam2 {
        t1.MatchWins++
    } else if goalsTeam2 > goalsTeam1 {
        t2.MatchWins++
    }
}


func UpdatePlayerQuality(player *Player, dist [][]float64){
	totalDist := 0.0
	oldQuality := player.Quality

	for _,r:= range player.Routes {
		if r == nil || r.Head == nil{ continue}
		curr := r.Head
		for curr != nil && curr.Next != nil{
			totalDist += dist[curr.Location.ID][curr.Next.Location.ID]
			curr = curr.Next
		}
	}

	player.Quality = int(totalDist)
	
	//non-improvement management
	if player.Quality <= oldQuality { 
		player.noImprovement = 0
	} else {
		player.noImprovement ++
	}
}

func UpdateCaptain(t *Team){
	bestIdx := 0
	for i, p:= range t.Players{
		if p.Quality < t.Players[bestIdx].Quality {
			bestIdx = i
		}
	}
	t.Captain = t.Players[bestIdx]
}

func UpdateTeamQuality(team *Team){
	teamQuality := 0
	numPlayers:= len(team.Players)

	for _,player:= range team.Players{
		teamQuality += player.Quality
	}
	team.Quality = teamQuality / numPlayers
}

func GetLeaderboard(teams []*Team) []*Team {
	leaderboard := make([]*Team, len(teams))
	copy(leaderboard, teams)

	sort.Slice(leaderboard, func(i, j int) bool {
		return leaderboard[i].Quality < leaderboard[j].Quality
	})
	return leaderboard
}

func GetBestPlayer(t *Team) *Player{
	if len(t.Players) == 0 { return nil }
	best := t.Players[0]
	for _, p := range t.Players {
		if p.Quality < best.Quality {
			best = p
		}
	}
	return best
}

func GetWorstPlayer(t *Team) *Player {
	if len(t.Players) == 0 { return nil }
	worst := t.Players[0]
	for _, p := range t.Players {
		if p.Quality > worst.Quality {
			worst = p
		}
	}
	return worst
}

func ExecuteTransfers(teams []*Team){
	leaderBoard := GetLeaderboard(teams)

	bestTeam := leaderBoard[0]
	worstTeam := leaderBoard[len(leaderBoard)-1]

	prodigy := GetBestPlayer(worstTeam)
	laggard := GetWorstPlayer(bestTeam)

	if prodigy == nil || laggard == nil { return }

	// Perform the swap in the Players struct:
	swapPlayers(bestTeam, worstTeam, laggard, prodigy)

	// Update team membership in the Player struct
	prodigy.Team = bestTeam
	laggard.Team = worstTeam
}

func swapPlayers(t1,t2 *Team, p1,p2 *Player){
	for i, p := range t1.Players {
		if p.ID == p1.ID {
			t1.Players[i] = p2
			break
		}
	}

	for i, p := range t2.Players {
		if p.ID == p2.ID {
			t2.Players[i] = p1
			break
		}
	}
}

func ExecuteSeason(teams []*Team, inst *core.CVRPInstance){
	dist := inst.GetDistanceMatrix()

	// Reset of points for each team
	for _,t:= range teams{
		t.MatchWins = 0
	}

	// Each season is divided into two parts 
	for part :=1 ; part <= 2; part++ {

		// For each matchday, we simulate everyone playing against everyone else
		for _, team := range teams {

			// ----- Phase 1: Training  -----
			for _, player := range team.Players {
				TrainPlayer(player, dist, team.ID, inst.Capacity)
				
				//  Custom training session
				if player.noImprovement > 6 && team.Captain != nil { // check this condition
					CustomTraining(player, team.Captain, inst)
				}
				UpdatePlayerQuality(player, dist)
			}
			//  Calculation of quality TQ of team
			UpdateCaptain(team)
			UpdateTeamQuality(team)
		}
		// ----- Phase 2: Match -----
		if part == 1 {
			playMatch(teams[0], teams[1])
			playMatch(teams[2], teams[3])
		} else {
			playMatch(teams[0], teams[2])
			playMatch(teams[1], teams[3])
		}
	}
	// ---- Phase 3: Period of transfers -----
	ExecuteTransfers(teams)
}

func TerminationCriterion(teams []*Team){
	// 1. sum of the powers TQ'i of all the teams does not improve in comparing to the previous season

	// 2. sum of the quality q'icap of all the captains has no improvement over the previous season

	// 3. no improvement in the best solution found by the whole system in relation to the previous season
}

