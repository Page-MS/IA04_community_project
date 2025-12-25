package common

import "time"

var (
	// ServerUpdateInterval is the interval at which the front server sends updates to the client.
	ServerUpdateInterval = 50 * time.Millisecond
	// HourInterval is the duration of one simulated hour in the simulation.
	HourInterval = 2000 * time.Millisecond
	// AgentActInterval is the interval at which agents perform their percept->decide->act cycle.
	AgentActInterval = 500 * time.Millisecond
)

func SetServerUpdateInterval(Time time.Duration) {
	ServerUpdateInterval = Time
}

func SetHourInterval(Time time.Duration) {
	HourInterval = Time
}

func SetAgentActInterval(Time time.Duration) {
	AgentActInterval = Time
}
