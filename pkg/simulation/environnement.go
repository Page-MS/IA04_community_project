package simulation

import (
	com "IA04/simulation/pkg/common"
	"IA04/simulation/pkg/grid"
	"encoding/json"
)

// Concrete implementation of the environment
type Environnement struct {
	Grid   grid.Grid
	Agents []*com.Agent
	// Env keep track of contructed buildings, grid only have a reference to them
	Buildings []*com.Building
}

// Add an agent to the environment
// TODO: check for duplicates
func (e *Environnement) AddAgent(agent *com.Agent) {
	e.Agents = append(e.Agents, agent)
}

func (e *Environnement) StartAgents() {
	for _, agent := range e.Agents {
		// start each agent's percept->decide->act loop, passing the environment
		agent.Start(e)
	}
}

// Remove an agent from the environment
// TODO: manage not found case
func (e *Environnement) RemoveAgent(agent *com.Agent) {
	for i, a := range e.Agents {
		if a.Id == agent.Id {
			e.Agents = append(e.Agents[:i], e.Agents[i+1:]...)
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

func (e *Environnement) Do() {}

func (e *Environnement) Move(agent *common.Agent, toX, toY int) bool {
	// search for agent coordinates
	w := e.Grid.Width()
	h := e.Grid.Height()
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			cell, ok := e.Grid.GetCell(x, y)
			if !ok {
				continue
			}
			for _, a := range cell.GetAgentsOnCell() {
				if a == agent {
					return e.Grid.MoveAgent(agent, x, y, toX, toY)
				}
			}
		}
	}
	return false
}

func NewEnvironnement(width, height int) *Environnement {
	g := grid.NewGrid(width, height)
	return &Environnement{
		Grid:      g,
		Agents:    []*com.Agent{},
		Buildings: []*com.Building{},
	}
}

func (env Environnement) MarshalJSON() ([]byte, error) {
	grid, _ := json.Marshal(env.Grid)
	agents, _ := json.Marshal(env.Agents)
	build, _ := json.Marshal(env.Buildings)
	return json.Marshal(struct {
		Grid   json.RawMessage `json:"grid"`
		Agents json.RawMessage `json:"agents"`
		Build  json.RawMessage `json:"buildings"`
	}{
		Grid:   grid,
		Agents: agents,
		Build:  build,
	})
}
