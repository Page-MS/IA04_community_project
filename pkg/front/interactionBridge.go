package front

import simulation "IA04/simulation/pkg/simulation"

type Simulation interface {
	Pause()
	Resume()
	Step()
	GetState() *simulation.Simulation
	MarshalJSON() ([]byte, error)
}

type InteractionBridge struct {
	simulation Simulation
}

func NewInteractionBridge(sim Simulation) *InteractionBridge {
	return &InteractionBridge{
		simulation: sim,
	}
}
