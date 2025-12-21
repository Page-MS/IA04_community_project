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
	State              State
	Environnement      *env.Environnement
	PropositionCounter int
	AgentsCounter      int
	step               int
}

func NewSimulation(width, height int, hourInterval time.Duration, agentActInterval time.Duration) *Simulation {
	com.SetHourInterval(hourInterval)
	com.SetAgentActInterval(agentActInterval)
	return &Simulation{
		Environnement: env.NewEnvironnement(width, height, com.HourInterval, com.AgentActInterval),
	}
}

// Start begins the simulation by starting all agent loops.
func (s *Simulation) Start() {
	if s.Environnement == nil {
		return
	}
	s.Environnement.Start()
	s.startAgents()
	s.startPropositionHandling()
	s.AgentsCounter = s.Environnement.CountAgents()
	s.State = Running
}

// startAgents starts all agents in the environment and sets up their action loops.
func (s *Simulation) startAgents() {
	for _, agent := range s.Environnement.Agents {
		agent.Start()
	}

	go s.handleAgentsLoop()
}

// Go routine that handles agent actions at regular intervals.
// Increases the simulation step counter.
func (s *Simulation) handleAgentsLoop() {
	ticker := time.NewTicker(com.AgentActInterval)
	defer ticker.Stop()

	for range ticker.C {
		if s.State != Running { // Handle pause/stop states
			continue
		}
		for _, agent := range s.Environnement.Agents {
			envForAgent := s.envForAgentFactory(agent)
			agent.ActCh <- envForAgent
		}
		s.step++
	}
}

func (s *Simulation) startPropositionHandling() {
	s.PropositionCounter = 0
	go s.HandlePropositionsLoop()
}

func (s *Simulation) HandlePropositionsLoop() {
	for s.State == Running {
		s.PropositionCounter++
		s.AgentsCounter = s.Environnement.CountAgents()
		// Create an envForAgent wrapper for proposition generation
		envWrapper := &env.EnvForAgent{Env: s.Environnement}
		// We send the proposition to all agents and if none of them object we add the building to the environment
		// Initial proposition
		current := com.CreateRandomProposition(s.PropositionCounter, envWrapper)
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
				for _, agent := range agents {
					//We notify the agents that the proposition was accepted
					agent.ProcessThatPropositionWasAccepted()
				}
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
		fmt.Printf("Agents similarity: %.2f\n", s.ComputeAgentsSimilarity())
	}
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
	s.State = Paused
	s.Environnement.DayTimeClock.Pause()
	fmt.Println("Simulation paused.")
}

// Resume resumes the simulation
func (s *Simulation) Resume() {
	s.State = Running
	s.Environnement.DayTimeClock.Resume()
	fmt.Println("Simulation resumed.")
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

// Create an EnvironnementForAgent for a specific agent
// This way, each agent gets its own view of the environment
func (s *Simulation) envForAgentFactory(agent *com.Agent) com.EnvironnementForAgent {
	return &env.EnvForAgent{
		Env:   s.Environnement,
		Agent: agent,
	}
}

// MarshalJSON marshals the simulation to JSON
func (s *Simulation) MarshalJSON() ([]byte, error) {
	env, err := json.Marshal(s.Environnement)
	if err != nil {
		return nil, err
	}
	return json.Marshal(struct {
		State              State           `json:"state"`
		Env                json.RawMessage `json:"env"`
		PropositionCounter int             `json:"proposition_counter"`
		Step               int             `json:"step"`
	}{
		State:              s.State,
		Env:                env,
		PropositionCounter: s.PropositionCounter,
		Step:               s.step,
	})
}

func (s *Simulation) ComputeSimilarityBetweenAgents(agentA, agentB *com.Agent) float64 {
	// Calculate similarity between two agents based on their traits
	matchingTraits := 0
	totalTraits := len(agentA.Traits)

	for _, valueA := range agentA.Traits {
		for traitB := range agentB.Traits {
			if valueA == agentB.Traits[traitB] {
				matchingTraits++
				break
			}
		}
	}

	if totalTraits == 0 {
		return 0.0
	}
	return float64(matchingTraits) / float64(totalTraits)
}

func (s *Simulation) ComputeAgentsSimilarity() float64 {
	// Calcultate the similarity of all all agents based on their traits
	totalSimilarity := 0.0
	agents := s.Environnement.GetAllAgents()
	numComparisons := 0

	for i := 0; i < len(agents); i++ {
		for j := i + 1; j < len(agents); j++ {
			similarity := s.ComputeSimilarityBetweenAgents(agents[i], agents[j])
			totalSimilarity += similarity
			numComparisons++
		}
	}

	if numComparisons == 0 {
		return 0.0
	}
	return totalSimilarity / float64(numComparisons)
}
