package grid

import (
	"IA04/simulation/pkg/common"
	"encoding/json"
)

// Grid represents a 2D grid of cells.
// with width * height cells
// readonly
type Grid struct {
	width  int
	height int
	cells  [][]Cell
}

func (g *Grid) validateCoordinates(pos common.Position) bool {
	return pos.X >= 0 && pos.X < g.width && pos.Y >= 0 && pos.Y < g.height
}

func (g *Grid) Width() int {
	return g.width
}

func (g *Grid) Height() int {
	return g.height
}

// GetCell returns the cell at (x, y) if in bounds, otherwise returns ok = false
func (g *Grid) GetCell(pos common.Position) (cell Cell, ok bool) {
	if !g.validateCoordinates(pos) {
		return Cell{}, false
	}
	return g.cells[pos.Y][pos.X], true
}

// TODO: check duplicate
func (g *Grid) AddAgentToCell(pos common.Position, agent *common.Agent) (ok bool) {
	if !g.validateCoordinates(pos) {
		return false
	}
	g.cells[pos.Y][pos.X].addAgent(agent)
	return true
}

// TODO: handle agent not found
func (g *Grid) RemoveAgentFromCell(pos common.Position, agent *common.Agent) (ok bool) {
	if !g.validateCoordinates(pos) {
		return false
	}
	g.cells[pos.Y][pos.X].removeAgent(agent)
	return true
}

func (g *Grid) AddBuildingToCell(pos common.Position, building *common.Building) (ok bool) {
	if !g.validateCoordinates(pos) {
		return false
	}
	g.cells[pos.Y][pos.X].setBuilding(building)
	return true
}

func (g *Grid) RemoveBuildingFromCell(pos common.Position) (ok bool) {
	if !g.validateCoordinates(pos) {
		return false
	}
	g.cells[pos.Y][pos.X].setBuilding(nil)
	return true
}

func (g *Grid) MoveAgent(agent *common.Agent, from, to common.Position) (ok bool) {
	ok = g.RemoveAgentFromCell(from, agent)
	ok = ok && g.AddAgentToCell(to, agent)
	return
}

// Placeholder String method for Grid for visualization
func (g *Grid) String() string {
	result := ""
	for y := 0; y < g.height; y++ {
		for x := 0; x < g.width; x++ {
			cell := g.cells[y][x]
			result += cell.String() + " "
		}
		result += "\n"
	}
	return result
}

func (g Grid) MarshalJSON() ([]byte, error) {
	gridJSON := struct {
		Width  int      `json:"width"`
		Height int      `json:"height"`
		Cells  [][]Cell `json:"cells"`
	}{
		Width:  g.width,
		Height: g.height,
		Cells:  g.cells,
	}
	jsonBytes, err := json.Marshal(gridJSON)
	if err != nil {
		return nil, err
	}
	return jsonBytes, nil
}

func NewGrid(width, height int) Grid {
	cells := make([][]Cell, height)
	for y := range height {
		cells[y] = make([]Cell, width)
		for x := range width {
			cells[y][x] = newCell(x, y)
		}
	}
	return Grid{
		width:  width,
		height: height,
		cells:  cells,
	}
}
