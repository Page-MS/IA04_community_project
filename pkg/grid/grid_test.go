package grid

import (
	com "IA04/simulation/pkg/common"
	"testing"
)

// Helper to create and start a grid for tests
func newTestGrid(width, height int) Grid {
	g := NewGrid(width, height)
	g.Start()
	return g
}

func TestNewGrid(t *testing.T) {
	width := 4
	height := 4
	grid := newTestGrid(width, height)
	defer grid.Stop()

	if grid.Width() != width {
		t.Errorf("Expected width %d, got %d", width, grid.Width())
	}

	if grid.Height() != height {
		t.Errorf("Expected height %d, got %d", height, grid.Height())
	}

	for y := range height {
		for x := range width {
			cell, ok := grid.GetCell(com.Position{X: x, Y: y})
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
	grid := newTestGrid(4, 4)
	defer grid.Stop()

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
		_, ok := grid.GetCell(com.Position{X: test.x, Y: test.y})
		if ok {
			t.Errorf("Expected GetCell(%d, %d) to be out of bounds", test.x, test.y)
		}
	}
}
func TestAddAgentToCell(t *testing.T) {
	grid := newTestGrid(4, 4)
	defer grid.Stop()
	agent := &com.Agent{Id: com.AgentId("agent1")}

	ok := grid.AddAgentToCell(com.Position{X: 1, Y: 1}, agent)
	if !ok {
		t.Errorf("Expected AddAgentToCell to succeed")
	}
	cell, _ := grid.GetCell(com.Position{X: 1, Y: 1})
	if len(cell.GetAgentsOnCell()) != 1 || cell.GetAgentsOnCell()[0] != agent {
		t.Errorf("Expected agent to be on cell (1, 1)")
	}
}

func TestRemoveAgentFromCell(t *testing.T) {
	grid := newTestGrid(4, 4)
	defer grid.Stop()
	agent := &com.Agent{Id: com.AgentId("agent1")}

	grid.AddAgentToCell(com.Position{X: 1, Y: 1}, agent)
	ok := grid.RemoveAgentFromCell(com.Position{X: 1, Y: 1}, agent)
	if !ok {
		t.Errorf("Expected RemoveAgentFromCell to succeed")
	}
	cell, _ := grid.GetCell(com.Position{X: 1, Y: 1})
	if len(cell.GetAgentsOnCell()) != 0 {
		t.Errorf("Expected no agents on cell (1, 1)")
	}
}

func TestMoveAgentBetweenCells(t *testing.T) {
	grid := newTestGrid(4, 4)
	defer grid.Stop()
	agent := &com.Agent{Id: com.AgentId("agent1")}

	grid.AddAgentToCell(com.Position{X: 0, Y: 0}, agent)
	ok := grid.MoveAgent(agent, com.Position{X: 0, Y: 0}, com.Position{X: 1, Y: 1})
	if !ok {
		t.Errorf("Expected MoveAgent to succeed")
	}
	dest, _ := grid.GetCell(com.Position{X: 1, Y: 1})
	if len(dest.GetAgentsOnCell()) != 1 || dest.GetAgentsOnCell()[0] != agent {
		t.Errorf("Expected agent to be on cell (1, 1)")
	}
	origin, _ := grid.GetCell(com.Position{X: 0, Y: 0})
	if len(origin.GetAgentsOnCell()) != 0 {
		t.Errorf("Expected no agents on origin cell (0, 0)")
	}
}

func TestAddBuildingToCell(t *testing.T) {
	grid := newTestGrid(4, 4)
	defer grid.Stop()
	building := &com.Building{Type: com.SchoolBuild}

	ok := grid.AddBuildingToCell(com.Position{X: 2, Y: 2}, building)
	if !ok {
		t.Errorf("Expected AddBuildingToCell to succeed")
	}
	cell, _ := grid.GetCell(com.Position{X: 2, Y: 2})
	if cell.GetBuilding() != building {
		t.Errorf("Expected building to be on cell (2, 2)")
	}
}

func TestRemoveBuildingFromCell(t *testing.T) {
	grid := newTestGrid(4, 4)
	defer grid.Stop()
	building := &com.Building{Type: com.SchoolBuild}

	grid.AddBuildingToCell(com.Position{X: 2, Y: 2}, building)
	ok := grid.RemoveBuildingFromCell(com.Position{X: 2, Y: 2})
	if !ok {
		t.Errorf("Expected RemoveBuildingFromCell to succeed")
	}
	cell, _ := grid.GetCell(com.Position{X: 2, Y: 2})
	if cell.GetBuilding() != nil {
		t.Errorf("Expected no building on cell (2, 2)")
	}
}
