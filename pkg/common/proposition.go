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

func CreateRandomProposition(id int, env EnvironnementForAgent, clock *DayTimeClock) *Proposition {
    // Get current hour
    hour := clock.GetCurrentHour()

    // Only create propositions during daytime (6 AM to 6 PM)
    if hour < 6 || hour >= 18 {
        // Return nil if it's night
        return nil
    }

    // Randomly select a building type
    buildingTypes := []BuildingType{SchoolBuild, HospitalBuild, FactoryBuild, HomeBuild}
    selectedType := buildingTypes[rand.Intn(len(buildingTypes))]

    // Randomly select free coordinates
    x := rand.Intn(env.GetWidth())
    y := rand.Intn(env.GetHeight())
    for !env.IsSpotFree(Position{X: x, Y: y}) {
        x = rand.Intn(env.GetWidth())
        y = rand.Intn(env.GetHeight())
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
	fmt.Printf("Proposition(Id: %d, Kind: %v, BuildingType: %s, Coords: (%d,%d))\n",
		p.Id, p.Kind, string(p.BuildingType.Type), p.Coords.X, p.Coords.Y)
}
