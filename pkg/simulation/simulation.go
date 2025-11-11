package simulation

type SimulationInt struct {
	Environnement Environnement
}

func NewSimulation(width, height int) SimulationInt {
	return SimulationInt{
		Environnement: *NewEnvironnement(width, height),
	}
}
