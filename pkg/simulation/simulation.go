package simulation

import "encoding/json"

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
	grid, _ := json.Marshal(sim.Environnement.Grid)
	agents, _ := json.Marshal(sim.Environnement.Agents)
	build, _ := json.Marshal(sim.Environnement.Buildings)
	return json.Marshal(struct {
		Grid   json.RawMessage `json:"grid"`
		Agents json.RawMessage `json:"agents"`
		Build  json.RawMessage `json:"buildings"`
	}{
		Grid:   grid,
		Agents: agents,
		Build:  build,
	})
}
