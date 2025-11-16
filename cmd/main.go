package main

import (
	com "IA04/simulation/pkg/common"
	"IA04/simulation/pkg/front"
	sim "IA04/simulation/pkg/simulation"
	"fmt"
	"time"
)

func main() {
	fmt.Println("Début de la simulation")
	agent := com.Agent{
		Id:     "1",
		Name:   "Patrick",
		Traits: []com.Trait{com.Environmentalist, com.Parent},
		Mood:   com.Happy,
	}
	fmt.Printf("Agent créé: %+v\n", agent)
	simu := sim.NewSimulation(5, 5)

	agt1 := com.Agent{
		Id:     "agent_1",
		Name:   "Super agent 1",
		Traits: []com.Trait{com.Ill, com.Individualiste},
	}
	simu.Environnement.AddAgent(&agt1)
	simu.Environnement.Grid.AddAgentToCell(com.Position{X: 2, Y: 2}, &agt1)

	fmt.Println("Agents in Environment:")
	for _, agent := range simu.Environnement.GetAllAgents() {
		fmt.Println("Agent ID:", agent.Id)
	}

	build1 := com.Building{
		Type: com.BuildingTypeFactory,
	}
	simu.Environnement.Buildings = append(simu.Environnement.Buildings, &build1)
	simu.Environnement.Grid.AddBuildingToCell(com.Position{X: 1, Y: 1}, &build1)

	fmt.Println("Legend: \"BX\"\n  B is a building is on the cell\n  X for the number of agent on the cell")
	fmt.Println("Grid:")
	fmt.Println(simu.Environnement.Grid.String())

	// server
	bridge := front.NewInteractionBridge(simu)
	server := front.NewServer(bridge)
	go server.Start()

	// Start all agents managed by the simulation
	simu.Start()
	for simu.GetState() != sim.Stopped {
		fmt.Println("state: ", simu.GetState())
		time.Sleep(100 * time.Millisecond)
	}
	fmt.Println("Simulation ended.")
}
