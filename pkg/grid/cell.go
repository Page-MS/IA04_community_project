package grid

import (
	"IA04/simulation/pkg/common"
)

type CellInterface interface {
	// Public facing methods
	GetX() int
	GetY() int
	GetBuilding() *common.Building
	GetAgentsOnCell() []*common.Agent
	// Internal methods (used by grid package)
	newCell(x, y int) Cell
	setBuilding(building *common.Building)
	addAgent(agent *common.Agent)
	removeAgent(agent *common.Agent)
}

type Cell struct {
	// Current building on the cell, nil if none
	Building *common.Building
	// X and Y coordinates of the cell in the grid
	x int
	y int
	// Agents currently on the cell, empty if none
	AgentsOnCell []*common.Agent
}

func (c *Cell) GetX() int {
	return c.x
}

func (c *Cell) GetY() int {
	return c.y
}

func (c *Cell) GetBuilding() *common.Building {
	return c.Building
}

func (c *Cell) GetAgentsOnCell() []*common.Agent {
	return c.AgentsOnCell
}

func (c *Cell) setBuilding(building *common.Building) {
	c.Building = building
}

func (c *Cell) addAgent(agent *common.Agent) {
	c.AgentsOnCell = append(c.AgentsOnCell, agent)
}

func (c *Cell) removeAgent(agent *common.Agent) {
	for i, a := range c.AgentsOnCell {
		if a == agent {
			c.AgentsOnCell = append(c.AgentsOnCell[:i], c.AgentsOnCell[i+1:]...)
			return
		}
	}
}

// String representation of the cell for debugging
func (c *Cell) String() string {
	if c.Building != nil {
		return "B"
	} else if len(c.AgentsOnCell) > 0 {
		return "A"
	} else {
		return "."
	}
}

func newCell(x, y int) Cell {
	return Cell{
		Building:     nil,
		x:            x,
		y:            y,
		AgentsOnCell: []*common.Agent{},
	}
}
