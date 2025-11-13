package simulation

type SimulationInt struct {
	Environnement *Environnement
}

func NewSimulation(width, height int) SimulationInt {
	return SimulationInt{
		Environnement: NewEnvironnement(width, height),
	}
}

// Start begins the simulation by starting all agent loops.
func (s *SimulationInt) Start() {
	if s.Environnement == nil {
		return
	}
	s.Environnement.StartAgents()
}

// Stop stops all running agents.
func (s *SimulationInt) Stop() {
	if s.Environnement == nil {
		return
	}
	for _, a := range s.Environnement.GetAllAgents() {
		a.Stop()
	}
}
