package simulation

import (
	com "IA04/simulation/pkg/common"
	"IA04/simulation/pkg/grid"
	"encoding/json"
)

// Concrete implementation of the environment
type Environnement struct {
	Grid   *grid.Grid
	Agents []*com.Agent
	// Env keep track of contructed buildings, grid only have a reference to them
	Buildings []*com.Building
	Positions map[com.AgentId]com.Position
}

// Add an agent to the environment
// TODO: check for duplicates
func (e *Environnement) AddAgent(agent *com.Agent, pos com.Position) {
	e.Agents = append(e.Agents, agent)
	e.Grid.AddAgentToCell(pos, agent)
}

// Create an EnvironnementForAgent for a specific agent
// This way, each agent gets its own view of the environment
func (e *Environnement) envForAgentFactory(agent *com.Agent) com.EnvironnementForAgent {
	return &EnvForAgent{
		Env:   e,
		Agent: agent,
	}
}

func (e *Environnement) StartAgents() {
	for _, agent := range e.Agents {
		envForAgent := e.envForAgentFactory(agent)
		// start each agent's percept->decide->act loop, passing the environment
		agent.Start(envForAgent)
	}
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

func (e *Environnement) Do() {}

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
func NewEnvironnement(width, height int) *Environnement {
	g := grid.NewGrid(width, height)
	return &Environnement{
		Grid:      &g,
		Agents:    []*com.Agent{},
		Buildings: []*com.Building{},
		Positions: make(map[com.AgentId]com.Position),
	}
}

func IsSpotFree(env *Environnement, pos com.Position) bool {
	cell, ok := env.Grid.GetCell(pos)
	if !ok {
		return false
	}
	return cell.GetBuilding() == nil
}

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
	positions, err := json.Marshal(env.Positions)
	if err != nil {
		return nil, err
	}
	return json.Marshal(struct {
		Grid      json.RawMessage `json:"grid"`
		Agents    json.RawMessage `json:"agents"`
		Build     json.RawMessage `json:"buildings"`
		Positions json.RawMessage `json:"positions"`
	}{
		Grid:      grid,
		Agents:    agents,
		Build:     build,
		Positions: positions,
	})
}

// Renvoie la position d'un agent par son ID
func (e *Environnement) GetAgentPositionById(agentId com.AgentId) (com.Position, bool) {
	pos, ok := e.Positions[agentId]
	return pos, ok
}

// Indique tout les agents sur une case
func (e *Environnement) GetAgentsAtPosition(pos com.Position) []*com.Agent {
	cell, ok := e.Grid.GetCell(pos)
	if ok {
		return cell.GetAgentsOnCell()
	}
	return nil
}
