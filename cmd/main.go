package main

import (
	"IA04/simulation/pkg/simulation"
	"fmt"
)

func main() {
	fmt.Println("Début de la simulation")
	agent := simulation.Agent{
		Id:     "1",
		Name:   "Patrick",
		Traits: []simulation.Trait{simulation.Brave, simulation.Coward},
		Mood:   simulation.Happy,
	}
	fmt.Printf("Agent créé: %+v\n", agent)
}
