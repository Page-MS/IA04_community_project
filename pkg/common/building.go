package common

// * BuildingType represents different types of buildings in the simulation.
type BuildingType string

const (
	BuildingTypeSchool   BuildingType = "School"
	BuildingTypeHospital BuildingType = "Hospital"
	BuildingTypeFactory  BuildingType = "Factory"
	BuildingTypeHome     BuildingType = "Home"
)

type Stat string

type Building struct {
	Type     BuildingType
	Position Position
}

// Building stats
const (
	StatNoise        Stat = "noise"
	StatPollution    Stat = "pollution"
	StatEducation    Stat = "education"
	StatHealthcare   Stat = "healthcare"
	StatProductivity Stat = "productivity"
)

var BuildingStats = map[BuildingType]map[Stat]float64{
	BuildingTypeSchool: {
		StatNoise:        30.0,
		StatPollution:    20.0,
		StatEducation:    80.0,
		StatHealthcare:   0.0,
		StatProductivity: 10.0,
	},
	BuildingTypeHospital: {
		StatNoise:        20.0,
		StatPollution:    30.0,
		StatEducation:    0.0,
		StatHealthcare:   90.0,
		StatProductivity: 5.0,
	},
	BuildingTypeFactory: {
		StatNoise:        80.0,
		StatPollution:    90.0,
		StatEducation:    0.0,
		StatHealthcare:   0.0,
		StatProductivity: 100.0,
	},
	BuildingTypeHome: {
		StatNoise:        10.0,
		StatPollution:    10.0,
		StatEducation:    20.0,
		StatHealthcare:   20.0,
		StatProductivity: 0.0,
	},
}

func (b *Building) GetPosition() Position {
	return b.Position
}

func (b *Building) SetPosition(pos Position) {
	b.Position = pos
}
