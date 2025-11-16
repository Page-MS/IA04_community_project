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
	agent := common.Agent{
		Id:     "1",
		Name:   "Patrick",
		Traits: []common.Trait{common.Environmentalist, common.Parent},
		Mood:   common.Happy,
	}
	fmt.Printf("Agent créé: %+v\n", agent)
	simulation := simulation.NewSimulation(5, 5)

	agt1 := com.Agent{
		Id:     "agent_1",
		Name:   "Super agent 1",
		Traits: []common.Trait{common.Ill, common.Individualiste},
	}
	simulation.Environnement.AddAgent(&agt1)
	simulation.Environnement.Grid.AddAgentToCell(com.Position{X: 2, Y: 2}, &agt1)

	fmt.Println("Agents in Environment:")
	for _, agent := range simulation.Environnement.GetAllAgents() {
		fmt.Println("Agent ID:", agent.Id)
	}

	build1 := com.Building{
		Type: com.BuildingTypeFactory,
	}
	simulation.Environnement.Buildings = append(simulation.Environnement.Buildings, &build1)
	simulation.Environnement.Grid.AddBuildingToCell(com.Position{X: 1, Y: 1}, &build1)

	fmt.Println("Legend: \"BX\"\n  B is a building is on the cell\n  X for the number of agent on the cell")
	fmt.Println("Grid:")
	fmt.Println(simulation.Environnement.Grid.String())

	// Start all agents managed by the simulation
	simulation.Start()

	// Let them run a short while, then stop
	time.Sleep(2 * time.Second)
	simulation.Stop()
	// server
	bridge := front.NewInteractionBridge(&simulation)
	server := front.NewServer(bridge)
	server.Start()
}
