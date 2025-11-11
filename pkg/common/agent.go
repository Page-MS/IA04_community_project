package common

// Represents the environment as perceived by an agent
type EnvironnementForAgent interface {
	Do()
	GetAllAgents() []*Agent
	Move(agent *Agent, toX, toY int) bool
}

import (
	"fmt"
	"math/rand"
)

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

func (a *Agent) computeProbabilityToMakeAnObjection(proposition Proposition) float64 {
	return 0
}

func (a *Agent) emitObjection() {}

func (a *Agent) Decide() {
	var proposition = Proposition{1, "School", 0}
	var probabilityToMakeAnObjection = a.computeProbabilityToMakeAnObjection(proposition)
	var tirage = rand.Float64()
	if tirage > probabilityToMakeAnObjection {
		fmt.Printf("Objection emited by %s", a.Id)
		a.emitObjection()
	}
}

func (a *Agent) Act(e *EnvironnementForAgent) {}
