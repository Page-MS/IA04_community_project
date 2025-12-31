package builder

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

		// Trait distribution (optional - equal distribution if 0)
		EnvironmentalistCoefficient: 0,
		ParentCoefficient:           0,
		IllCoefficient:              0,
		AntisocialCoefficient:       0,
		IndividualisteCoefficient:   0,
	}
}
