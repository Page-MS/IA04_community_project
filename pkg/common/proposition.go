package common

import (
	"fmt"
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

func CreateRandomProposition(id int, env EnvironnementForAgent) Proposition {
	//select a building type randomly
	buildingType := []BuildingType{BuildingTypeSchool, BuildingTypeHospital, BuildingTypeFactory, BuildingTypeHome}
	randIndex := rand.Intn(len(buildingType))
	selectedType := buildingType[randIndex]

	//select random coordinates
	x := rand.Intn(env.GetWidth())  // assuming grid width is 20
	y := rand.Intn(env.GetHeight()) // assuming grid height is 20
	for !env.IsSpotFree(Position{X: x, Y: y}) {
		x = rand.Intn(env.GetWidth())
		y = rand.Intn(env.GetHeight())
	}
	return Proposition{
		Id: id,
		BuildingType: Building{
			Type:     selectedType,
			Position: Position{X: x, Y: y},
		},
		Kind:   PropositionKindBuild,
		Coords: Position{X: x, Y: y},
	}
}

func LogProposition(p Proposition) {
	fmt.Printf("Proposition(Id: %d, Kind: %v, BuildingType: %s, Coords: (%d,%d))\n",
		p.Id, p.Kind, string(p.BuildingType.Type), p.Coords.X, p.Coords.Y)
}
