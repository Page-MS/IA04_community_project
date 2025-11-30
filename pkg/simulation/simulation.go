package simulation

import (
	com "IA04/simulation/pkg/common"
	env "IA04/simulation/pkg/simulation/env"
	"encoding/json"
	"fmt"
	"time"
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
	CurrentStep   int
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
	s.CurrentStep = 0
	for s.State == Running {
		s.CurrentStep++
		// Create an envForAgent wrapper for proposition generation
		envWrapper := &env.EnvForAgent{Env: s.Environnement}
		// We send the proposition to all agents and if none of them object we add the building to the environment
		// Initial proposition
		current := com.CreateRandomProposition(s.CurrentStep, envWrapper)
		// Try to resolve objections iteratively using the first objection received
		maxIterations := 5
		iter := 0
		accepted := false

		for iter = 0; iter < maxIterations; iter++ {
			// Broadcast current proposition to all agents
			agents := s.Environnement.GetAllAgents()
			for _, agent := range agents {
				agent.CurrentSimulationProposition = current
			}

			// Drain any stale objections that might be in the channels from previous rounds
			for _, agent := range agents {
				select {
				case <-agent.GetObjectionChannel():
					// drop stale objection
				default:
					// channel empty, continue
				}
			}

			// Give agents time to perceive/decide and send objections
			time.Sleep(150 * time.Millisecond)

			// Collect the first objection (if any)
			var firstObjection *com.Objection
			for _, agent := range agents {
				select {
				case obj := <-agent.GetObjectionChannel():
					// capture the first seen objection
					tmp := obj
					firstObjection = &tmp
				default:
				}
				if firstObjection != nil {
					break
				}
			}

			if firstObjection == nil {
				// no objections -> accept
				fmt.Printf("✅ Proposition %d accepted - no objections (iter %d)\n", current.Id, iter)
				com.LogProposition(current)
				building := &com.Building{
					Type:     current.BuildingType.Type,
					Position: current.Coords,
				}
				s.Environnement.Buildings = append(s.Environnement.Buildings, building)
				s.Environnement.Grid.AddBuildingToCell(current.Coords, building)
				accepted = true
				break
			}

			// We have an objection: take it as new proposition and repeat
			fmt.Printf("→ Received objection from agent %s for proposition %d; using proposed alternative\n", firstObjection.AgentId, firstObjection.PropositionInitiale.Id)
			// If the objection does not contain a new proposition, stop
			if firstObjection.PropositionNouvelle == (com.Proposition{}) {
				fmt.Printf("   - objection did not include alternative; stopping after %d iterations\n", iter+1)
				break
			}
			// Set current proposition to alternative and continue loop
			current = firstObjection.PropositionNouvelle
		}

		if !accepted {
			fmt.Printf("❌ Proposition %d ultimately rejected after %d iterations\n", current.Id, iter)
		}
	}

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
