package common

// * BuildingType represents different types of buildings in the simulation.
type BuildingType string

const (
	SchoolBuild   BuildingType = "School"
	HospitalBuild BuildingType = "Hospital"
	FactoryBuild  BuildingType = "Factory"
	HomeBuild     BuildingType = "Home"
	TreeBuild     BuildingType = "Tree"
)

type Stat string

type Building struct {
	Id       int
	Type     BuildingType
	Position Position
	New      bool // Indicates if the building is newly constructed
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
	SchoolBuild: {
		StatNoise:        30.0,
		StatPollution:    20.0,
		StatEducation:    80.0,
		StatHealthcare:   0.0,
		StatProductivity: 10.0,
	},
	HospitalBuild: {
		StatNoise:        20.0,
		StatPollution:    30.0,
		StatEducation:    0.0,
		StatHealthcare:   90.0,
		StatProductivity: 5.0,
	},
	FactoryBuild: {
		StatNoise:        80.0,
		StatPollution:    90.0,
		StatEducation:    0.0,
		StatHealthcare:   0.0,
		StatProductivity: 100.0,
	},
	HomeBuild: {
		StatNoise:        10.0,
		StatPollution:    10.0,
		StatEducation:    20.0,
		StatHealthcare:   20.0,
		StatProductivity: 0.0,
	},
	TreeBuild: {
		StatNoise:        -20.0,
		StatPollution:    -50.0,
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

func (b *Building) MatchesProfession(p Profession) bool {
	switch p {
	case Resident:
		return b.Type == HomeBuild
	case Teacher, Doctor, Worker:
		return b.Type == SchoolBuild || b.Type == HospitalBuild || b.Type == FactoryBuild
	default:
		return false
	}
}
