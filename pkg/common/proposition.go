package common

import (
	"encoding/json"
	"math/rand"
)

// * PropositionKind represents different kinds of propositions in the simulation.
type PropositionKind int

const (
	PropositionKindBuild PropositionKind = iota
)

// * Proposition represents a proposal to an agent to build a certain type of building.
type Proposition struct {
	Id           int
	BuildingType Building
	Kind         PropositionKind
	Coords       Position
}

type PropositionTurn struct {
	Step            int
	PropositionStep int
	Proposition     Proposition
	Objections      []Objection
}

func (pt PropositionTurn) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Proposition Proposition `json:"proposition"`
		Objections  []Objection `json:"objections"`
	}{
		Proposition: pt.Proposition,
		Objections:  pt.Objections,
	})
}

func (p Proposition) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Id           int             `json:"id"`
		BuildingType Building        `json:"building_type"`
		Kind         PropositionKind `json:"kind"`
		Coords       Position        `json:"coords"`
	}{
		Id:           p.Id,
		BuildingType: p.BuildingType,
		Kind:         p.Kind,
		Coords:       p.Coords,
	})
}

func CreateRandomProposition(
	id int,
	env EnvironnementForAgent,
	clock *DayTimeClock,
	randSource *rand.Rand,
) *Proposition {
	// Only create propositions during daytime (6 AM to 6 PM)
	if !clock.IsDaytime() {
		return nil
	}

	// Randomly select a building type
	buildingTypes := []BuildingType{SchoolBuild, HospitalBuild, FactoryBuild, HomeBuild}
	selectedType := buildingTypes[randSource.Intn(len(buildingTypes))]

	// Randomly select free coordinates
	x := randSource.Intn(env.GetWidth())
	y := randSource.Intn(env.GetHeight())
	for !env.IsSpotFree(Position{X: x, Y: y}) {
		x = randSource.Intn(env.GetWidth())
		y = randSource.Intn(env.GetHeight())
	}

	// Return the new proposition
	return &Proposition{
		Id: id,
		BuildingType: Building{
			Type:     selectedType,
			Position: Position{X: x, Y: y},
			New:      true,
		},
		Kind:   PropositionKindBuild,
		Coords: Position{X: x, Y: y},
	}
}

func LogProposition(p Proposition) {
	// fmt.Printf("Proposition(Id: %d, Kind: %v, BuildingType: %s, Coords: (%d,%d))\n",
	// 	p.Id, p.Kind, string(p.BuildingType.Type), p.Coords.X, p.Coords.Y)
}
