package simulation

// Manage the environment and its agents
type EnvironnementInt interface {
	AddAgent(agent *Agent)
	RemoveAgent(agent *Agent)
	GetAgentById(id string) *Agent
	GetAllAgents() []*Agent
}

// Represents the environment as perceived by an agent
type EnvironnementForAgent interface {
	Do()
	GetAllAgents() []*Agent
}

// Concrete implementation of the environment
type Environnement struct {
	Agents []*Agent
}

// Add an agent to the environment
// TODO: check for duplicates
func (e *Environnement) AddAgent(agent *Agent) {
	e.Agents = append(e.Agents, agent)
}

// Remove an agent from the environment
// TODO: manage not found case
func (e *Environnement) RemoveAgent(agent *Agent) {
	for i, a := range e.Agents {
		if a.Id == agent.Id {
			e.Agents = append(e.Agents[:i], e.Agents[i+1:]...)
			break
		}
	}
}

// Get an agent by its ID
// TODO: manage not found case
func (e *Environnement) GetAgentById(id AgentId) *Agent {
	for _, a := range e.Agents {
		if a.Id == id {
			return a
		}
	}
	return nil
}

// Get all agents in the environment
func (e *Environnement) GetAllAgents() []*Agent {
	return e.Agents
}

func (e *Environnement) Do() {}
