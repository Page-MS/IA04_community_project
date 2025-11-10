package grid

import (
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
			cell := grid.GetCell(x, y)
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
