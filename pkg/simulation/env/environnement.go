package simulation

import (
	com "IA04/simulation/pkg/common"
	"IA04/simulation/pkg/common/consts"
	"IA04/simulation/pkg/grid"
	"encoding/json"
	"fmt"
)

type Environnement struct {
	Grid         *grid.Grid
	Agents       []*com.Agent
	Buildings    []*com.Building // All buildings in the environment
	DayTimeClock *com.DayTimeClock

	// Pour round-robin
	RoundRobinIndices map[com.BuildingType]int

}

func NewEnvironnement(width, height int) *Environnement {
	g := grid.NewGrid(width, height)
	g.Start()
	c := com.NewDayTimeClock(consts.HourInterval)
	return &Environnement{
		Grid:         &g,
		DayTimeClock: c,
		Agents:       []*com.Agent{},
		Buildings:    []*com.Building{},
		RoundRobinIndices: make(map[com.BuildingType]int),
	}
}

// Start the environment's internal processes (like the day time clock)
func (e *Environnement) Start() {
	go e.DayTimeClock.Start()
}

/** Agent management methods **/

// Add an agent to the environment
func (e *Environnement) AddAgent(agent *com.Agent, pos com.Position) {
	e.Agents = append(e.Agents, agent)
	e.Grid.AddAgentToCell(pos, agent)
}

// Remove an agent from the environment
// TODO: manage not found case
func (e *Environnement) RemoveAgent(agent *com.Agent) {
	for i, a := range e.Agents {
		if a.Id == agent.Id {
			e.Agents = append(e.Agents[:i], e.Agents[i+1:]...)
			// remove from grid
			pos, ok := e.Grid.GetAgentPosition(agent)
			if !ok {
				return
			}
			e.Grid.RemoveAgentFromCell(pos, agent)
			break
		}
	}
}

// Get an agent by its ID
// TODO: manage not found case
func (e *Environnement) GetAgentById(id com.AgentId) *com.Agent {
	for _, a := range e.Agents {
		if a.Id == id {
			return a
		}
	}
	return nil
}

// Get all agents in the environment
func (e *Environnement) GetAllAgents() []*com.Agent {
	return e.Agents
}

func (e *Environnement) CountAgents() int {
	return len(e.Agents)
}

// Indique tout les agents sur une case
func (e *Environnement) GetAgentsAtPosition(pos com.Position) []*com.Agent {
	cell, ok := e.Grid.GetCell(pos)
	if ok {
		return cell.GetAgentsOnCell()
	}
	return nil
}

// Check if there is no building (except trees) at the given position
func NoBuildingAtPos(env *Environnement, pos com.Position) bool {
	cell, ok := env.Grid.GetCell(pos)
	if !ok {
		return false
	}
	// If it's a tree it's considered free
	build := cell.GetBuilding()
	if build == nil || build.Type == com.TreeBuild {
		return true
	}
	return false
}

// Check if there is a tree at the given position
func (e *Environnement) TreeAtPos(pos com.Position) bool {
	cell, ok := e.Grid.GetCell(pos)
	if !ok {
		return false
	}
	if cell.GetBuilding() != nil && cell.GetBuilding().Type == com.TreeBuild {
		return true
	}
	return false
}

func (e *Environnement) GetNextBuildingID() int {
	maxID := 0
	for _, b := range e.Buildings {
		if b.Id > maxID {
			maxID = b.Id
		}
	}
	return maxID + 1
}

/** Building management methods **/

// Will add a building to the environment and update the grid accordingly
func (e *Environnement) AddBuilding(building *com.Building) {
	e.Buildings = append(e.Buildings, building)
	ok := e.Grid.AddBuildingToCell(building.Position, building)
	if !ok {
		for i, b := range e.Buildings {
			if b == building {
				e.Buildings = append(e.Buildings[:i], e.Buildings[i+1:]...)
				break
			}
		}
	}
}

/** Env for Agent methods **/

// Function passed to the agents to move themselves in the environment
// This functions will validates if the move is possible (no building for example)
// {@see grid.MoveAgent} to validate coord in grid bounds
func (e *Environnement) Move(agent *com.Agent, pos com.Position) bool {
	currentPos, ok := e.Grid.GetAgentPosition(agent)
	if !ok {
		return false
	}
	ok = e.Grid.MoveAgent(agent, currentPos, pos)
	return ok
}

/** JSON Marshalling **/

func (env *Environnement) MarshalJSON() ([]byte, error) {
	grid, err := json.Marshal(&env.Grid)
	if err != nil {
		return nil, err
	}
	agents, err := json.Marshal(env.Agents)
	if err != nil {
		return nil, err
	}
	build, err := json.Marshal(env.Buildings)
	if err != nil {
		return nil, err
	}
	return json.Marshal(struct {
		Grid    json.RawMessage `json:"grid"`
		Agents  json.RawMessage `json:"agents"`
		Build   json.RawMessage `json:"buildings"`
		DayTime struct {
			Phase string `json:"phase"`
			Day   string `json:"day"`
			Hour  int    `json:"hour"`
		} `json:"day_time_clock"`
	}{
		Grid:   grid,
		Agents: agents,
		Build:  build,
		DayTime: struct {
			Phase string `json:"phase"`
			Day   string `json:"day"`
			Hour  int    `json:"hour"`
		}{
			Phase: env.DayTimeClock.PhaseName(),
			Day:   env.DayTimeClock.DayName(),
			Hour:  env.DayTimeClock.GetCurrentHour(),
		},
	})
}

func (e *Environnement) RemoveDeadAgents() {
	alive := make([]*com.Agent, 0)

	for _, a := range e.Agents {
		if a.Alive {
			alive = append(alive, a)
		} else {
			// retirer de la grille
			if pos, ok := e.Grid.GetAgentPosition(a); ok {
				e.Grid.RemoveAgentFromCell(pos, a)
			}
		}
	}

	e.Agents = alive
}

func (e *Environnement) CountAgentsForBuilding(b *com.Building) int {
	count := 0
	for _, a := range e.Agents {
		if !a.Alive {
			continue
		}
		if a.Home == b || a.Work == b {
			count++
		}
	}
	return count
}

func (e *Environnement) RemoveEmptyBuildings() {
	remaining := make([]*com.Building, 0)

	for _, b := range e.Buildings {
		if e.CountAgentsForBuilding(b) > 0 || b.New || b.Type == com.TreeBuild {
			remaining = append(remaining, b)
		} else {
			e.Grid.RemoveBuildingFromCell(b.Position)
			// fmt.Printf("🏚️ Building removed at %v\n", b.Position)
		}
	}

	e.Buildings = remaining
}



// Retourne tous les bâtiments d'un type donné
func (e *Environnement) GetBuildingsByType(bType com.BuildingType) []*com.Building {
	builds := []*com.Building{}
	for _, b := range e.Buildings {
		if b.Type == bType {
			builds = append(builds, b)
		}
	}
	return builds
}

// Mise à jour des bâtiments avec round-robin 
func (e *Environnement) UpdateBuildingsForAgents() {
	// Group buildings par type
	buildingGroups := make(map[com.BuildingType][]*com.Building)
	for _, b := range e.Buildings {
		buildingGroups[b.Type] = append(buildingGroups[b.Type], b)
	}

	for _, agent := range e.Agents {
		if !agent.Alive {
			continue
		}
		

		// Attribution de la maison
		homeBuildings := buildingGroups[com.HomeBuild]
		if len(homeBuildings) > 0 {
			index := e.RoundRobinIndices[com.HomeBuild] % len(homeBuildings)
			home := homeBuildings[index]
			if home != agent.Home {
				agent.Home = home
			}
			e.RoundRobinIndices[com.HomeBuild] = (index + 1) % len(homeBuildings)
		}

		// Attribution du travail
		workType := professionToBuildingType(agent.Profession)
		workBuildings := buildingGroups[workType]
		if len(workBuildings) > 0 {
			index := e.RoundRobinIndices[workType] % len(workBuildings)
			work := workBuildings[index]
			if work != agent.Work {
				agent.Work = work
			}
			e.RoundRobinIndices[workType] = (index + 1) % len(workBuildings)
		}
		fmt.Printf("Agent %s assigned Home: %s, Work: %s\n", agent.Id, agent.Home.Position, agent.Work.Position)
	}
}

// Fonction utilitaire pour mapper profession → building type
func professionToBuildingType(prof com.Profession) com.BuildingType {
	switch prof {
	case com.Teacher:
		return com.SchoolBuild
	case com.Doctor:
		return com.HospitalBuild
	case com.Worker:
		return com.FactoryBuild
	case com.Resident:
		return com.HomeBuild
	default:
		return com.HomeBuild
	}
}
