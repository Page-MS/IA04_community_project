package simulation

import (
	"encoding/json"
)

type Simulation struct {
	Environnement Environnement
}

func NewSimulation(width, height int) Simulation {
	return Simulation{
		Environnement: *NewEnvironnement(width, height),
	}
}

func (sim *Simulation) Pause() {
	// Implementation for pausing the simulation
}

func (sim *Simulation) Resume() {
	// Implementation for resuming the simulation
}

func (sim *Simulation) Step() {
	// Implementation for stepping through the simulation
}

func (sim *Simulation) GetState() *Simulation {
	return sim
}

func (sim *Simulation) MarshalJSON() ([]byte, error) {
	env, _ := json.Marshal(sim.Environnement)
	return json.Marshal(struct {
		Env json.RawMessage `json:"env"`
	}{
		Env: env,
	})
}
