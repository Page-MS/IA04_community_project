package simulation

import (
	"IA04/simulation/pkg/common"
	"IA04/simulation/pkg/grid"
)

// Manage the environment and its agents
type EnvironnementInt interface {
	AddAgent(agent *common.Agent)
	RemoveAgent(agent *common.Agent)
	GetAgentById(id string) *common.Agent
	GetAllAgents() []*common.Agent
}

// Concrete implementation of the environment
type Environnement struct {
	Grid   grid.GridInterface
	Agents []*common.Agent
	// Env keep track of contructed buildings, grid only have a reference to them
	Buildings []*common.Building
}

// Add an agent to the environment
// TODO: check for duplicates
func (e *Environnement) AddAgent(agent *common.Agent) {
	e.Agents = append(e.Agents, agent)
}

// Remove an agent from the environment
// TODO: manage not found case
func (e *Environnement) RemoveAgent(agent *common.Agent) {
	for i, a := range e.Agents {
		if a.Id == agent.Id {
			e.Agents = append(e.Agents[:i], e.Agents[i+1:]...)
			break
		}
	}
}

// Get an agent by its ID
// TODO: manage not found case
func (e *Environnement) GetAgentById(id common.AgentId) *common.Agent {
	for _, a := range e.Agents {
		if a.Id == id {
			return a
		}
	}
	return nil
}

// Get all agents in the environment
func (e *Environnement) GetAllAgents() []*common.Agent {
	return e.Agents
}

func (e *Environnement) Do() {}

func NewEnvironnement(width, height int) *Environnement {
	g := grid.NewGrid(width, height)
	return &Environnement{
		Grid:      &g,
		Agents:    []*common.Agent{},
		Buildings: []*common.Building{},
	}
}
