package common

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
