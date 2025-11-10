package grid

import (
	"IA04/simulation/pkg/simulation"
	"testing"
)

func TestNewGrid(t *testing.T) {
	width := 4
	height := 4
	grid := NewGrid(width, height)

	if grid.Width() != width {
		t.Errorf("Expected width %d, got %d", width, grid.Width())
	}

	if grid.Height() != height {
		t.Errorf("Expected height %d, got %d", height, grid.Height())
	}

	for y := range height {
		for x := range width {
			cell, ok := grid.GetCell(x, y)
			if !ok {
				t.Errorf("Expected GetCell(%d, %d) to be in bounds", x, y)
				continue
			}
			if cell.GetX() != x || cell.GetY() != y {
				t.Errorf("Expected cell at (%d, %d), got (%d, %d)", x, y, cell.GetX(), cell.GetY())
			}
			if cell.GetBuilding() != nil {
				t.Errorf("Expected no building at cell (%d, %d), got %v", x, y, cell.GetBuilding())
			}
			if len(cell.GetAgentsOnCell()) != 0 {
				t.Errorf("Expected no agents on cell (%d, %d), got %d", x, y, len(cell.GetAgentsOnCell()))
			}
		}
	}
}

func TestGridOutOfBounds(t *testing.T) {
	grid := NewGrid(4, 4)

	tests := []struct {
		x, y int
	}{
		{-1, 0},
		{0, -1},
		{4, 0},
		{0, 4},
		{5, 5},
	}

	for _, test := range tests {
		_, ok := grid.GetCell(test.x, test.y)
		if ok {
			t.Errorf("Expected GetCell(%d, %d) to be out of bounds", test.x, test.y)
		}
	}
}
func TestAddAgentToCell(t *testing.T) {
	grid := NewGrid(4, 4)
	agent := &simulation.Agent{Id: simulation.AgentId("agent1")}

	ok := grid.AddAgentToCell(1, 1, agent)
	if !ok {
		t.Errorf("Expected AddAgentToCell to succeed")
	}
	cell, _ := grid.GetCell(1, 1)
	if len(cell.GetAgentsOnCell()) != 1 || cell.GetAgentsOnCell()[0] != agent {
		t.Errorf("Expected agent to be on cell (1, 1)")
	}
}

func TestRemoveAgentFromCell(t *testing.T) {
	grid := NewGrid(4, 4)
	agent := &simulation.Agent{Id: simulation.AgentId("agent1")}

	grid.AddAgentToCell(1, 1, agent)
	ok := grid.RemoveAgentFromCell(1, 1, agent)
	if !ok {
		t.Errorf("Expected RemoveAgentFromCell to succeed")
	}
	cell, _ := grid.GetCell(1, 1)
	if len(cell.GetAgentsOnCell()) != 0 {
		t.Errorf("Expected no agents on cell (1, 1)")
	}
}

func TestMoveAgentBetweenCells(t *testing.T) {
	grid := NewGrid(4, 4)
	agent := &simulation.Agent{Id: simulation.AgentId("agent1")}

	grid.AddAgentToCell(0, 0, agent)
	ok := grid.MoveAgent(agent, 0, 0, 1, 1)
	if !ok {
		t.Errorf("Expected MoveAgent to succeed")
	}
	dest, _ := grid.GetCell(1, 1)
	if len(dest.GetAgentsOnCell()) != 1 || dest.GetAgentsOnCell()[0] != agent {
		t.Errorf("Expected agent to be on cell (1, 1)")
	}
	origin, _ := grid.GetCell(0, 0)
	if len(origin.GetAgentsOnCell()) != 0 {
		t.Errorf("Expected no agents on origin cell (0, 0)")
	}
}

func TestAddBuildingToCell(t *testing.T) {
	grid := NewGrid(4, 4)
	building := &simulation.Building{Type: simulation.BuildingTypeSchool}

	ok := grid.AddBuildingToCell(2, 2, building)
	if !ok {
		t.Errorf("Expected AddBuildingToCell to succeed")
	}
	cell, _ := grid.GetCell(2, 2)
	if cell.GetBuilding() != building {
		t.Errorf("Expected building to be on cell (2, 2)")
	}
}

func TestRemoveBuildingFromCell(t *testing.T) {
	grid := NewGrid(4, 4)
	building := &simulation.Building{Type: simulation.BuildingTypeSchool}

	grid.AddBuildingToCell(2, 2, building)
	ok := grid.RemoveBuildingFromCell(2, 2)
	if !ok {
		t.Errorf("Expected RemoveBuildingFromCell to succeed")
	}
	cell, _ := grid.GetCell(2, 2)
	if cell.GetBuilding() != nil {
		t.Errorf("Expected no building on cell (2, 2)")
	}
}
