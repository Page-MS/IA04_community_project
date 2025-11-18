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
