package common

// import (
// 	"fmt"
// )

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

// func logProposition(p Proposition) {
// 	fmt.Printf("Proposition(Id: %d, Kind: %v, BuildingType: %s, Coords: (%d,%d))\n",
// 		p.Id, p.Kind, string(p.BuildingType.Type), p.Coords.X, p.Coords.Y)
// }
