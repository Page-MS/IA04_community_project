package simulation

import (
	com "IA04/simulation/pkg/common"
	"IA04/simulation/pkg/common/consts"
	env "IA04/simulation/pkg/simulation/env"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"time"
)

type State string

const (
	Running               State = "running"
	Paused                State = "paused"
	Stopped               State = "stopped"
	SteppingToProposition State = "stepping_to_proposition"
)

var AllStates = []State{
	Running,
	Paused,
	Stopped,
	SteppingToProposition,
}

type Simulation struct {
	State              State
	Environnement      *env.Environnement
	PropositionCounter int
	Propositions       []com.PropositionTurn
	AgentsCounter      int
	step               int
	randSource         *rand.Rand
}

func NewSimulation(width, height int, randSource *rand.Rand) *Simulation {
	return &Simulation{
		Environnement: env.NewEnvironnement(width, height),
		randSource:    randSource,
	}
}

// Start begins the simulation by starting all agent loops.
func (s *Simulation) Start() {
	if s.Environnement == nil {
		return
	}
	s.Environnement.Start()
	s.startAgents()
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
	ticker := time.NewTicker(consts.AgentActInterval)
	defer ticker.Stop()

	for range ticker.C {
		if s.State != Running && s.State != SteppingToProposition { // Handle pause/stop states
			continue
		}
		for _, agent := range s.Environnement.Agents {
			envForAgent := s.envForAgentFactory(agent)
			agent.ActCh <- envForAgent
		}
		s.step++
		if s.step%3 == 0 && s.Environnement.DayTimeClock.IsDaytime() {
			s.handleSingleProposition()
			if s.State == SteppingToProposition {
				s.State = Paused
			}
		}
	}
}

func (s *Simulation) handleSingleProposition() {
	// Max objection iterations per proposition
	const maxIterations = 5

	s.PropositionCounter++
	s.AgentsCounter = s.Environnement.CountAgents()

	// Environment wrapper for agents
	envWrapper := &env.EnvForAgent{Env: s.Environnement}

	// Create a new random proposition (it's daytime)
	current := com.CreateRandomProposition(
		s.PropositionCounter,
		envWrapper,
		s.Environnement.DayTimeClock,
		s.randSource,
	)
	if current == nil {
		s.PropositionCounter--
		return
	}

	var iter int
	var accepted bool

	var objections = []com.Objection{}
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
		// ! very hacky but works for now
		// todo: change to use channels or sync mechanisms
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
			accepted = true
			s.Propositions = append(s.Propositions, com.PropositionTurn{
				Proposition:     *current,
				Objections:      objections,
				Step:            s.step,
				PropositionStep: s.PropositionCounter,
			})

			fmt.Printf("✅ Proposition %d accepted - no objections (iter %d)\n", current.Id, iter)
			com.LogProposition(*current)

			// Add the new building
			building := &com.Building{
				Id:       s.Environnement.GetNextBuildingID(),
				Type:     current.BuildingType.Type,
				Position: current.Coords,
				New:      true,
			}
			s.Environnement.AddBuilding(building)

			// Update buildings for all agents **once per day at 10h**
			currentHour := s.Environnement.DayTimeClock.GetCurrentHour()
			fmt.Printf("Current hour: %d\n", currentHour)
			if currentHour == 10 {
				fmt.Println("Updating buildings for agents after proposition acceptance")
				s.Environnement.UpdateBuildingsForAgents()
			}

			building.New = false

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

		objections = append(objections, *firstObjection)
		current = &firstObjection.PropositionNouvelle
	}

	if !accepted {
		fmt.Printf("❌ Proposition %d ultimately rejected after %d iterations\n", current.Id, iter)
	}

	fmt.Printf("Agents similarity: %.2f\n", s.ComputeAgentsSimilarity())

	// Cleanup: remove dead agents and empty buildings
	s.Environnement.RemoveDeadAgents()
	s.Environnement.RemoveEmptyBuildings()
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
	s.State = SteppingToProposition
	fmt.Println("Simulation stepping to next proposition.")
}

func (s *Simulation) GetState() State {
	return s.State
}

// returns the simulation state
func (s *Simulation) GetSim() *Simulation {
	return s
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
		State              State                 `json:"state"`
		Env                json.RawMessage       `json:"env"`
		PropositionCounter int                   `json:"proposition_counter"`
		Propositions       []com.PropositionTurn `json:"propositions"`
		Step               int                   `json:"step"`
		Similariy          float64               `json:"similarity"`
	}{
		State:              s.State,
		Env:                env,
		PropositionCounter: s.PropositionCounter,
		Propositions:       s.Propositions,
		Step:               s.step,
		Similariy:          s.ComputeAgentsSimilarity(),
	})
}

// Calculate similarity between two agents based on their traits
func (s *Simulation) ComputeSimilarityBetweenAgents(agentA, agentB *com.Agent) float64 {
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
	//for the profession and habitation
	totalTraits += 2
	// If the job of the agents is the same we add a bonus to the similarity
	if agentA.Profession == agentB.Profession {
		matchingTraits++
	}
	// Same if the live in the same building
	var distance = math.Pow(float64(agentA.Home.Position.X-agentB.Home.Position.X), 2) + math.Pow(float64(agentA.Home.Position.Y-agentB.Home.Position.Y), 2)
	if distance <= 5 {
		matchingTraits++
	}
	if totalTraits == 0 {
		return 0.0
	}
	return float64(matchingTraits) / float64(totalTraits)
}

// Calcultate the similarity of all all agents based on their traits
func (s *Simulation) ComputeAgentsSimilarity() float64 {
	totalSimilarity := 0.0
	agents := s.Environnement.GetAllAgents()
	numComparisons := 0
	if len(agents) == 1 {
		return 1.0
	}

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
