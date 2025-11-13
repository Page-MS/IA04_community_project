package simulation

import "encoding/json"

type SimulationInt struct {
	Environnement *Environnement
}

func NewSimulation(width, height int) SimulationInt {
	return SimulationInt{
		Environnement: NewEnvironnement(width, height),
	}
}

// Start begins the simulation by starting all agent loops.
func (s *SimulationInt) Start() {
	if s.Environnement == nil {
		return
	}
	s.Environnement.StartAgents()
}

// Stop stops all running agents.
func (s *SimulationInt) Stop() {
	if s.Environnement == nil {
		return
	}
	for _, a := range s.Environnement.GetAllAgents() {
		a.Stop()
	}
}

// Pause pauses the simulation
func (s *SimulationInt) Pause() {
	// Implementation for pausing the simulation
}

// Resume resumes the simulation
func (s *SimulationInt) Resume() {
	// Implementation for resuming the simulation
}

// Step steps through the simulation
func (s *SimulationInt) Step() {
	// Implementation for stepping through the simulation
}

// GetState returns the simulation state
func (s *SimulationInt) GetState() *Simulation {
	return &Simulation{
		Environnement: *s.Environnement,
	}
}

// MarshalJSON marshals the simulation to JSON
func (s *SimulationInt) MarshalJSON() ([]byte, error) {
	grid, _ := json.Marshal(s.Environnement.Grid)
	agents, _ := json.Marshal(s.Environnement.Agents)
	build, _ := json.Marshal(s.Environnement.Buildings)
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

type Simulation struct {
	Environnement Environnement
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
