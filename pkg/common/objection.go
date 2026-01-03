package common

import "encoding/json"

type ObjectionId string

type Objection struct {
	Id                  ObjectionId
	PropositionInitiale Proposition
	PropositionNouvelle Proposition
	AgentId             AgentId
}

func (o Objection) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Id                  ObjectionId `json:"id"`
		PropositionInitiale Proposition `json:"proposition_initiale"`
		PropositionNouvelle Proposition `json:"proposition_nouvelle"`
		AgentId             AgentId     `json:"agent_id"`
	}{
		Id:                  o.Id,
		PropositionInitiale: o.PropositionInitiale,
		PropositionNouvelle: o.PropositionNouvelle,
		AgentId:             o.AgentId,
	})
}
