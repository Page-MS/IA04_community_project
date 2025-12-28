package simulation

import com "IA04/simulation/pkg/common"

type EnvForAgent struct {
	Env   *Environnement
	Agent *com.Agent
}

func (ea *EnvForAgent) GetDayTimeClock() *com.DayTimeClock {
	return ea.Env.DayTimeClock
}

func (ea *EnvForAgent) TreeAtPos(pos com.Position) bool {
	return ea.Env.TreeAtPos(pos)
}

func (ea *EnvForAgent) Move(pos com.Position) bool {
	return ea.Env.Move(ea.Agent, pos)
}

func (ea *EnvForAgent) GetPosition() (com.Position, bool) {
	return ea.Env.Grid.GetAgentPosition(ea.Agent)
}

func (ea *EnvForAgent) GetAllAgents() []*com.Agent {
	return ea.Env.GetAllAgents()
}

func (ea *EnvForAgent) GetWidth() int {
	return ea.Env.Grid.Width()
}

func (ea *EnvForAgent) GetHeight() int {
	return ea.Env.Grid.Height()
}

func (ea *EnvForAgent) GetPositionOf(agentId com.AgentId) (com.Position, bool) {
	return ea.Env.Grid.GetAgentPosition(ea.Env.GetAgentById(agentId))
}

func (ea *EnvForAgent) IsSpotFree(pos com.Position) bool {
	return NoBuildingAtPos(ea.Env, pos)
}

func (ea *EnvForAgent) GetBuildingPosition(buildType com.BuildingType) (com.Position, bool) {
	// Parcours tous les bâtiments connus dans l'environnement
	for _, b := range ea.Env.Buildings {
		if b.Type == buildType {
			return ea.Env.Grid.GetBuildingPosition(b.Type)
		}
	}
	return com.Position{}, false
}

func (ea *EnvForAgent) GetAgentsNearPosition(pos com.Position, radius int) []*com.Agent {
	agents := []*com.Agent{}
	for y := pos.Y - radius; y <= pos.Y+radius; y++ {
		for x := pos.X - radius; x <= pos.X+radius; x++ {
			currentPos := com.Position{X: x, Y: y}
			cell, ok := ea.Env.Grid.GetCell(currentPos)
			if ok {
				agents = append(agents, cell.GetAgentsOnCell()...)
			}
		}
	}
	return agents
}
