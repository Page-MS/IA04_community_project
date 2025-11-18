package common

import (
	"fmt"
	"math/rand"
	"time"
)

// Represents the environment as perceived by an agent
type EnvironnementForAgent interface {
	Move(newPos Position) bool
	GetPosition() (Position, bool)
	// GetPositionOf(agentId AgentId) (Position, bool)
	GetAllAgents() []*Agent
	// GetAllBuildings() []*Building
	GetWidth() int
	GetHeight() int

	// # Ideas for future methods
	// * Get nearby entities * //
	// --
	// * Get agents within a certain radius * //
	// --
	// * Proposal management methods * //
	// GetCurrentProposal() (current *Proposal) | nil
	// -> More of a struct that exposes some methods to get infos but not modify it
	// GetProposalsHistory() []Proposal
	// GetObjectionsToProposal(proposal Proposal) []Objection
	// other...
	// MakeProposal(proposal Proposal)
	// MakeObjectionToCurrentProposal()
}

type AgentId string

type Agent struct {
	Id     AgentId
	Name   string
	Traits []Trait
	Mood   Mood
	stopCh chan struct{}
	pos    *Position
	// Objection Stuct here
	// Home pointer here
	// Workplace pointer here
}

/** PUBLIC METHODS **/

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

func (a *Agent) Percept(e EnvironnementForAgent) {
	pos, ok := e.GetPosition()
	if ok {
		a.pos = &pos
	}
}

func (a *Agent) Decide() {
	var proposition = Proposition{
		Id:           1,
		BuildingType: Building{Type: BuildingTypeSchool},
		Kind:         PropositionKindBuild,
	}
	var probabilityToMakeAnObjection = a.computeProbabilityToMakeAnObjection(proposition)
	var tirage = rand.Float64()
	if tirage <= probabilityToMakeAnObjection {
		// fmt.Printf("Objection emited by %s \n", a.Id)
		a.emitObjection()
	}
}

func (a *Agent) Act(e EnvironnementForAgent) {
	currPos := a.pos
	if currPos == nil {
		return
	}
	// Integrate pathfinding here
	newPos := *currPos
	newPos.X += int(rand.Intn(3)) - 1 // move -1, 0 or +1 in X
	newPos.Y += int(rand.Intn(3)) - 1 // move -1, 0 or +1 in Y
	e.Move(newPos)
}

func (a *Agent) GetId() AgentId {
	return a.Id
}

/** PRIVATE METHODS **/

func (a *Agent) getTraitObjectionScore(trait Trait, proposition Proposition) float64 {
	var score float64
	buildingStats := BuildingStats[proposition.BuildingType.Type]

	traitStats := TraitStats[trait]

	for stat, valueStr := range traitStats {
		var buildingStatValue float64
		switch stat {
		case ThoughtAboutPollution:
			buildingStatValue = buildingStats[StatPollution]
		case ThoughtAboutEducation:
			buildingStatValue = buildingStats[StatEducation]
		case ThoughtAboutHealthcare:
			buildingStatValue = buildingStats[StatHealthcare]
		case ThoughtAboutProductivity:
			buildingStatValue = buildingStats[StatProductivity]
		default:
			continue
		}
		var value float64
		fmt.Sscanf(valueStr, "%f", &value)
		score += value * buildingStatValue / 100.0
	}
	//fmt.Printf("Trait %s gives score %f\n", trait, score)
	return score
}

func (a *Agent) computeProbabilityToMakeAnObjection(proposition Proposition) float64 {
	var score float64
	for _, i := range a.Traits {
		score += a.getTraitObjectionScore(i, proposition)
	}
	if score < 0.0 {
		return 0.0
	}
	score = score / float64(len(a.Traits))
	//fmt.Printf("Total objection score for agent %s is %f\n", a.Id, score)
	return score
}

func (a *Agent) emitObjection() {}
