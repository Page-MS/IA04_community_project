package grid

import (
	"IA04/simulation/pkg/common"
	"encoding/json"
)

type GridInterface interface {
	Width() int
	Height() int
	GetCell(x, y int) (Cell, bool)
	AddAgentToCell(x, y int, agent *common.Agent) bool
	RemoveAgentFromCell(x, y int, agent *common.Agent) bool
	AddBuildingToCell(x, y int, building *common.Building) bool
	RemoveBuildingFromCell(x, y int) bool
	MoveAgent(agent *common.Agent, fromX, fromY, toX, toY int) bool
	String() string
	MarshalJSON() ([]byte, error)
}

// Grid represents a 2D grid of cells.
// with width x height cells
type Grid struct {
	width  int
	height int
	cells  [][]Cell
}

// Ensure Grid implements GridInterface
var _ GridInterface = &Grid{}

func (g *Grid) validateCoordinates(x, y int) bool {
	return x >= 0 && x < g.width && y >= 0 && y < g.height
}

func (g *Grid) Width() int {
	return g.width
}

func (g *Grid) Height() int {
	return g.height
}

// GetCell returns the cell at (x, y) if in bounds, otherwise returns ok = false
func (g *Grid) GetCell(x, y int) (cell Cell, ok bool) {
	if !g.validateCoordinates(x, y) {
		return Cell{}, false
	}
	return g.cells[y][x], true
}

// TODO: check duplicate
func (g *Grid) AddAgentToCell(x, y int, agent *common.Agent) (ok bool) {
	if !g.validateCoordinates(x, y) {
		return false
	}
	g.cells[y][x].addAgent(agent)
	return true
}

// TODO: handle agent not found
func (g *Grid) RemoveAgentFromCell(x, y int, agent *common.Agent) (ok bool) {
	if !g.validateCoordinates(x, y) {
		return false
	}
	g.cells[y][x].removeAgent(agent)
	return true
}

func (g *Grid) AddBuildingToCell(x, y int, building *common.Building) (ok bool) {
	if !g.validateCoordinates(x, y) {
		return false
	}
	g.cells[y][x].setBuilding(building)
	return true
}

func (g *Grid) RemoveBuildingFromCell(x, y int) (ok bool) {
	if !g.validateCoordinates(x, y) {
		return false
	}
	g.cells[y][x].setBuilding(nil)
	return true
}

func (g *Grid) MoveAgent(agent *common.Agent, fromX, fromY, toX, toY int) (ok bool) {
	ok = g.RemoveAgentFromCell(fromX, fromY, agent)
	ok = ok && g.AddAgentToCell(toX, toY, agent)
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

func (g *Grid) MarshalJSON() ([]byte, error) {
	gridJSON := struct {
		Width  int      `json:"width"`
		Height int      `json:"height"`
		Cells  [][]Cell `json:"cells"`
	}{
		Width:  g.width,
		Height: g.height,
		Cells:  g.cells,
	}
	jsonBytes, _ := json.Marshal(gridJSON)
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
