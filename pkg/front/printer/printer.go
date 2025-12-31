package printer

import (
	simulation "IA04/simulation/pkg/simulation"
	"fmt"
	"time"
)

type Printer struct {
	simu     *simulation.Simulation
	interval time.Duration
}

func New(simu *simulation.Simulation) *Printer {
	return &Printer{
		simu:     simu,
		interval: 1 * time.Second,
	}
}

func NewWithInterval(simu *simulation.Simulation, interval time.Duration) *Printer {
	return &Printer{
		simu:     simu,
		interval: interval,
	}
}

func (p *Printer) SetSimulation(simu *simulation.Simulation) {
	p.simu = simu
}

func (p *Printer) Start() {
	fmt.Println("Printer started")
	ticker := time.NewTicker(p.interval)
	defer ticker.Stop()

	for range ticker.C {
		if p.simu == nil {
			continue
		}
		fmt.Println("Current simulation state:")
		fmt.Println(p.simu.Environnement.Grid.String())
	}
}
