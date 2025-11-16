package simulation

import (
	"encoding/json"
)

type Simulation struct {
	Environnement *Environnement
}

func NewSimulation(width, height int) *Simulation {
	return &Simulation{
		Environnement: NewEnvironnement(width, height),
	}
}

// Start begins the simulation by starting all agent loops.
func (s *Simulation) Start() {
	if s.Environnement == nil {
		return
	}
	s.Environnement.StartAgents()
}

// Stop stops all running agents.
func (s *Simulation) Stop() {
	if s.Environnement == nil {
		return
	}
	for _, a := range s.Environnement.GetAllAgents() {
		a.Stop()
	}
}

// Pause pauses the simulation
func (s *Simulation) Pause() {
	// Implementation for pausing the simulation
}

// Resume resumes the simulation
func (s *Simulation) Resume() {
	// Implementation for resuming the simulation
}

// Step steps through the simulation
func (s *Simulation) Step() {
	// Implementation for stepping through the simulation
}

// GetState returns the simulation state
func (s *Simulation) GetState() *Simulation {
	return &Simulation{
		Environnement: s.Environnement,
	}
}

// MarshalJSON marshals the simulation to JSON
func (s *Simulation) MarshalJSON() ([]byte, error) {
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
