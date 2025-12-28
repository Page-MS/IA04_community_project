package builder

import (
	com "IA04/simulation/pkg/common"
	sim "IA04/simulation/pkg/simulation"
	"fmt"
	"math/rand"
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

	// Building configuration (optional - if 0, will auto-calculate)
	NumHomes     int
	NumFactories int
	NumSchools   int
	NumHospitals int

	// Randomization seed (optional - 0 means use current time)
	Seed int64
}

func DefaultConfig() SimulationConfig {
	return SimulationConfig{
		GridWidth:          15,
		GridHeight:         15,
		NumAgents:          200,
		WorkerProportion:   0.25,
		TeacherProportion:  0.25,
		DoctorProportion:   0.25,
		ResidentProportion: 0.25,
		// Buildings will be auto-calculated
		NumHomes:     0,
		NumFactories: 0,
		NumSchools:   0,
		NumHospitals: 0,
		Seed:         0,
	}
}

func SmallTestConfig() SimulationConfig {
	return SimulationConfig{
		GridWidth:          10,
		GridHeight:         10,
		NumAgents:          50,
		WorkerProportion:   0.4,
		TeacherProportion:  0.2,
		DoctorProportion:   0.2,
		ResidentProportion: 0.2,
		NumHomes:           5,
		NumFactories:       2,
		NumSchools:         1,
		NumHospitals:       1,
		Seed:               0,
	}
}

type SimulationBuilder struct {
	config SimulationConfig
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

	// Set seed if specified
	if config.Seed != 0 {
		rand.Seed(config.Seed)
	}

	return &SimulationBuilder{config: config}
}

func (b *SimulationBuilder) Build() *sim.Simulation {
	simu := sim.NewSimulation(b.config.GridWidth, b.config.GridHeight)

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

func (b *SimulationBuilder) createBuildings() []*com.Building {
	buildings := []*com.Building{}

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
			Type:     com.HomeBuild,
			Position: b.randomPosition(),
		})
	}

	// Create factories
	for range numFactories {
		buildings = append(buildings, &com.Building{
			Type:     com.FactoryBuild,
			Position: b.randomPosition(),
		})
	}

	// Create schools
	for range numSchools {
		buildings = append(buildings, &com.Building{
			Type:     com.SchoolBuild,
			Position: b.randomPosition(),
		})
	}

	// Create hospitals
	for range numHospitals {
		buildings = append(buildings, &com.Building{
			Type:     com.HospitalBuild,
			Position: b.randomPosition(),
		})
	}

	return buildings
}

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

func (b *SimulationBuilder) generateAgents(
	count int,
	profession com.Profession,
	homes []*com.Building,
	workplaces []*com.Building,
) []*com.Agent {
	agents := make([]*com.Agent, 0, count)

	for i := range count {
		traits := b.getRandomTraitSubset()
		baseStart := 8
		baseEnd := 17
		startWorkOffset := rand.Intn(3) - 1 // -1, 0 ou +1

		agent := &com.Agent{
			Id:            com.AgentId(fmt.Sprintf("agt_%s_%d", profession, i+1)),
			Name:          fmt.Sprintf("%s %d", profession, i+1),
			Traits:        traits,
			Profession:    profession,
			Home:          homes[i%len(homes)],
			Work:          workplaces[i%len(workplaces)],
			GoingToWork:   true,
			Alive:         true,
			WorkStartHour: baseStart + startWorkOffset,
			WorkEndHour:   baseEnd + startWorkOffset,
		}

		agents = append(agents, agent)
	}

	return agents
}

func (b *SimulationBuilder) getRandomTraitSubset() []com.Trait {
	numTraits := rand.Intn(len(com.AllTraits)) + 1 // At least one trait
	perm := rand.Perm(len(com.AllTraits))
	traits := make([]com.Trait, 0, numTraits)
	for i := range numTraits {
		traits = append(traits, com.AllTraits[perm[i]])
	}
	return traits
}

func (b *SimulationBuilder) randomPosition() com.Position {
	return com.Position{
		X: rand.Intn(b.config.GridWidth),
		Y: rand.Intn(b.config.GridHeight),
	}
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
