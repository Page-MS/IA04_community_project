package common

// Represents the environment as perceived by an agent
type EnvironnementForAgent interface {
	Move(newPos Position) bool
	GetPosition() Position
	GetPositionOf(agentId AgentId) (Position, bool)
	GetAllAgents() []*Agent
	GetAllBuildings() []*Building
	GetWidth() int
	GetHeight() int

	// # Ideas for future methods
	// * Get nearby entities * //
	// --
	// * Get agents within a certain radius * //
	// --
	// * Proposal management methods * //
	// GetCurrentProposal() (current *Proposal) | nil
	// -> More of a struct that exposes some methods to get infos but not modify it
	// GetProposalsHistory() []Proposal
	// GetObjectionsToProposal(proposal Proposal) []Objection
	// other...
	// MakeProposal(proposal Proposal)
	// MakeObjectionToCurrentProposal()
}

type AgentId string

type Agent struct {
	Id     AgentId
	Name   string
	Traits []Trait
	Mood   Mood
}

func (a *Agent) Percept(e *EnvironnementForAgent) {}

func (a *Agent) Decide() {}

func (a *Agent) Act(e *EnvironnementForAgent) {}
