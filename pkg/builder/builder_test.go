package builder

import (
	"encoding/json"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	config := DefaultConfig()

	if config.GridWidth != 15 || config.GridHeight != 15 {
		t.Errorf("Expected grid 15x15, got %dx%d", config.GridWidth, config.GridHeight)
	}

	if config.NumAgents != 200 {
		t.Errorf("Expected 200 agents, got %d", config.NumAgents)
	}

	total := config.WorkerProportion + config.TeacherProportion +
		config.DoctorProportion + config.ResidentProportion
	if total != 1.0 {
		t.Errorf("Expected proportions to sum to 1.0, got %f", total)
	}
}

func TestNewBuilder(t *testing.T) {
	config := SimulationConfig{
		GridWidth:          10,
		GridHeight:         10,
		NumAgents:          50,
		WorkerProportion:   0.4,
		TeacherProportion:  0.3,
		DoctorProportion:   0.2,
		ResidentProportion: 0.1,
	}

	builder := NewBuilder(config)
	if builder == nil {
		t.Fatal("Expected builder to be created")
	}

	simu := builder.Build()
	if simu == nil {
		t.Fatal("Expected simulation to be created")
	}

	if simu.Environnement == nil {
		t.Fatal("Expected environment to be created")
	}
}

func TestSimulationParamsJSON(t *testing.T) {
	params := SimulationParams{
		AreaWidth:          15,
		AreaHeight:         15,
		NumAgents:          100,
		WorkerProportion:   0.3,
		TeacherProportion:  0.3,
		DoctorProportion:   0.2,
		ResidentProportion: 0.2,
	}

	data, err := json.Marshal(params)
	if err != nil {
		t.Fatalf("Failed to marshal params: %v", err)
	}

	var decoded SimulationParams
	err = json.Unmarshal(data, &decoded)
	if err != nil {
		t.Fatalf("Failed to unmarshal params: %v", err)
	}

	if decoded.AreaWidth != params.AreaWidth {
		t.Errorf("Expected area_width %d, got %d", params.AreaWidth, decoded.AreaWidth)
	}
}

func TestSimulationParamsValidation(t *testing.T) {
	tests := []struct {
		name    string
		params  SimulationParams
		wantErr bool
	}{
		{
			name: "Valid params",
			params: SimulationParams{
				AreaWidth:         15,
				AreaHeight:        15,
				NumAgents:         100,
				WorkerProportion:  0.5,
				TeacherProportion: 0.5,
			},
			wantErr: false,
		},
		{
			name: "Invalid dimensions",
			params: SimulationParams{
				AreaWidth:         0,
				AreaHeight:        15,
				NumAgents:         100,
				WorkerProportion:  0.5,
				TeacherProportion: 0.5,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.params.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestPresets(t *testing.T) {
	configs := []SimulationConfig{
		DefaultConfig(),
		SmallTestConfig(),
		QuickTestConfig(),
		BalancedConfig(),
		LargeScaleConfig(),
	}

	for _, config := range configs {
		if config.GridWidth <= 0 || config.GridHeight <= 0 {
			t.Error("Invalid grid dimensions")
		}
		if config.NumAgents <= 0 {
			t.Error("Invalid agent count")
		}
	}
}
