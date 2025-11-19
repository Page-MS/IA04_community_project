package main

import (
	com "IA04/simulation/pkg/common"
	"IA04/simulation/pkg/front"
	sim "IA04/simulation/pkg/simulation"
	"fmt"
	"time"
)

func main() {
	simu := CreateSimulation()

	build1 := com.Building{
		Type: com.BuildingTypeFactory,
	}
	simu.Environnement.Buildings = append(simu.Environnement.Buildings, &build1)
	simu.Environnement.Grid.AddBuildingToCell(com.Position{X: 1, Y: 1}, &build1)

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
	_ = CreateNAgents(simu, 10)
	return simu
}

func CreateNAgents(simu *sim.Simulation, n int) []*com.Agent {
	agents := make([]*com.Agent, n)
	for i := 0; i < n; i++ {
		// Assign traits from the predefined list so agents have meaningful behaviour
		var trait com.Trait
		if len(com.AllTraits) > 0 {
			trait = com.AllTraits[i%len(com.AllTraits)]
		}
		agent := &com.Agent{
			Id:     com.AgentId(fmt.Sprintf("agent_%d", i+1)),
			Name:   fmt.Sprintf("Agent %d", i+1),
			Traits: []com.Trait{trait},
		}
		agents[i] = agent
		simu.Environnement.AddAgent(agent, com.Position{X: i % simu.Environnement.Grid.Width(), Y: i / simu.Environnement.Grid.Width()})
	}
	return agents
}
