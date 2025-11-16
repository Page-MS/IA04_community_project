package common

type Trait string

const (
	Environmentalist Trait = "Environmentalist"
	Parent           Trait = "Parent"
	Ill              Trait = "Ill"
	Antisocial       Trait = "Antisocial"
	Individualiste   Trait = "Individualiste"
)

var AllTraits = []Trait{
	Environmentalist,
	Parent,
	Ill,
	Antisocial,
	Individualiste,
}

// Building stats
const (
	Description              Stat = "description"
	ThoughtAboutPollution    Stat = "Thoughts about pollution"
	ThoughtAboutEducation    Stat = "Thoughts about education"
	ThoughtAboutHealthcare   Stat = "Thoughts about healthcare"
	ThoughtAboutProductivity Stat = "Thoughts about productivity"
)

// Plus un score est bas moins il a de chance de faire une objection dessus
var TraitStats = map[Trait]map[Stat]string{
	Environmentalist: {
		Description:              "Aime la nature, les pissenlits et les scarabés ",
		ThoughtAboutPollution:    "1",
		ThoughtAboutEducation:    "0",
		ThoughtAboutHealthcare:   "-0.5",
		ThoughtAboutProductivity: "0.5",
	},
	Parent: {
		Description:              "Est parent d'enfants",
		ThoughtAboutPollution:    "0.3",
		ThoughtAboutEducation:    "-1",
		ThoughtAboutHealthcare:   "-0.1",
		ThoughtAboutProductivity: "0",
	},
	Ill: {
		Description:              "A besoin de se rendre à l'hopital régulièrement",
		ThoughtAboutPollution:    "0",
		ThoughtAboutEducation:    "-0.5",
		ThoughtAboutHealthcare:   "-1",
		ThoughtAboutProductivity: "0",
	},
	Antisocial: {
		Description:              "Misantrope, ne veut pas de voisins",
		ThoughtAboutPollution:    "0",
		ThoughtAboutEducation:    "0.8",
		ThoughtAboutHealthcare:   "0.2",
		ThoughtAboutProductivity: "0",
	},
	Individualiste: {
		Description:              "Ne pense qu'à la croissance, le reste est un mal nécessaire",
		ThoughtAboutPollution:    "0",
		ThoughtAboutEducation:    "0.8",
		ThoughtAboutHealthcare:   "0.5",
		ThoughtAboutProductivity: "-1",
	},
}
