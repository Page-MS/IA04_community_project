package common

type ObjectionId string

type Objection struct {
	Id                  ObjectionId
	PropositionInitiale Proposition
	PropositionNouvelle Proposition
	AgentId             AgentId
}
