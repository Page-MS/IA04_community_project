package consts

import "time"

const (

	// ServerUpdateInterval is the interval at which the front server sends updates to the client.
	ServerUpdateInterval = 50 * time.Millisecond

	// HourInterval is the duration of one simulated hour in the simulation.
	HourInterval = 2000 * time.Millisecond

	// AgentActInterval is the interval at which agents perform their percept->decide->act cycle.
	AgentActInterval = 600 * time.Millisecond

	// PropositionInterval is the interval at which new propositions are created in the simulation.
	PropositionInterval = AgentActInterval / 3
)
