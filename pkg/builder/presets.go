package builder

// Presets provides common simulation configurations

// QuickTestConfig returns a minimal configuration for quick testing
func QuickTestConfig() SimulationConfig {
	return SimulationConfig{
		GridWidth:          8,
		GridHeight:         8,
		NumAgents:          20,
		WorkerProportion:   0.5,
		TeacherProportion:  0.25,
		DoctorProportion:   0.15,
		ResidentProportion: 0.1,
		NumHomes:           3,
		NumFactories:       1,
		NumSchools:         1,
		NumHospitals:       1,
		Seed:               42,
	}
}

// LargeScaleConfig returns a configuration for large-scale testing
func LargeScaleConfig() SimulationConfig {
	return SimulationConfig{
		GridWidth:          30,
		GridHeight:         30,
		NumAgents:          500,
		WorkerProportion:   0.35,
		TeacherProportion:  0.25,
		DoctorProportion:   0.20,
		ResidentProportion: 0.20,
		// Auto-calculate buildings
		Seed: 0,
	}
}

// BalancedConfig returns a balanced configuration
func BalancedConfig() SimulationConfig {
	return SimulationConfig{
		GridWidth:          20,
		GridHeight:         20,
		NumAgents:          300,
		WorkerProportion:   0.25,
		TeacherProportion:  0.25,
		DoctorProportion:   0.25,
		ResidentProportion: 0.25,
		Seed:               0,
	}
}
