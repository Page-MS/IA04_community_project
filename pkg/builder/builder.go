package builder

import (
	com "IA04/simulation/pkg/common"
	sim "IA04/simulation/pkg/simulation"
	"fmt"
	"math"
	"math/rand"
	"slices"
)

type SimulationConfig struct {
	// Grid dimensions
	GridWidth  int
	GridHeight int

	// Agent distribution
	NumAgents          int
	WorkerProportion   float64
	TeacherProportion  float64
	DoctorProportion   float64
	ResidentProportion float64

	// Trait distribution (optional - equal distribution if 0)
	EnvironmentalistCoefficient int
	ParentCoefficient           int
	IllCoefficient              int
	AntisocialCoefficient       int
	IndividualisteCoefficient   int

	// Building configuration (optional - if 0, will auto-calculate)
	NumHomes     int
	NumFactories int
	NumSchools   int
	NumHospitals int

	// Randomization seed (optional - 0 means use current time)
	Seed int64
}

type SimulationBuilder struct {
	config     SimulationConfig
	randSource *rand.Rand
}

func NewBuilder(config SimulationConfig) *SimulationBuilder {
	// Normalize proportions if they don't sum to 1.0
	total := config.WorkerProportion + config.TeacherProportion +
		config.DoctorProportion + config.ResidentProportion
	if total != 1.0 && total > 0 {
		config.WorkerProportion /= total
		config.TeacherProportion /= total
		config.DoctorProportion /= total
		config.ResidentProportion /= total
	}

	// Normalize Coefficients to be at least 1
	if config.EnvironmentalistCoefficient <= 0 {
		config.EnvironmentalistCoefficient = 1
	}
	if config.ParentCoefficient <= 0 {
		config.ParentCoefficient = 1
	}
	if config.IllCoefficient <= 0 {
		config.IllCoefficient = 1
	}
	if config.AntisocialCoefficient <= 0 {
		config.AntisocialCoefficient = 1
	}
	if config.IndividualisteCoefficient <= 0 {
		config.IndividualisteCoefficient = 1
	}

	// If seed is 0, use current time
	var seed = config.Seed
	if seed <= 0 {
		seed = rand.Int63()
	}

	return &SimulationBuilder{
		config:     config,
		randSource: rand.New(rand.NewSource(seed)),
	}
}

func (b *SimulationBuilder) Build() *sim.Simulation {
	simu := sim.NewSimulation(b.config.GridWidth, b.config.GridHeight, b.randSource)

	// Create and add buildings
	buildings := b.createBuildings()
	for _, bld := range buildings {
		simu.Environnement.AddBuilding(bld)
	}

	// Create and add agents
	agents := b.createAgents(simu)
	for _, agt := range agents {
		simu.Environnement.AddAgent(agt, com.Position{X: 0, Y: 0})
	}

	return simu
}

func (b *SimulationBuilder) biasedRand(max int) int {
	u := b.randSource.Float64()
	exponent := 0.15 // Plus petit = plus de biais vers les bosrds
	v := math.Pow(u, exponent)
	if b.randSource.Intn(2) == 0 {
		// Biaiser vers le bord bas (0)
		return int(v * float64(max))
	} else {
		// Biaiser vers le bord haut (max)
		return int((1 - math.Pow(1-u, exponent)) * float64(max))
	}
}

func (b *SimulationBuilder) createBuildings() []*com.Building {
	buildings := []*com.Building{}

	// We add trees as initial buildings on 40% of the grid spot, mainly on the borders
	gridWidth := b.config.GridWidth
	gridHeight := b.config.GridHeight
	numTrees := int(float32(gridWidth*gridHeight) * 0.4)
	addedPositions := make(map[com.Position]bool)

	for len(addedPositions) < numTrees {
		// Tirer x et y avec la distribution biaisée
		x := b.biasedRand(gridWidth)
		y := b.biasedRand(gridHeight)
		pos := com.Position{X: x, Y: y}
		if !addedPositions[pos] {
			addedPositions[pos] = true
			buildings = append(buildings, &com.Building{
				Id:       b.config.NumAgents + len(buildings) + 1,
				Type:     com.TreeBuild,
				Position: pos,
			})
		}
	}

	// Calculate building counts if not specified
	numHomes := b.config.NumHomes
	if numHomes == 0 {
		numHomes = max(b.config.NumAgents/10, 2)
	}

	numFactories := b.config.NumFactories
	if numFactories == 0 {
		numFactories = max(b.config.NumAgents/20, 1)
	}

	numSchools := b.config.NumSchools
	if numSchools == 0 {
		numSchools = max(b.config.NumAgents/30, 1)
	}

	numHospitals := b.config.NumHospitals
	if numHospitals == 0 {
		numHospitals = max(b.config.NumAgents/50, 1)
	}

	// Create homes
	for range numHomes {
		buildings = append(buildings, &com.Building{
			Id:       len(buildings) + 1,
			Type:     com.HomeBuild,
			Position: b.randomPosition(),
		})
	}

	// Create factories
	for range numFactories {
		buildings = append(buildings, &com.Building{
			Id:       len(buildings) + 1,
			Type:     com.FactoryBuild,
			Position: b.randomPosition(),
		})
	}

	// Create schools
	for range numSchools {
		buildings = append(buildings, &com.Building{
			Id:       len(buildings) + 1,
			Type:     com.SchoolBuild,
			Position: b.randomPosition(),
		})
	}

	// Create hospitals
	for range numHospitals {
		buildings = append(buildings, &com.Building{
			Id:       len(buildings) + 1,
			Type:     com.HospitalBuild,
			Position: b.randomPosition(),
		})
	}

	return buildings
}

// createAgents generates agents based on the configuration and assigns them to buildings.
func (b *SimulationBuilder) createAgents(simu *sim.Simulation) []*com.Agent {
	agents := []*com.Agent{}

	// Calculate number of agents per profession
	numWorkers := int(float64(b.config.NumAgents) * b.config.WorkerProportion)
	numTeachers := int(float64(b.config.NumAgents) * b.config.TeacherProportion)
	numDoctors := int(float64(b.config.NumAgents) * b.config.DoctorProportion)
	numResidents := b.config.NumAgents - numWorkers - numTeachers - numDoctors

	// Group buildings by type
	buildingGroups := b.groupBuildingsByType(simu.Environnement.Buildings)

	// Validate we have required buildings
	if len(buildingGroups[com.HomeBuild]) == 0 {
		fmt.Println("Warning: No homes available for agents")
		return agents
	}

	// Create agents by profession
	if numWorkers > 0 && len(buildingGroups[com.FactoryBuild]) > 0 {
		created := b.generateAgents(
			numWorkers,
			com.Worker,
			buildingGroups[com.HomeBuild],
			buildingGroups[com.FactoryBuild],
		)
		agents = append(agents, created...)
		fmt.Printf("Created %d Workers\n", len(created))
	}

	if numTeachers > 0 && len(buildingGroups[com.SchoolBuild]) > 0 {
		created := b.generateAgents(
			numTeachers,
			com.Teacher,
			buildingGroups[com.HomeBuild],
			buildingGroups[com.SchoolBuild],
		)
		agents = append(agents, created...)
		fmt.Printf("Created %d Teachers\n", len(created))
	}

	if numDoctors > 0 && len(buildingGroups[com.HospitalBuild]) > 0 {
		created := b.generateAgents(
			numDoctors,
			com.Doctor,
			buildingGroups[com.HomeBuild],
			buildingGroups[com.HospitalBuild],
		)
		agents = append(agents, created...)
		fmt.Printf("Created %d Doctors\n", len(created))
	}

	if numResidents > 0 {
		// Residents work at factories or stay home
		workPlaces := buildingGroups[com.FactoryBuild]
		if len(workPlaces) == 0 {
			workPlaces = buildingGroups[com.HomeBuild] // Fallback to homes
		}
		created := b.generateAgents(
			numResidents,
			com.Resident,
			buildingGroups[com.HomeBuild],
			workPlaces,
		)
		agents = append(agents, created...)
		fmt.Printf("Created %d Residents\n", len(created))
	}

	return agents
}

func (b *SimulationBuilder) groupBuildingsByType(buildings []*com.Building) map[com.BuildingType][]*com.Building {
	groups := make(map[com.BuildingType][]*com.Building)
	for _, bld := range buildings {
		groups[bld.Type] = append(groups[bld.Type], bld)
	}
	return groups
}

// generateAgents creates a specified number of agents of a given profession,
func (b *SimulationBuilder) generateAgents(
	count int,
	profession com.Profession,
	homes []*com.Building,
	workplaces []*com.Building,
) []*com.Agent {
	agents := make([]*com.Agent, 0, count)
	professionTraits := b.getRandomTraitSubsetForProfession()

	for i := range count {
		baseStart := 8
		baseEnd := 17
		startWorkOffset := b.randSource.Intn(3) - 1 // -1, 0 ou +1

		agent := &com.Agent{
			Id:            com.AgentId(fmt.Sprintf("agt_%s_%d", profession, i+1)),
			Name:          fmt.Sprintf("%s %d", profession, i+1),
			Traits:        b.getRandomTraitSubset(professionTraits),
			Profession:    profession,
			Home:          homes[i%len(homes)],
			Work:          workplaces[i%len(workplaces)],
			GoingToWork:   true,
			Alive:         true,
			WorkStartHour: baseStart + startWorkOffset,
			WorkEndHour:   baseEnd + startWorkOffset,
			RandSource:    b.randSource,
		}

		agents = append(agents, agent)
	}

	return agents
}

func (b *SimulationBuilder) getRandomTraitSubset(traitsForJob []com.Trait) []com.Trait {
	// Get coefficients
	coeffEnvironmentalist := b.config.EnvironmentalistCoefficient
	if coeffEnvironmentalist <= 0 {
		coeffEnvironmentalist = 1
	}
	coeffParent := b.config.ParentCoefficient
	if coeffParent <= 0 {
		coeffParent = 1
	}
	coeffIll := b.config.IllCoefficient
	if coeffIll <= 0 {
		coeffIll = 1
	}
	coeffAntisocial := b.config.AntisocialCoefficient
	if coeffAntisocial <= 0 {
		coeffAntisocial = 1
	}
	coeffIndividualiste := b.config.IndividualisteCoefficient
	if coeffIndividualiste <= 0 {
		coeffIndividualiste = 1
	}

	// We remove a trait randomly for each job to increase corelation of opinions between same-job agents
	numTraits := b.randSource.Intn(len(traitsForJob)) + 1 // At least one trait
	// We add the trait multiple times according to its coefficient
	expandedTraits := []com.Trait{}
	for _, trait := range traitsForJob {
		var coeff int
		switch trait {
		case com.Environmentalist:
			coeff = coeffEnvironmentalist
		case com.Parent:
			coeff = coeffParent
		case com.Ill:
			coeff = coeffIll
		case com.Antisocial:
			coeff = coeffAntisocial
		case com.Individualiste:
			coeff = coeffIndividualiste
		default:
			coeff = 1
		}
		for i := 0; i < coeff; i++ {
			expandedTraits = append(expandedTraits, trait)
		}
	}
	perm := b.randSource.Perm(len(expandedTraits))
	traits := make([]com.Trait, 0, numTraits)
	for i := range numTraits {
		// If the trait is not already present in the list, we add it
		// Else we add the i+1 trait
		alreadyPresent := false
		for alreadyPresent == false && i < len(traits) {
			if slices.Contains(traits, expandedTraits[perm[i]]) {
				alreadyPresent = true
			}
			i += 1
		}
		traits = append(traits, expandedTraits[perm[i]])
	}
	return traits
}

func (b *SimulationBuilder) randomPosition() com.Position {
	return com.Position{
		X: b.randSource.Intn(b.config.GridWidth),
		Y: b.randSource.Intn(b.config.GridHeight),
	}
}

func (b *SimulationBuilder) getRandomTraitSubsetForProfession() []com.Trait {
	// We remove 2 traits from the total subset
	var i int = b.randSource.Intn(len(com.AllTraits))
	var j int = b.randSource.Intn(len(com.AllTraits))
	traits := make([]com.Trait, 0, len(com.AllTraits)-1)
	for idx, trait := range com.AllTraits {
		if idx != i && idx != j {
			traits = append(traits, trait)
		}
	}
	fmt.Printf("traits %s", traits)
	return traits

}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
