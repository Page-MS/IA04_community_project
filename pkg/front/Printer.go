package front

import (
	"fmt"
	"time"
)

type Printer struct {
	Bridge InteractionBridge
}

func NewPrinter(bridge InteractionBridge) *Printer {
	return &Printer{
		Bridge: bridge,
	}
}

func (p *Printer) Start() {
	fmt.Println("Printer started")
	for {
		simu := p.Bridge.simulation.GetSim()
		fmt.Println("Current simulation state:")
		fmt.Println(simu.Environnement.Grid.String())
		time.Sleep(1 * time.Second)
	}
}
