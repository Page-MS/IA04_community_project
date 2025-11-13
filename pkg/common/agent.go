package common

import (
	"fmt"
	"math/rand"
	"time"
)

// Represents the environment as perceived by an agent
type EnvironnementForAgent interface {
	Do()
	GetAllAgents() []*Agent
	Move(agent *Agent, toX, toY int) bool
}

type AgentInt interface {
	Percept(e EnvironnementForAgent)
	Decide()
	Act(e EnvironnementForAgent)
	Start(e EnvironnementForAgent)
	Stop()
}

type AgentId string

type Agent struct {
	Id     AgentId
	Name   string
	Traits []Trait
	Mood   Mood
	stopCh chan struct{}
}

// Start launches a goroutine running the percept->decide->act loop for the agent.
// It returns immediately. Use Stop() to end the loop.
func (a *Agent) Start(e EnvironnementForAgent) {
	if a.stopCh != nil {
		// already running
		return
	}
	a.stopCh = make(chan struct{})
	go func() {
		ticker := time.NewTicker(500 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-a.stopCh:
				return
			case <-ticker.C:
				a.Percept(e)
				a.Decide()
				a.Act(e)
			}
		}
	}()
}

func (a *Agent) Stop() {
	if a.stopCh == nil {
		return
	}
	close(a.stopCh)
	a.stopCh = nil
}

func (a *Agent) Percept(e EnvironnementForAgent) {}

func (a *Agent) computeProbabilityToMakeAnObjection(proposition Proposition) float64 {
	return 1
}

func (a *Agent) emitObjection() {}

func (a *Agent) Decide() {
	var proposition = Proposition{
		Id:           1,
		BuildingType: Building{Type: BuildingTypeSchool},
		Kind:         PropositionKindBuild,
	}
	var probabilityToMakeAnObjection = a.computeProbabilityToMakeAnObjection(proposition)
	var tirage = rand.Float64()
	if tirage <= probabilityToMakeAnObjection {
		fmt.Printf("Objection emited by %s \n", a.Id)
		a.emitObjection()
	}
}

func (a *Agent) Act(e EnvironnementForAgent) {}
