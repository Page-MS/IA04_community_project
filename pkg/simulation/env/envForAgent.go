package simulation

import com "IA04/simulation/pkg/common"

type envForAgent struct {
	env   *Environnement
	agent *com.Agent
}

func (ea *envForAgent) Move(pos com.Position) bool {
	return ea.env.Move(ea.agent, pos)
}

func (ea *envForAgent) GetPosition() (com.Position, bool) {
	return ea.env.Grid.GetAgentPosition(ea.agent)
}

func (ea *envForAgent) GetAllAgents() []*com.Agent {
	return ea.env.GetAllAgents()
}

func (ea *envForAgent) GetWidth() int {
	return ea.env.Grid.Width()
}

func (ea *envForAgent) GetHeight() int {
	return ea.env.Grid.Height()
}

func (ea *envForAgent) GetPositionOf(agentId com.AgentId) (com.Position, bool) {
	return ea.env.Grid.GetAgentPosition(ea.env.GetAgentById(agentId))
}

func (ea *envForAgent) GetBuildingPosition(buildType com.BuildingType) (com.Position, bool) {
	// Parcours tous les bâtiments connus dans l'environnement
	for _, b := range ea.env.Buildings {
		if b.Type == buildType {
			return ea.env.Grid.GetBuildingPosition(b.Type)
		}
	}
	return com.Position{}, false
}

func (ea *envForAgent) GetAgentsNearPosition(pos com.Position, radius int) []*com.Agent {
	agents := []*com.Agent{}
	for y := pos.Y - radius; y <= pos.Y+radius; y++ {
		for x := pos.X - radius; x <= pos.X+radius; x++ {
			currentPos := com.Position{X: x, Y: y}
			cell, ok := ea.env.Grid.GetCell(currentPos)
			if ok {
				agents = append(agents, cell.GetAgentsOnCell()...)
			}
		}
	}
	return agents
}
