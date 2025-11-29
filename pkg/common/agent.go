package common

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"time"
)

// Represents the environment as perceived by an agent
type EnvironnementForAgent interface {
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

// Définir les professions
type Profession string

const (
	ProfessionTeacher  Profession = "Teacher"
	ProfessionDoctor   Profession = "Doctor"
	ProfessionWorker   Profession = "FactoryWorker"
	ProfessionResident Profession = "Resident"
)

// GetProfessionBuildingMap retourne l'association entre une profession et le type de bâtiment correspondant.
func GetProfessionBuildingMap() map[Profession]BuildingType {
	return map[Profession]BuildingType{
		ProfessionTeacher:  BuildingTypeSchool,
		ProfessionDoctor:   BuildingTypeHospital,
		ProfessionWorker:   BuildingTypeFactory,
		ProfessionResident: BuildingTypeHome,
	}
}

type Agent struct {
	Id          AgentId
	Name        string
	Traits      []Trait
	Mood        Mood
	stopCh      chan struct{}
	objectionCh chan Objection

	Path       []Position // chemin calculé
	PathIndex  int        // position actuelle dans le chemin
	Profession Profession

	NbAgentsPerçus int
	AgentsCroises  []*Agent

	willObject                   bool
	probabilityToMakeAnObjection float64
	CurrentSimulationProposition Proposition
	objection                    Objection
	pos                          *Position

	Home *Building
	Work *Building
}

/** PUBLIC METHODS **/

func (a *Agent) MarshalJSON() ([]byte, error) {
	agtCroises := []AgentId{}
	for _, agt := range a.AgentsCroises {
		agtCroises = append(agtCroises, agt.Id)
	}
	agentJSON := struct {
		Id            AgentId    `json:"id"`
		Name          string     `json:"name"`
		Traits        []Trait    `json:"traits"`
		Mood          Mood       `json:"mood"`
		Profession    Profession `json:"profession"`
		AgentsCroises []AgentId  `json:"agents_croises,omitempty"`
	}{
		Id:            a.Id,
		Name:          a.Name,
		Traits:        a.Traits,
		Mood:          a.Mood,
		Profession:    a.Profession,
		AgentsCroises: agtCroises,
	}
	return json.Marshal(agentJSON)
}

// Start launches a goroutine running the percept->decide->act loop for the agent.
// It returns immediately. Use Stop() to end the loop.
func (a *Agent) Start(e EnvironnementForAgent) {
	if a.stopCh != nil {
		// already running
		return
	}
	a.stopCh = make(chan struct{})
	a.objectionCh = make(chan Objection, 1)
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
	// We note the list of all of the agents near us in AgentsCroises
	a.AgentsCroises = e.GetAgentsNearPosition(pos, 2)
	a.NbAgentsPerçus = len(a.AgentsCroises)
	// fmt.Printf("Agent %s perceived %d agents nearby.\n", a.Id, a.NbAgentsPerçus)
}

// Decide processes the agent's decision-making logic
func (a *Agent) Decide() {
	a.probabilityToMakeAnObjection = a.computeProbabilityToMakeAnObjection(a.CurrentSimulationProposition)
	var tirage = rand.Float64()
	if tirage <= a.probabilityToMakeAnObjection {
		a.willObject = true
		//fmt.Printf("/////////////////////////////////////////////////////////// Will object: %s \n", a.Id)
		go func() {
			a.objection = a.decideObjection(a.CurrentSimulationProposition)
			// Send objection through channel
			select {
			case a.objectionCh <- a.objection:
				fmt.Printf("Agent %s sent objection\n", a.Id)
			default:
				//fmt.Printf("Agent %s: objection channel full, skipping\n", a.Id)
			}
		}()

	}
}

// Agent comportement
func (a *Agent) Act(e EnvironnementForAgent) {
	currentPos, ok := e.GetPositionOf(a.Id)
	// Affichage des infos agents

	/* homeType := "None"
	if GetHomeBuildingForAgent(a) != nil {
		homeType = string(GetHomeBuildingForAgent(a).Type)
	}

	workType := "None"
	if GetWorkBuildingForAgent(a) != nil {
		workType = string(GetWorkBuildingForAgent(a).Type)
	}

	/* fmt.Printf("👤 %s (%s) | 🏠 Home: %s | 🏢 Work: %s\n",
		a.Id,
		a.Profession,
		homeType,
		workType,
	) */

	if !ok {
		fmt.Println("❌ Impossible d'obtenir la position de", a.Id)
		return
	}

	// Vérifier si agent est déjà arrivé
	buildingType, ok := GetProfessionBuildingMap()[a.Profession]
	if !ok {
		fmt.Println("❌ Profession inconnue pour l'agent", a.Id)
		return
	}

	destination, ok := e.GetBuildingPosition(buildingType)
	if !ok {
		fmt.Println("❌ Impossible de trouver le bâtiment pour", a.Id)
		return
	}

	if currentPos == destination {
		// debugLog("Agent %s est déjà arrivé à destination (%v). Aucun nouveau chemin.", a.Id, destination)
		a.Path = nil
		return
	}

	// Si pas encore de chemin ou chemin terminé → recalcul
	if len(a.Path) == 0 || a.PathIndex >= len(a.Path) {
		// debugLog("Agent %s recalcul du chemin %v -> %v", a.Id, currentPos, destination)
		a.Path = AStar(currentPos, destination, e, a.Id)
		a.PathIndex = 0
		if a.Path == nil {
			//debugLog("Agent %s : aucun chemin trouvé", a.Id)
			return
		}
	}

	// Déplacement
	if a.PathIndex < len(a.Path) {
		nextPos := a.Path[a.PathIndex]
		if e.Move(nextPos) {
			a.PathIndex++
		} else {
			//debugLog("Agent %s bloqué à %v, recalcul du chemin", a.Id, nextPos)
			a.Path = nil
		}
	}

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

func (a *Agent) computeProbabilityToMakeAnObjection(proposition Proposition) float64 {
	var score float64
	for _, i := range a.Traits {
		score += a.getTraitObjectionScore(i, proposition)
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

// GetObjectionChannel returns the objection channel for this agent
func (a *Agent) GetObjectionChannel() <-chan Objection {
	return a.objectionCh
}
func (a *Agent) decideObjection(proposition Proposition) Objection {
	// logProposition(proposition)
	var objection = Objection{
		Id:                  ObjectionId(a.Id),
		PropositionInitiale: proposition,
		AgentId:             a.Id,
	}

	// Available building types to choose from
	buildingTypes := []BuildingType{BuildingTypeSchool, BuildingTypeHospital, BuildingTypeFactory}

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
		newObjectionScore := a.computeProbabilityToMakeAnObjection(newProposition)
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
		newObjectionScore = a.computeProbabilityToMakeAnObjection(newProposition)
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

func GetHomeBuildingForAgent(agent *Agent) *Building {
	return agent.Home
}

func GetWorkBuildingForAgent(agent *Agent) *Building {
	return agent.Work
}
