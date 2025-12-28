package common

import (
	"encoding/json"
	"fmt"
	"math/rand"
)

// Represents the environment as perceived by an agent
type EnvironnementForAgent interface {
	GetDayTimeClock() *DayTimeClock
	TreeAtPos(pos Position) bool
	Move(newPos Position) bool
	GetPosition() (Position, bool)
	GetPositionOf(agentId AgentId) (Position, bool)
	GetAllAgents() []*Agent
	// GetAllBuildings() []*Building
	GetWidth() int
	GetHeight() int
	GetBuildingPosition(buildType BuildingType) (Position, bool)
	GetAgentsNearPosition(pos Position, radius int) []*Agent
	IsSpotFree(pos Position) bool

	// # Ideas for future methods
	// * Get nearby entities * //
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

const (
	Teacher  Profession = "Teacher"
	Doctor   Profession = "Doctor"
	Worker   Profession = "FactoryWorker"
	Resident Profession = "Resident"
)

type Agent struct {
	Id          AgentId
	Name        string
	Traits      []Trait
	Mood        Mood
	stopCh      chan struct{}              // Channel to signal the agent loop to stop
	ActCh       chan EnvironnementForAgent // Channel to signal that an action can be performed
	objectionCh chan Objection

	Path       []Position // chemin calculé
	PathIndex  int        // position actuelle dans le chemin
	Profession Profession

	NbAgentsPerçus int
	AgentsCroises  []*Agent

	willObject                   bool
	probabilityToMakeAnObjection float64
	AnnoyanceLevel               float64
	CurrentSimulationProposition Proposition
	objection                    Objection
	pos                          *Position

	Home *Building
	Work *Building

	WorkStartHour int
	WorkEndHour   int

	GoingToWork bool
	Alive       bool

	LastBuildingChangeDay int
}

/** PUBLIC METHODS **/

// Start launches a goroutine running the percept->decide->act loop for the agent.
// It returns immediately. Use Stop() to end the loop.
func (a *Agent) Start() {
	// already running
	if a.stopCh != nil {
		return
	}
	a.stopCh = make(chan struct{})
	a.objectionCh = make(chan Objection, 1)
	a.ActCh = make(chan EnvironnementForAgent, 1)
	go func() {
		for {
			select {
			case e := <-a.ActCh:
				a.Percept(e)
				a.Decide(e)
				a.Act(e)
			case <-a.stopCh:
				return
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

	// Mettre à jour la destination selon l’heure/jour
	a.UpdateDestination(e.GetDayTimeClock())

	// Note Nearby agents
	a.AgentsCroises = e.GetAgentsNearPosition(pos, 2)
	a.NbAgentsPerçus = len(a.AgentsCroises)
}

// Decide processes the agent's decision-making logic
func (a *Agent) Decide(e EnvironnementForAgent) {

	if !a.Alive {
		return
	}

	a.probabilityToMakeAnObjection = a.computeProbabilityToMakeAnObjection(a.CurrentSimulationProposition, e)
	var tirage = rand.Float64()
	if tirage <= a.probabilityToMakeAnObjection {
		a.willObject = true
		go func() {
			a.objection = a.decideObjection(a.CurrentSimulationProposition, e)

			// TODO: refacto avec un select + timeout
			select {
			case a.objectionCh <- a.objection:
				fmt.Printf("Agent %s sent objection\n", a.Id)
			default:

			}
		}()

	}
}

// Agent comportement
func (a *Agent) Act(e EnvironnementForAgent) {
	var destination Position

	if !a.Alive {
		return
	}

	// Utiliser le flag GoingToWork (mis à jour dans Decide)
	if a.GoingToWork {
		if a.Work == nil {
			return
		}
		destination = a.Work.Position
	} else {
		if a.Home == nil {
			return
		}
		destination = a.Home.Position
	}

	currentPos, ok := e.GetPositionOf(a.Id)
	if !ok {
		return
	}

	// Si déjà à destination → effacer le chemin
	if currentPos == destination {
		a.Path = nil
		return
	}

	// Si chemin vide ou terminé → recalcul
	if len(a.Path) == 0 || a.PathIndex >= len(a.Path) {
		a.Path = AStar(currentPos, destination, e, a.Id)
		a.PathIndex = 0
		if a.Path == nil {
			return
		}
	}

	// Déplacement
	nextPos := a.Path[a.PathIndex]
	if e.Move(nextPos) {
		a.PathIndex++
	} else {
		a.Path = nil
	}
}

func (a *Agent) LeaveSimulation() {
	if !a.Alive {
		return
	}

	a.Alive = false
	a.Stop() // stop la goroutine
	fmt.Printf("❌ Agent %s left the simulation\n", a.Id)
}

func (a *Agent) ProcessThatPropositionWasAccepted() {
	a.AnnoyanceLevel += a.probabilityToMakeAnObjection
	switch {
	case a.AnnoyanceLevel < 0.25:
		a.Mood = Happy
		a.AnnoyanceLevel *= 0.5
	case a.AnnoyanceLevel < 0.5:
		a.Mood = Neutral
		a.AnnoyanceLevel *= 0.75
	case a.AnnoyanceLevel < 0.75:
		a.Mood = Sad
		a.AnnoyanceLevel *= 0.9
	case a.AnnoyanceLevel >= 1:
		a.LeaveSimulation()
	default:
		a.Mood = Angry
	}

}

// Set the "GoingToWork" flag based on the current time in the clock
// Weekends: stay home
// Weekdays: morning -> work, evening -> home
func (a *Agent) UpdateDestination(clock *DayTimeClock) {
	hour := clock.GetCurrentHour()

	// Week-end → maison
	if clock.IsWeekend() {
		a.GoingToWork = false
		return
	}

	// Horaires propres à chaque agent
	if hour >= a.WorkStartHour && hour < a.WorkEndHour {
		a.GoingToWork = true
	} else {
		a.GoingToWork = false
	}
}

/* PUBLIC GETTERS */

func (a *Agent) GetId() AgentId {
	return a.Id
}
func (a *Agent) GetHomeBuilding() *Building {
	return a.Home
}
func (a *Agent) GetWorkBuilding() *Building {
	return a.Work
}

// GetObjectionChannel returns the objection channel for this agent
func (a *Agent) GetObjectionChannel() <-chan Objection {
	return a.objectionCh
}

/** PRIVATE METHODS **/

func (a *Agent) getTraitObjectionScore(trait Trait, proposition Proposition, e EnvironnementForAgent) float64 {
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
	// if the cell currently have a tree, we add the inverse of the values of the tree because it will be removed
	cellHasTree := e.TreeAtPos(proposition.Coords)
	if cellHasTree {
		treeStats := BuildingStats[TreeBuild]
		for stat, valueStr := range traitStats {
			var treeStatValue float64
			switch stat {
			case ThoughtAboutPollution:
				treeStatValue = treeStats[StatPollution]
			case ThoughtAboutEducation:
				treeStatValue = treeStats[StatEducation]
			case ThoughtAboutHealthcare:
				treeStatValue = treeStats[StatHealthcare]
			case ThoughtAboutProductivity:
				treeStatValue = treeStats[StatProductivity]
			default:
				continue
			}
			var value float64
			fmt.Sscanf(valueStr, "%f", &value)
			score -= value * treeStatValue / 100.0
		}
	}

	// Ponderate score by closeness to the agent
	// The closer the proposition is, the higher the score
	var distance float64 = 1.0

	// Handle home distance
	if a.Home != nil {
		dx := float64(proposition.Coords.X - a.Home.Position.X)
		dy := float64(proposition.Coords.Y - a.Home.Position.Y)
		distanceHome := (dx*dx + dy*dy)
		if distanceHome < 1.0 {
			distanceHome = 1.0
		}
		distance = distanceHome
	}

	// For work
	if a.Work != nil {
		dx := float64(proposition.Coords.X - a.Work.Position.X)
		dy := float64(proposition.Coords.Y - a.Work.Position.Y)
		distanceWork := (dx*dx + dy*dy)
		if distanceWork < 1.0 {
			distanceWork = 1.0
		}
		// Use minimum distance if both home and work exist
		if a.Home != nil {
			distance = min(distance, distanceWork)
		} else {
			distance = distanceWork
		}
	}

	score = score / distance
	//fmt.Printf("Trait %s gives score %f\n", trait, score)
	return score
}

func (a *Agent) computeProbabilityToMakeAnObjection(proposition Proposition, e EnvironnementForAgent) float64 {
	var score float64
	for _, i := range a.Traits {
		score += a.getTraitObjectionScore(i, proposition, e)
	}
	if score < 0.0 {
		return 0.0
	}
	score = score / float64(len(a.Traits))
	// Influenced by the mean of the probability to object of nearby agents
	// fmt.Printf("Total objection score before taking into account nearby agents for agent %s is %f\n", a.Id, score)
	if a.NbAgentsPerçus > 0 {
		var nearbyScore float64
		for _, other := range a.AgentsCroises {
			nearbyScore += other.probabilityToMakeAnObjection
		}
		nearbyScore = nearbyScore / float64(a.NbAgentsPerçus)
		score = (score + nearbyScore)
	}
	// fmt.Printf("Total objection score for agent %s is %f\n", a.Id, score)
	return score
}

func (a *Agent) decideObjection(proposition Proposition, e EnvironnementForAgent) Objection {
	// logProposition(proposition)
	var objection = Objection{
		Id:                  ObjectionId(a.Id),
		PropositionInitiale: proposition,
		AgentId:             a.Id,
	}

	// Available building types to choose from
	buildingTypes := []BuildingType{SchoolBuild, HospitalBuild, FactoryBuild}

	var objectionScore = a.probabilityToMakeAnObjection
	// We check if changing a component of the proposition lower enough the probability to make an objection
	for objectionScore >= a.probabilityToMakeAnObjection {
		// We try to change the building type then the coords and we see which one lower the most the objection score
		newBuildingType := buildingTypes[rand.Intn(len(buildingTypes))]
		newProposition := Proposition{
			Id:           proposition.Id,
			BuildingType: Building{Type: newBuildingType},
			Kind:         proposition.Kind,
			Coords:       proposition.Coords,
		}
		newObjectionScore := a.computeProbabilityToMakeAnObjection(newProposition, e)
		// fmt.Printf("Agent %s: New objection score after changing building type: %f\n", a.Id, newObjectionScore)
		if newObjectionScore < objectionScore {
			objectionScore = newObjectionScore
			objection.PropositionNouvelle = newProposition
			a.probabilityToMakeAnObjection = objectionScore
			// logProposition(objection.PropositionNouvelle)
		}
		newCoords := Position{
			X: rand.Intn(10),
			Y: rand.Intn(10),
		}
		newProposition = Proposition{
			Id:           proposition.Id,
			BuildingType: proposition.BuildingType,
			Kind:         proposition.Kind,
			Coords:       newCoords,
		}
		newObjectionScore = a.computeProbabilityToMakeAnObjection(newProposition, e)
		// fmt.Printf("Agent %s: New objection score after changing coords: %f\n", a.Id, newObjectionScore)
		if newObjectionScore < objectionScore {
			objectionScore = newObjectionScore
			objection.PropositionNouvelle = newProposition
			a.probabilityToMakeAnObjection = objectionScore
			// logProposition(objection.PropositionNouvelle)
		}

	}

	return objection
}

/* JSON Marshalling */
func (a *Agent) MarshalJSON() ([]byte, error) {
	agtCroises := []AgentId{}
	for _, agt := range a.AgentsCroises {
		agtCroises = append(agtCroises, agt.Id)
	}
	agentJSON := struct {
		Id             AgentId    `json:"id"`
		Name           string     `json:"name"`
		Traits         []Trait    `json:"traits"`
		Mood           Mood       `json:"mood"`
		Profession     Profession `json:"profession"`
		AgentsCroises  []AgentId  `json:"agents_croises,omitempty"`
		Home           *Building  `json:"home,omitempty"`
		Work           *Building  `json:"work,omitempty"`
		AnnoyanceLevel float64    `json:"annoyance_level,omitempty"`
	}{
		Id:             a.Id,
		Name:           a.Name,
		Traits:         a.Traits,
		Mood:           a.Mood,
		Profession:     a.Profession,
		AgentsCroises:  agtCroises,
		Home:           a.Home,
		Work:           a.Work,
		AnnoyanceLevel: a.AnnoyanceLevel,
	}
	return json.Marshal(agentJSON)
}

// GetCurrentPosition retourne la position actuelle de l'agent
func (a *Agent) GetCurrentPosition() (Position, bool) {
	if a.pos == nil {
		return Position{}, false
	}
	return *a.pos, true
}
