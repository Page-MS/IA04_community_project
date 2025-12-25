package main

import (
	com "IA04/simulation/pkg/common"
	"IA04/simulation/pkg/front"
	sim "IA04/simulation/pkg/simulation"
	"fmt"
	"math"
	"math/rand"
	"time"
)

func main() {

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
	simu := sim.NewSimulation(15, 15, 1000*time.Millisecond, 500*time.Millisecond)

	buildings := CreateInitialBuildings(simu)
	// Add buildings to the simulation
	for _, bld := range buildings {
		simu.Environnement.AddBuilding(bld)
	}

	agents := CreateNAgents(simu, 201, 0.1, 0.5, 0.3, 0.1, 3, 2, 2, 1, 15)

	// Add agents to the simulation
	for _, agt := range agents {
		simu.Environnement.AddAgent(agt, com.Position{X: 0, Y: 0})
	}

	return simu
}

func biasedRand(max int) int {
	u := rand.Float64()
	exponent := 0.15 // Plus petit = plus de biais vers les bosrds
	v := math.Pow(u, exponent)
	if rand.Intn(2) == 0 {
		// Biaiser vers le bord bas (0)
		return int(v * float64(max))
	} else {
		// Biaiser vers le bord haut (max)
		return int((1 - math.Pow(1-u, exponent)) * float64(max))
	}
}

func CreateInitialBuildings(simu *sim.Simulation) []*com.Building {
	buildings := []*com.Building{}
	// We add trees as initial buildings on 40% of the grid spot, mainly on the borders
	gridWidth := simu.Environnement.Grid.Width()
	gridHeight := simu.Environnement.Grid.Height()
	numTrees := int(float32(gridWidth*gridHeight) * 0.4)
	addedPositions := make(map[com.Position]bool)

	for len(addedPositions) < numTrees {
		// Tirer x et y avec la distribution biaisée
		x := biasedRand(gridWidth)
		y := biasedRand(gridHeight)
		pos := com.Position{X: x, Y: y}
		if !addedPositions[pos] {
			addedPositions[pos] = true
			buildings = append(buildings, &com.Building{
				Type:     com.TreeBuild,
				Position: pos,
			})
		}
	}

	buildings = append(buildings, &com.Building{
		Type:     com.FactoryBuild,
		Position: com.Position{X: 0, Y: 0},
	})
	buildings = append(buildings, &com.Building{
		Type:     com.HomeBuild,
		Position: com.Position{X: 3, Y: 6},
	})
	buildings = append(buildings, &com.Building{
		Type:     com.HospitalBuild,
		Position: com.Position{X: 8, Y: 9},
	})
	buildings = append(buildings, &com.Building{
		Type:     com.SchoolBuild,
		Position: com.Position{X: 10, Y: 10},
	})
	buildings = append(buildings, &com.Building{
		Type:     com.HomeBuild,
		Position: com.Position{X: 7, Y: 5},
	})

	return buildings
}
func getRandomTraitSubsetForProfession() []com.Trait {
	// We remove a trait from the total subset
	var i int = rand.Intn(len(com.AllTraits))
	traits := make([]com.Trait, 0, len(com.AllTraits)-1)
	for idx, trait := range com.AllTraits {
		if idx != i {
			traits = append(traits, trait)
		}
	}
	return traits
}

func CreateNAgents(simu *sim.Simulation, nbAgent int, proportionResident float32, proportionTeacher float32, proportionDoctor float32, proportionWorker float32, coeffEnvironmentalist int, coeffParent int, coeffIll int, coeffAntisocial int, coeffIndividualiste int) []*com.Agent {
	agents := make([]*com.Agent, 0)
	if proportionResident+proportionTeacher+proportionDoctor+proportionWorker != 1.0 {
		fmt.Println("Error: proportions must sum to 1.0. Backing off to default proprortions")

		proportionResident = 0.25
		proportionTeacher = 0.25
		proportionDoctor = 0.25
		proportionWorker = 0.25
	}

	// Récupérer tous les bâtiments
	var homes, factories, schools, hospitals []*com.Building
	// TODO: check if no empty building lists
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

	// Create Residents
	// Remove a trait randomly for each job to increase corelation of opinions between same-job agents
	residentTraits := getRandomTraitSubsetForProfession()
	workerTraits := getRandomTraitSubsetForProfession()
	teacherTraits := getRandomTraitSubsetForProfession()
	doctorTraits := getRandomTraitSubsetForProfession()

	created := generateAgents(int(float32(nbAgent)*proportionResident), com.Resident, getRandomTraitSubset(residentTraits, coeffEnvironmentalist, coeffParent, coeffIll, coeffAntisocial, coeffIndividualiste), homes, factories)
	agents = append(agents, created...)
	fmt.Printf("Created %d %s agents\n", len(created), com.Resident)

	// Create Teachers
	created = generateAgents(int(float32(nbAgent)*proportionTeacher), com.Teacher, getRandomTraitSubset(teacherTraits, coeffEnvironmentalist, coeffParent, coeffIll, coeffAntisocial, coeffIndividualiste), homes, schools)
	agents = append(agents, created...)
	fmt.Printf("Created %d %s agents\n", len(created), com.Teacher)

	// Create Doctors
	created = generateAgents(int(float32(nbAgent)*proportionDoctor), com.Doctor, getRandomTraitSubset(doctorTraits, coeffEnvironmentalist, coeffParent, coeffIll, coeffAntisocial, coeffIndividualiste), homes, hospitals)
	agents = append(agents, created...)
	fmt.Printf("Created %d %s agents\n", len(created), com.Doctor)

	// Create Workers
	created = generateAgents(int(float32(nbAgent)*proportionWorker), com.Worker, getRandomTraitSubset(workerTraits, coeffEnvironmentalist, coeffParent, coeffIll, coeffAntisocial, coeffIndividualiste), homes, factories)
	agents = append(agents, created...)
	fmt.Printf("Created %d %s agents\n", len(created), com.Worker)

	return agents
}

func getRandomTraitSubset(traitsForJob []com.Trait, coeffEnvironmentalist int, coeffParent int, coeffIll int, coeffAntisocial int, coeffIndividualiste int) []com.Trait {
	// We remove a trait randomly for each job to increase corelation of opinions between same-job agents
	numTraits := rand.Intn(len(traitsForJob)) + 1 // At least one trait
	// We add the trait multiple times according to its coefficient
	expandedTraits := []com.Trait{}
	for _, trait := range traitsForJob {
		var coeff int
		switch trait {
		case com.Environmentalist:
			coeff = coeffEnvironmentalist
		case com.Parent:
			coeff = coeffParent
		case com.Ill:
			coeff = coeffIll
		case com.Antisocial:
			coeff = coeffAntisocial
		case com.Individualiste:
			coeff = coeffIndividualiste
		default:
			coeff = 1
		}
		for i := 0; i < coeff; i++ {
			expandedTraits = append(expandedTraits, trait)
		}
	}
	perm := rand.Perm(len(expandedTraits))
	traits := make([]com.Trait, 0, numTraits)
	for i := range numTraits {
		// If the trait is not already present in the list, we add it
		// Else we add the i+1 trait
		alreadyPresent := false
		for alreadyPresent == false && i < len(traits) {
			for _, t := range traits {
				if t == expandedTraits[perm[i]] {
					alreadyPresent = true
					break
				}
			}
			i += 1
		}
		traits = append(traits, expandedTraits[perm[i]])
	}
	return traits
}

func generateAgents(n int, profession com.Profession, traits []com.Trait, homes, work []*com.Building) []*com.Agent {
	agents := make([]*com.Agent, 0, n)
	for i := range n {
		baseStart := 8
		baseEnd := 17

		offset := rand.Intn(3) - 1 // -1, 0 ou +1

		agent := &com.Agent{
			Id:          com.AgentId(fmt.Sprintf("agt_%s_%d", profession, i+1)),
			Name:        fmt.Sprintf("Agt %s %d", profession, i+1),
			Traits:      traits,
			Profession:  profession,
			Home:        homes[i%len(homes)],
			Work:        work[i%len(work)],
			GoingToWork: true,
			Alive:       true,

			WorkStartHour: baseStart + offset,
			WorkEndHour:   baseEnd + offset,
		}
		fmt.Printf(
			"%s (%s) travaille de %dh à %dh\n",
			agent.Id,
			agent.Profession,
			agent.WorkStartHour,
			agent.WorkEndHour,
		)

		agents = append(agents, agent)
	}

	return agents
}
