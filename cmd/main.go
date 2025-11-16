package main

import (
	com "IA04/simulation/pkg/common"
	"IA04/simulation/pkg/front"
	sim "IA04/simulation/pkg/simulation"
	"fmt"
	"time"
)

func main() {
	fmt.Println("Creating simulation...")
	simu := sim.NewSimulation(15, 15)

	agt1 := com.Agent{
		Id:     "agent_1",
		Name:   "Super agent 1",
		Traits: []com.Trait{com.Ill, com.Individualiste},
	}
	simu.Environnement.AddAgent(&agt1)
	simu.Environnement.Grid.AddAgentToCell(com.Position{X: 2, Y: 2}, &agt1)

	fmt.Println("Agents in Environment:")
	for _, agent := range simu.Environnement.GetAllAgents() {
		fmt.Println("  ", agent.Id)
	}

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
