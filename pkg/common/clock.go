package common

import "time"

type DayPhase int

const (
	Morning DayPhase = iota
	Evening
)

type Clock struct {
	Hour int
	Day  int
	Tick time.Duration
}

var GlobalClock *Clock

func InitClock(tick time.Duration) {
    GlobalClock = &Clock{
        Hour: 6,     // 6h du matin
        Day:  0,     // 0 = Lundi
        Tick: tick,
    }

    go func() {
        ticker := time.NewTicker(tick)
        defer ticker.Stop()
        for range ticker.C {
            GlobalClock.Hour++
            if GlobalClock.Hour >= 24 {
                GlobalClock.Hour = 0
                GlobalClock.Day = (GlobalClock.Day + 1) % 7
            }
        }
    }()
}


func (c *Clock) DayName() string {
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

func (c *Clock) PhaseName() string {
	if c.Phase() == Morning {
		return "Matin"
	}
	return "Soir"
}


func (c *Clock) Phase() DayPhase {
	if c.Hour >= 8 && c.Hour < 18 {
		return Morning
	}
	return Evening
}

func (c *Clock) IsWeekend() bool {
	return c.Day == 5 || c.Day == 6
}
