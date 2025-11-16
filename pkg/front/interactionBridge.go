package front

import simulation "IA04/simulation/pkg/simulation"

type Simulation interface {
	Pause()
	Resume()
	Step()
	Stop()
	GetState() simulation.State
	GetSim() *simulation.Simulation
	MarshalJSON() ([]byte, error)
}

type InteractionBridge struct {
	simulation *Simulation
}

func NewInteractionBridge(sim Simulation) *InteractionBridge {
	return &InteractionBridge{
		simulation: &sim,
	}
}
