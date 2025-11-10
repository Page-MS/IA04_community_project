package simulation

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
