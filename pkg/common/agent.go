package common

// Represents the environment as perceived by an agent
type EnvironnementForAgent interface {
	Do()
	GetAllAgents() []*Agent
	Move(agent *Agent, toX, toY int) bool
}

type AgentInt interface {
	Percept(e *EnvironnementForAgent)
	Decide()
	Act(e *EnvironnementForAgent)
}

type AgentId string

type Agent struct {
	Id     AgentId
	Name   string
	Traits []Trait
	Mood   Mood
}

func (a *Agent) Percept(e *EnvironnementForAgent) {}

func (a *Agent) Decide() {}

func (a *Agent) Act(e *EnvironnementForAgent) {}
