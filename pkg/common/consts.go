package common

import "time"

const (
	// UpdateInterval is the interval at which the front server sends updates to the client.
	UpdateInterval = 50 * time.Millisecond
)
