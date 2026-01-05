package common

import (
	"sync"
	"time"
)

type DayPhase int

const (
	Morning DayPhase = iota
	Afternoon
	Evening
)

type DayTimeClock struct {
	Hour   int
	Day    int
	Tick   time.Duration
	paused bool
	sync.RWMutex
}

func NewDayTimeClock(tick time.Duration) *DayTimeClock {
	return &DayTimeClock{
		Hour: 6, // 6h du matin
		Day:  0, // 0 = Lundi
		Tick: tick,
	}
}

func (c *DayTimeClock) Start() {
	ticker := time.NewTicker(c.Tick)
	defer ticker.Stop()
	for range ticker.C {
		if c.paused {
			continue
		}
		c.Lock()
		c.Hour++
		if c.Hour >= 24 {
			c.Hour = 0
			c.Day = (c.Day + 1) % 7
		}
		c.Unlock()
	}
}

func (c *DayTimeClock) Pause() {
	c.Lock()
	defer c.Unlock()
	c.paused = true
}
func (c *DayTimeClock) Resume() {
	c.Lock()
	defer c.Unlock()
	c.paused = false
}

func (c *DayTimeClock) DayName() string {
	c.RLock()
	defer c.RUnlock()

	switch c.Day {
	case 0:
		return "Lundi"
	case 1:
		return "Mardi"
	case 2:
		return "Mercredi"
	case 3:
		return "Jeudi"
	case 4:
		return "Vendredi"
	case 5:
		return "Samedi"
	case 6:
		return "Dimanche"
	default:
		return "Inconnu"
	}
}

func (c *DayTimeClock) GetCurrentHour() int {
	c.RLock()
	defer c.RUnlock()
	return c.Hour
}

func (c *DayTimeClock) IsDaytime() bool {
	c.RLock()
	defer c.RUnlock()
	return c.Hour >= 6 && c.Hour < 18
}

func (c *DayTimeClock) PhaseName() string {
	c.RLock()
	defer c.RUnlock()
	if c.Phase() == Morning {
		return "Matin"
	} else if c.Phase() == Afternoon {
		return "Après-midi"
	}
	return "Soir"
}

func (c *DayTimeClock) Phase() DayPhase {
	c.RLock()
	defer c.RUnlock()
	if c.Hour >= 8 && c.Hour < 12 {
		return Morning
	} else if c.Hour >= 12 && c.Hour < 18 {
		return Afternoon
	}
	return Evening
}

func (c *DayTimeClock) IsWeekend() bool {
	c.RLock()
	defer c.RUnlock()
	return c.Day == 5 || c.Day == 6
}

func (c *DayTimeClock) GetCurrentDay() int {
	c.RLock()
	defer c.RUnlock()
	return c.Day
}
