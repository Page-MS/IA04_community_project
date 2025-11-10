package simulation

type Mood = string

const (
	Happy   Mood = "Happy"
	Sad     Mood = "Sad"
	Angry   Mood = "Angry"
	Neutral Mood = "Neutral"
)

var AllMoods = []Mood{
	Happy,
	Sad,
	Angry,
	Neutral,
}
