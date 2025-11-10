package simulation

type Trait string

const (
	Brave    Trait = "Brave"
	Coward   Trait = "Coward"
	Friendly Trait = "Friendly"
	Hostile  Trait = "Hostile"
)

var AllTraits = []Trait{
	Brave,
	Coward,
	Friendly,
	Hostile,
}
