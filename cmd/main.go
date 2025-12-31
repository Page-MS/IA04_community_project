package main

import (
	"IA04/simulation/pkg/builder"
	"IA04/simulation/pkg/front/printer"
	"IA04/simulation/pkg/front/server"
	"fmt"
)

func main() {
	// Create simulation using the builder with default configuration
	// You can also use: QuickTestConfig(), SmallTestConfig(), BalancedConfig(), or LargeScaleConfig()
	config := builder.DefaultConfig()
	simu := builder.NewBuilder(config).Build()

	newCreationChan := make(chan builder.SimulationConfig)
	// Start server
	srv := server.New(simu, newCreationChan)
	go srv.Start()
	// Start printer
	prt := printer.New(simu)
	go prt.Start()

	// Listen for new simulation creation requests
	go func() {
		// Start simulation
		fmt.Println("Starting simulation...")
		simu.Start()
		for config := range newCreationChan {
			simu.Stop()
			simu = builder.NewBuilder(config).Build()
			srv.SetSimulation(simu)
			prt.SetSimulation(simu)
			go simu.Start()
		}
	}()

	fmt.Scanln()
	fmt.Println("Simulation ended.")
}
