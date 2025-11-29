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

	com.InitClock(500 * time.Millisecond)

	simu := CreateSimulation()

	fmt.Println("Grid:")
	fmt.Println(simu.Environnement.Grid.String())
	fmt.Println("Legend: \"BX\"\n  B is a building is on the cell\n  X for the number of agent on the cell")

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

	build1 := com.Building{
		Type: com.BuildingTypeFactory,
	}

	build2 := com.Building{
		Type: com.BuildingTypeHome,
	}

	build3 := com.Building{
		Type: com.BuildingTypeHospital,
	}

	build4 := com.Building{
		Type: com.BuildingTypeSchool,
	}

	build5 := com.Building{
		Type: com.BuildingTypeHome,
	}

	build1.Position = com.Position{X: 1, Y: 1}
	simu.Environnement.Buildings = append(simu.Environnement.Buildings, &build1)
	simu.Environnement.Grid.AddBuildingToCell(build1.Position, &build1)

	build2.Position = com.Position{X: 3, Y: 6}
	build3.Position = com.Position{X: 8, Y: 9}
	build4.Position = com.Position{X: 10, Y: 10}
	build5.Position = com.Position{X: 7, Y: 5}

	simu.Environnement.Buildings = append(simu.Environnement.Buildings, &build2)
	simu.Environnement.Grid.AddBuildingToCell(build2.Position, &build2)

	simu.Environnement.Buildings = append(simu.Environnement.Buildings, &build3)
	simu.Environnement.Grid.AddBuildingToCell(build3.Position, &build3)

	simu.Environnement.Buildings = append(simu.Environnement.Buildings, &build4)
	simu.Environnement.Grid.AddBuildingToCell(build4.Position, &build4)

	simu.Environnement.Buildings = append(simu.Environnement.Buildings, &build5)
	simu.Environnement.Grid.AddBuildingToCell(build5.Position, &build5)

	_ = CreateNAgents(simu, 20)

	return simu
}

func CreateNAgents(simu *sim.Simulation, n int) []*com.Agent {
	agents := make([]*com.Agent, n)

	// Récupérer tous les bâtiments
	var homes, factories, schools, hospitals []*com.Building
	for _, b := range simu.Environnement.Buildings {
		switch b.Type {
		case com.BuildingTypeHome:
			homes = append(homes, b)
		case com.BuildingTypeFactory:
			factories = append(factories, b)
		case com.BuildingTypeSchool:
			schools = append(schools, b)
		case com.BuildingTypeHospital:
			hospitals = append(hospitals, b)
		}
	}

	println("Buildings found:")
	println("Homes:", len(homes))
	println("Factories:", len(factories))
	println("Schools:", len(schools))
	println("Hospitals:", len(hospitals))

	print("Positions:")
	for _, h := range homes {
		pos := h.GetPosition()
		print(" Home at (", pos.X, ",", pos.Y, ") ")
	}

	// Sécurité : éviter les crash si pas de bâtiment
	if len(homes) == 0 {
		fmt.Println("WARNING: No home found")
	}
	if len(factories) == 0 {
		fmt.Println("WARNING: No factory found")
	}
	if len(schools) == 0 {
		fmt.Println("WARNING: No school found")
	}
	if len(hospitals) == 0 {
		fmt.Println("WARNING: No hospital found")
	}
	// We remove a trait randomly for each job to increase corelation of opinions between same-job agents
	traitsForWorkers := make([]com.Trait, 0)
	traitsForResidents := make([]com.Trait, 0)
	traitsForTeachers := make([]com.Trait, 0)
	traitsForDoctors := make([]com.Trait, 0)

	randTraitIndex := rand.Intn(len(com.AllTraits))
	for i, trait := range com.AllTraits {
		if i != randTraitIndex {
			traitsForWorkers = append(traitsForWorkers, trait)
		}
	}

	randTraitIndex = rand.Intn(len(com.AllTraits))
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
