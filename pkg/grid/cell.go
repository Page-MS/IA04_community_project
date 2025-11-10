package grid

import "IA04/simulation/pkg/simulation"

type CellInterface interface {
	// Public facing methods
	GetX() int
	GetY() int
	GetBuilding() *simulation.BuildingType
	GetAgentsOnCell() []*simulation.Agent
	// Internal methods (used by grid package)
	newCell(x, y int) Cell
	setBuilding(building *simulation.BuildingType)
	addAgent(agent *simulation.Agent)
	removeAgent(agent *simulation.Agent)
}

type Cell struct {
	// Current building on the cell, nil if none
	Building *simulation.BuildingType
	// X and Y coordinates of the cell in the grid
	x int
	y int
	// Agents currently on the cell, empty if none
	AgentsOnCell []*simulation.Agent
}

func (c *Cell) GetX() int {
	return c.x
}

func (c *Cell) GetY() int {
	return c.y
}

func (c *Cell) GetBuilding() *simulation.BuildingType {
	return c.Building
}

func (c *Cell) GetAgentsOnCell() []*simulation.Agent {
	return c.AgentsOnCell
}

func (c *Cell) setBuilding(building *simulation.BuildingType) {
	c.Building = building
}

func (c *Cell) addAgent(agent *simulation.Agent) {
	c.AgentsOnCell = append(c.AgentsOnCell, agent)
}

func (c *Cell) removeAgent(agent *simulation.Agent) {
	for i, a := range c.AgentsOnCell {
		if a == agent {
			c.AgentsOnCell = append(c.AgentsOnCell[:i], c.AgentsOnCell[i+1:]...)
			return
		}
	}
}

func newCell(x, y int) Cell {
	return Cell{
		Building:     nil,
		x:            x,
		y:            y,
		AgentsOnCell: []*simulation.Agent{},
	}
}
