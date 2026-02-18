package principal

import (
	"github.com/Migueldsc12/Tesis/internal/core"
	"github.com/Migueldsc12/Tesis/internal/operators"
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

func GoldenBall(routes [][]*core.Route, inst *core.CVRPInstance, iterations int){
	dist := inst.GetDistanceMatrix()

	// Initialization of 4 teams
	teams := make([]Team, 4)
	for i := 0; i < 4; i++ {
			teams[i] = Team{ID: i, Players: make([]*Player, 0)}
	}

	// Distribute players
	for i, r := range routes {
		teamIdx := i % 4
		p := &Player{
						ID: i,
						Routes: r,
						Team: &teams[teamIdx],
						}
			UpdatePlayerQuality(p, dist)
			teams[teamIdx].Players = append(teams[teamIdx].Players, p)
	}

	// main cycle of the season
	for iter := 0; iter < iterations; iter++{

		// ----- Fase 1: Training ------
		for _,team := range teams {
			for _,player:= range team.Players{
				TrainPlayer(player, dist, team.ID, inst.Capacity)
				UpdatePlayerQuality(player,dist)

				// local optimum case
				if player.noImprovement > 6 && team.Captain != nil{ // check this, im not sure
					CustomTraining(player, player.Team.Captain, inst)
				}
			}
			UpdateCaptain(&team)
		}




		// ----- Fase 2: Match -------
		//playMatch(teams[0], teams[1], inst)
		//playMatch(temas[2], temas[3], inst)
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

func UpdateCaptain(t *Team){
	bestIdx := 0
	for i, p:= range t.Players{
		if p.Quality < t.Players[bestIdx].Quality {
			bestIdx = i
		}
	}
	t.Captain = t.Players[bestIdx]
}

func CustomTraining(player, captain *Player, inst *core.CVRPInstance){
	operators.OXTrainer(player.Routes, captain.Routes, inst.Locations, inst.Capacity )
}

func UpdateTeamQuality(team *Team){
	teamQuality := 0
	numPlayers:= len(team.Players)

	for _,player:= range team.Players{
		teamQuality += player.Quality
	}
	team.Quality = teamQuality / numPlayers
}

