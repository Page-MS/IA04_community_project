package common

import "time"

const (
	// ServerUpdateInterval is the interval at which the front server sends updates to the client.
	ServerUpdateInterval = 50 * time.Millisecond
	// AgentActionInterval is the interval at which agents perform their actions.
	HourInterval = 500 * time.Millisecond
)
