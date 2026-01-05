package builder

import (
	"encoding/json"
	"fmt"
)

type SimulationParams struct {
	// Grid dimensions
	AreaWidth  int `json:"area_width"`
	AreaHeight int `json:"area_height"`

	// Agent configuration
	NumAgents          int     `json:"num_agents"`
	WorkerProportion   float64 `json:"worker_proportion"`
	TeacherProportion  float64 `json:"teacher_proportion"`
	DoctorProportion   float64 `json:"doctor_proportion"`
	ResidentProportion float64 `json:"resident_proportion"`

	// Trait distribution
	EnvironmentalistCoefficient int `json:"environmentalist_coefficient,omitempty"`
	ParentCoefficient           int `json:"parent_coefficient,omitempty"`
	IllCoefficient              int `json:"ill_coefficient,omitempty"`
	AntisocialCoefficient       int `json:"antisocial_coefficient,omitempty"`
	IndividualisteCoefficient   int `json:"individualiste_coefficient,omitempty"`

	// Building configuration (optional)
	NumHomes     int `json:"num_homes,omitempty"`
	NumFactories int `json:"num_factories,omitempty"`
	NumSchools   int `json:"num_schools,omitempty"`
	NumHospitals int `json:"num_hospitals,omitempty"`

	// Randomization seed (optional)
	Seed int64 `json:"seed,omitempty"`
}

func (p SimulationParams) ToConfig() SimulationConfig {
	return SimulationConfig{
		GridWidth:          p.AreaWidth,
		GridHeight:         p.AreaHeight,
		NumAgents:          p.NumAgents,
		WorkerProportion:   p.WorkerProportion,
		TeacherProportion:  p.TeacherProportion,
		DoctorProportion:   p.DoctorProportion,
		ResidentProportion: p.ResidentProportion,

		EnvironmentalistCoefficient: p.EnvironmentalistCoefficient,
		ParentCoefficient:           p.ParentCoefficient,
		IllCoefficient:              p.IllCoefficient,
		AntisocialCoefficient:       p.AntisocialCoefficient,
		IndividualisteCoefficient:   p.IndividualisteCoefficient,

		NumHomes:     p.NumHomes,
		NumFactories: p.NumFactories,
		NumSchools:   p.NumSchools,
		NumHospitals: p.NumHospitals,
		Seed:         p.Seed,
	}
}

func FromConfig(config SimulationConfig) SimulationParams {
	return SimulationParams{
		AreaWidth:  config.GridWidth,
		AreaHeight: config.GridHeight,
		NumAgents:  config.NumAgents,

		WorkerProportion:   config.WorkerProportion,
		TeacherProportion:  config.TeacherProportion,
		DoctorProportion:   config.DoctorProportion,
		ResidentProportion: config.ResidentProportion,

		EnvironmentalistCoefficient: config.EnvironmentalistCoefficient,
		ParentCoefficient:           config.ParentCoefficient,
		IllCoefficient:              config.IllCoefficient,
		AntisocialCoefficient:       config.AntisocialCoefficient,
		IndividualisteCoefficient:   config.IndividualisteCoefficient,

		NumHomes:     config.NumHomes,
		NumFactories: config.NumFactories,
		NumSchools:   config.NumSchools,
		NumHospitals: config.NumHospitals,
		Seed:         config.Seed,
	}
}

func (p SimulationParams) Validate() error {
	if p.AreaWidth <= 0 || p.AreaHeight <= 0 {
		return fmt.Errorf("area dimensions must be positive")
	}
	if p.NumAgents <= 0 {
		return fmt.Errorf("number of agents must be positive")
	}

	total := p.WorkerProportion + p.TeacherProportion +
		p.DoctorProportion + p.ResidentProportion
	if total <= 0 {
		return fmt.Errorf("at least one profession proportion must be positive")
	}

	return nil
}

func DefaultParams() SimulationParams {
	return SimulationParams{
		AreaWidth:          15,
		AreaHeight:         15,
		NumAgents:          200,
		WorkerProportion:   0.25,
		TeacherProportion:  0.25,
		DoctorProportion:   0.25,
		ResidentProportion: 0.25,
	}
}

func (p SimulationParams) MarshalJSON() ([]byte, error) {
	type Alias SimulationParams
	return json.Marshal(Alias(p))
}

func (p *SimulationParams) UnmarshalJSON(data []byte) error {
	type Alias SimulationParams
	aux := &Alias{}
	if err := json.Unmarshal(data, aux); err != nil {
		return err
	}
	*p = SimulationParams(*aux)
	return nil
}
