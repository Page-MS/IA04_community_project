package main

import (
	"IA04/simulation/pkg/common"
	"IA04/simulation/pkg/front"
	"IA04/simulation/pkg/simulation"
	"fmt"
)

func main() {
	simulation := simulation.NewSimulation(5, 5)

	agt1 := common.Agent{
		Id:     "agent_1",
		Name:   "Super agent 1",
		Traits: []common.Trait{common.Brave, common.Friendly},
	}
	simulation.Environnement.AddAgent(&agt1)
	simulation.Environnement.Grid.AddAgentToCell(2, 2, &agt1)

	fmt.Println("Agents in Environment:")
	for _, agent := range simulation.Environnement.GetAllAgents() {
		fmt.Println("Agent ID:", agent.Id)
	}

	build1 := common.Building{
		Type: common.BuildingTypeFactory,
	}
	simulation.Environnement.Buildings = append(simulation.Environnement.Buildings, &build1)
	simulation.Environnement.Grid.AddBuildingToCell(1, 1, &build1)

	fmt.Println("Grid:")
	fmt.Println(simulation.Environnement.Grid)

	// server
	bridge := front.NewInteractionBridge(&simulation)
	server := front.NewServer(bridge)
	server.Start()
}
