package main

import (
	com "IA04/simulation/pkg/common"
	"IA04/simulation/pkg/front"
	sim "IA04/simulation/pkg/simulation"
	"fmt"
	"math/rand"
	"time"
)

func main() {

	com.NewDayTimeClock(500 * time.Millisecond)

	simu := CreateSimulation()

	// server
	bridge := front.NewInteractionBridge(simu)
	server := front.NewServer(bridge)
	go server.Start()

	// printer
	printer := front.NewPrinter(bridge)
	go printer.Start()

	// Start all agents managed by the simulation
	fmt.Println("Starting simulation...")
	simu.Start()
	for simu.GetState() != sim.Stopped {
		time.Sleep(100 * time.Millisecond)
	}
	fmt.Println("Simulation ended.")
}

func CreateSimulation() *sim.Simulation {
	simu := sim.NewSimulation(15, 15)

	CreateInitialBuildings(simu)

	_ = CreateNAgents(simu, 20)

	return simu
}

func CreateInitialBuildings(simu *sim.Simulation) {
	simu.Environnement.AddBuilding(&com.Building{
		Type:     com.FactoryBuild,
		Position: com.Position{X: 0, Y: 0},
	})
	simu.Environnement.AddBuilding(&com.Building{
		Type:     com.HomeBuild,
		Position: com.Position{X: 3, Y: 6},
	})
	simu.Environnement.AddBuilding(&com.Building{
		Type:     com.HospitalBuild,
		Position: com.Position{X: 8, Y: 9},
	})
	simu.Environnement.AddBuilding(&com.Building{
		Type:     com.SchoolBuild,
		Position: com.Position{X: 10, Y: 10},
	})
	simu.Environnement.AddBuilding(&com.Building{
		Type:     com.HomeBuild,
		Position: com.Position{X: 7, Y: 5},
	})
}

func CreateNAgents(simu *sim.Simulation, n int) []*com.Agent {
	agents := make([]*com.Agent, n)

	// Récupérer tous les bâtiments
	var homes, factories, schools, hospitals []*com.Building
	for _, b := range simu.Environnement.Buildings {
		switch b.Type {
		case com.HomeBuild:
			homes = append(homes, b)
		case com.FactoryBuild:
			factories = append(factories, b)
		case com.SchoolBuild:
			schools = append(schools, b)
		case com.HospitalBuild:
			hospitals = append(hospitals, b)
		}
	}

	// TODO: check if no empty building lists

	// We remove a trait randomly for each job to increase corelation of opinions between same-job agents
	traitsForResidents := make([]com.Trait, 0)
	traitsForTeachers := make([]com.Trait, 0)
	traitsForDoctors := make([]com.Trait, 0)

	randTraitIndex := rand.Intn(len(com.AllTraits))

	for i, trait := range com.AllTraits {
		if i != randTraitIndex {
			traitsForResidents = append(traitsForResidents, trait)
		}
	}
	randTraitIndex = rand.Intn(len(com.AllTraits))
	for i, trait := range com.AllTraits {
		if i != randTraitIndex {
			traitsForTeachers = append(traitsForTeachers, trait)
		}
	}
	randTraitIndex = rand.Intn(len(com.AllTraits))
	for i, trait := range com.AllTraits {
		if i != randTraitIndex {
			traitsForDoctors = append(traitsForDoctors, trait)
		}
	}
	// Workers
	for i := 0; i < n/4; i++ {
		// Agents can have between 1 and 3 traits
		numTraits := 1 + rand.Intn(3)
		traits := make([]com.Trait, numTraits)
		for j := 0; j < numTraits; j++ {
			traits[j] = com.AllTraits[(i+j)%len(com.AllTraits)]
		}
		agent := &com.Agent{
			Id:          com.AgentId(fmt.Sprintf("agent_%d", i+1)),
			Name:        fmt.Sprintf("Agent %d", i+1),
			Traits:      traits,
			Profession:  com.ProfessionWorker,
			Home:        homes[i%len(homes)],
			Work:        factories[i%len(factories)],
			GoingToWork: true,
		}
		agents[i] = agent
		simu.Environnement.AddAgent(agent, com.Position{X: i % simu.Environnement.Grid.Width(), Y: i / simu.Environnement.Grid.Width()})
	}
	for i := n / 4; i < n/2; i++ {
		// Agents can have between 1 and 3 traits
		numTraits := 1 + rand.Intn(3)
		traits := make([]com.Trait, numTraits)
		for j := 0; j < numTraits; j++ {
			traits[j] = traitsForResidents[(i+j)%len(traitsForResidents)]
		}

		// Residents
		agent := &com.Agent{
			Id:          com.AgentId(fmt.Sprintf("agent_%d", i+1)),
			Name:        fmt.Sprintf("Agent %d", i+1),
			Traits:      traits,
			Profession:  com.ProfessionResident,
			Home:        homes[i%len(homes)],
			GoingToWork: true,
		}
		agents[i] = agent
		simu.Environnement.AddAgent(agent, com.Position{X: i % simu.Environnement.Grid.Width(), Y: i / simu.Environnement.Grid.Width()})
	}

	// Teachers
	for i := n / 2; i < n*3/4; i++ {
		// Agents can have between 1 and 3 traits
		numTraits := 1 + rand.Intn(3)
		traits := make([]com.Trait, numTraits)
		for j := 0; j < numTraits; j++ {
			traits[j] = traitsForTeachers[(i+j)%len(traitsForTeachers)]
		}
		agent := &com.Agent{
			Id:          com.AgentId(fmt.Sprintf("agent_%d", i+1)),
			Name:        fmt.Sprintf("Agent %d", i+1),
			Traits:      traits,
			Profession:  com.ProfessionTeacher,
			Home:        homes[i%len(homes)],
			Work:        schools[i%len(schools)],
			GoingToWork: true,
		}
		agents[i] = agent
		simu.Environnement.AddAgent(agent, com.Position{X: i % simu.Environnement.Grid.Width(), Y: i / simu.Environnement.Grid.Width()})
	}

	// Doctors
	for i := n * 3 / 4; i < n; i++ {
		// Agents can have between 1 and 3 traits
		numTraits := 1 + rand.Intn(3)
		traits := make([]com.Trait, numTraits)
		for j := 0; j < numTraits; j++ {
			traits[j] = traitsForDoctors[(i+j)%len(traitsForDoctors)]
		}
		agent := &com.Agent{
			Id:          com.AgentId(fmt.Sprintf("agent_%d", i+1)),
			Name:        fmt.Sprintf("Agent %d", i+1),
			Traits:      traits,
			Profession:  com.ProfessionDoctor,
			Home:        homes[i%len(homes)],
			Work:        hospitals[i%len(hospitals)],
			GoingToWork: true,
		}
		agents[i] = agent
		simu.Environnement.AddAgent(agent, com.Position{X: i % simu.Environnement.Grid.Width(), Y: i / simu.Environnement.Grid.Width()})
	}

	return agents
}
