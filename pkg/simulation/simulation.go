package simulation

import (
	env "IA04/simulation/pkg/simulation/env"
	"encoding/json"
	"fmt"
	"time"
	com "IA04/simulation/pkg/common"
)

type State string

const (
	Running State = "running"
	Paused  State = "paused"
	Stopped State = "stopped"
)

var AllStates = []State{
	Running,
	Paused,
	Stopped,
}

type Simulation struct {
	State         State
	Environnement *env.Environnement
}

func NewSimulation(width, height int) *Simulation {
	return &Simulation{
		Environnement: env.NewEnvironnement(width, height),
	}
}

// Start begins the simulation by starting all agent loops.
func (s *Simulation) Start() {
	if s.Environnement == nil {
		return
	}
	s.Environnement.StartAgents()
	s.State = Running
	fmt.Println("Simulation started with", len(s.Environnement.GetAllAgents()), "agents.")

	// Boucle principale de simulation
    go func() {
        for s.State == Running {
            // Afficher le temps
            fmt.Printf("📅 Jour %d - 🕒 Heure %d\n", com.GlobalClock.Day, com.GlobalClock.Hour)

            time.Sleep(500 * time.Millisecond) // même tick que ton clock
        }
    }()
}

// Stop stops all running agents.
func (s *Simulation) Stop() {
	if s.Environnement == nil {
		return
	}
	for _, a := range s.Environnement.GetAllAgents() {
		a.Stop()
	}
	s.State = Stopped
	fmt.Println("Simulation stopped.")
}

// Pause pauses the simulation
func (s *Simulation) Pause() {
	// Implementation for pausing the simulation
	s.State = Paused
}

// Resume resumes the simulation
func (s *Simulation) Resume() {
	s.State = Running
	// Implementation for resuming the simulation
}

// Step steps through the simulation
func (s *Simulation) Step() {
	// Implementation for stepping through the simulation
}

func (s *Simulation) GetState() State {
	return s.State
}

// returns the simulation state
func (s *Simulation) GetSim() *Simulation {
	return &Simulation{
		Environnement: s.Environnement,
	}
}

// MarshalJSON marshals the simulation to JSON
func (s *Simulation) MarshalJSON() ([]byte, error) {
	grid, err := json.Marshal(s.Environnement.Grid)
	if err != nil {
		return nil, err
	}
	agents, err := json.Marshal(s.Environnement.Agents)
	if err != nil {
		return nil, err
	}
	build, err := json.Marshal(s.Environnement.Buildings)
	if err != nil {
		return nil, err
	}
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
