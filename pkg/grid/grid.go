package grid

import (
	com "IA04/simulation/pkg/common"
	"encoding/json"
	"sync"
)

// Grid represents a 2D grid of cells.
// with width * height cells
// readonly
type Grid struct {
	width       int
	height      int
	cells       [][]Cell
	agtPos      map[*com.Agent]com.Position
	buildingPos map[com.Position]*com.Building
	buildings   []*com.Building
	sync.RWMutex
}

func (g *Grid) validateCoordinates(pos com.Position) bool {
	return pos.X >= 0 && pos.X < g.width && pos.Y >= 0 && pos.Y < g.height
}

func (g *Grid) Width() int {
	return g.width
}

func (g *Grid) Height() int {
	return g.height
}

// GetCell returns the cell at (x, y) if in bounds, otherwise returns ok = false
func (g *Grid) GetCell(pos com.Position) (cell Cell, ok bool) {
	if !g.validateCoordinates(pos) {
		return Cell{}, false
	}
	return g.cells[pos.Y][pos.X], true
}

// TODO: check duplicate
func (g *Grid) AddAgentToCell(pos com.Position, agent *com.Agent) (ok bool) {
	if !g.validateCoordinates(pos) {
		return false
	}
	// Don't lock the mutex here, as the caller should have locked it
	g.cells[pos.Y][pos.X].addAgent(agent)
	g.agtPos[agent] = pos
	return true
}

// TODO: handle agent not found
func (g *Grid) RemoveAgentFromCell(pos com.Position, agent *com.Agent) (ok bool) {
	if !g.validateCoordinates(pos) {
		return false
	}
	// Don't lock the mutex here, as the caller should have locked it
	g.cells[pos.Y][pos.X].removeAgent(agent)
	delete(g.agtPos, agent)
	return true
}

func (g *Grid) AddBuildingToCell(pos com.Position, building *com.Building) (ok bool) {
	if !g.validateCoordinates(pos) {
		return false
	}
	g.Lock()
	defer g.Unlock()
	// TODO: check if cell already has a building at this position
	g.cells[pos.Y][pos.X].setBuilding(building)
	return true
}

func (g *Grid) RemoveBuildingFromCell(pos com.Position) (ok bool) {
	if !g.validateCoordinates(pos) {
		return false
	}
	g.Lock()
	defer g.Unlock()
	g.cells[pos.Y][pos.X].setBuilding(nil)
	return true
}

// MoveAgent moves an agent from one cell to another
// Validates inputs only relative to grid bounds
func (g *Grid) MoveAgent(agent *com.Agent, from, to com.Position) (ok bool) {
	if !g.validateCoordinates(from) || !g.validateCoordinates(to) {
		return false
	}
	g.Lock()
	defer g.Unlock()
	ok = g.RemoveAgentFromCell(from, agent)
	ok = ok && g.AddAgentToCell(to, agent)
	return
}

func (g *Grid) GetAgentPosition(agent *com.Agent) (pos com.Position, ok bool) {
	g.Lock()
	defer g.Unlock()
	pos, exists := g.agtPos[agent]
	return pos, exists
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
	g.Lock()
	defer g.Unlock()
	gridJSON := struct {
		Width  int                          `json:"width"`
		Height int                          `json:"height"`
		Cells  [][]Cell                     `json:"cells"`
		Agts   map[com.AgentId]com.Position `json:"agent_positions"`
	}{
		Width:  g.width,
		Height: g.height,
		Cells:  g.cells,
		Agts:   make(map[com.AgentId]com.Position),
	}
	for agent, pos := range g.agtPos {
		gridJSON.Agts[agent.GetId()] = pos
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
		agtPos: make(map[*com.Agent]com.Position),
	}
}

func (g *Grid) GetBuildingPosition(buildType com.BuildingType) (com.Position, bool) {
	g.RLock()
	defer g.RUnlock()
	for y := 0; y < g.height; y++ {
		for x := 0; x < g.width; x++ {
			b := g.cells[y][x].GetBuilding()
			if b != nil && b.Type == buildType {
				return com.Position{X: x, Y: y}, true
			}
		}
	}
	return com.Position{}, false
}

func (g *Grid) GetBuildings() []*com.Building {
	g.RLock()
	defer g.RUnlock()
	var buildings []*com.Building
	for y := 0; y < g.height; y++ {
		for x := 0; x < g.width; x++ {
			b := g.cells[y][x].GetBuilding()
			if b != nil {
				buildings = append(buildings, b)
			}
		}
	}
	return buildings
}
