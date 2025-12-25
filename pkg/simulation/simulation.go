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
		// Skip proposition creation if it's night
		currentHour := s.Environnement.DayTimeClock.GetCurrentHour()
		if currentHour < 6 || currentHour >= 18 {
			time.Sleep(50 * time.Millisecond) // small wait before checking again
			continue
		}

		s.PropositionCounter++
		s.AgentsCounter = s.Environnement.CountAgents()

		// Environment wrapper for agents
		envWrapper := &env.EnvForAgent{Env: s.Environnement}

		// Create a new random proposition (it's daytime)
		current := com.CreateRandomProposition(s.PropositionCounter, envWrapper, s.Environnement.DayTimeClock)
		if current == nil {
			// Should not happen, but safety check
			time.Sleep(50 * time.Millisecond)
			continue
		}

		// Tentative de résolution des objections
		const maxIterations = 5
		var iter int
		accepted := false

		for iter = 0; iter < maxIterations; iter++ {
			agents := s.Environnement.GetAllAgents()

			// Assign the current proposition to each agent
			for _, agent := range agents {
				agent.CurrentSimulationProposition = *current
			}

			// Clear old objections
			for _, agent := range agents {
				select {
				case <-agent.GetObjectionChannel():
				default:
				}
			}

			// Wait for agents to decide
			time.Sleep(150 * time.Millisecond)

			// Get the first objection
			var firstObjection *com.Objection
			for _, agent := range agents {
				select {
				case obj := <-agent.GetObjectionChannel():
					tmp := obj
					firstObjection = &tmp
				default:
				}
				if firstObjection != nil {
					break
				}
			}

			if firstObjection == nil {
				fmt.Printf("✅ Proposition %d accepted - no objections (iter %d)\n", current.Id, iter)
				com.LogProposition(*current)

				// Add the new building
				building := &com.Building{
					Type:     current.BuildingType.Type,
					Position: current.Coords,
					New:      true,
				}
				s.Environnement.AddBuilding(building)

				// Update buildings for all agents
				currentDay := s.Environnement.DayTimeClock.GetCurrentDay() 
				s.Environnement.UpdateBuildingsForAgents(currentDay)


				building.New = false

				accepted = true
				for _, agent := range agents {
					agent.ProcessThatPropositionWasAccepted()
				}
				break
			}

			// Objection received → use the alternative if exists
			fmt.Printf("→ Received objection from agent %s for proposition %d; using proposed alternative\n",
				firstObjection.AgentId, firstObjection.PropositionInitiale.Id)

			if firstObjection.PropositionNouvelle == (com.Proposition{}) {
				fmt.Printf("   - objection did not include alternative; stopping after %d iterations\n", iter+1)
				break
			}

			current = &firstObjection.PropositionNouvelle
		}

		if !accepted {
			fmt.Printf("❌ Proposition %d ultimately rejected after %d iterations\n", current.Id, iter)
		}

		fmt.Printf("Agents similarity: %.2f\n", s.ComputeAgentsSimilarity())

		// Cleanup: remove dead agents and empty buildings
		s.Environnement.RemoveDeadAgents()
		s.Environnement.RemoveEmptyBuildings()

		// Small pause to avoid a too-fast loop
		time.Sleep(50 * time.Millisecond)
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
