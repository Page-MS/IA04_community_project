package grid

import (
	"IA04/simulation/pkg/common"
	"encoding/json"
	"fmt"
)

type Cell struct {
	x            int
	y            int
	Building     *common.Building // Current building on the cell, nil if none
	AgentsOnCell []*common.Agent  // Agents currently on the cell, empty if none
}

func newCell(x, y int) Cell {
	return Cell{
		Building:     nil,
		x:            x,
		y:            y,
		AgentsOnCell: []*common.Agent{},
	}
}

// ** Getters (PUBLIC) ** //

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

// ** Setters / Modifiers (PRIVATE) ** //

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

// ** Stringer and JSON Marshalling ** //

// @deprecated
func (c *Cell) String() string {
	content := ""
	if c.Building != nil {
		if c.Building.Type == common.TreeBuild {
			content += "T"
		} else {
			content += "B"
		}
	} else {
		content += "."
	}
	if len(c.AgentsOnCell) > 0 {
		content += fmt.Sprintf("%d", len(c.AgentsOnCell))
	} else {
		content += "."
	}
	return content
}
func (c *Cell) MarshalJSON() ([]byte, error) {
	cellJSON := struct {
		X            int              `json:"x"`
		Y            int              `json:"y"`
		Building     *common.Building `json:"building,omitempty"`
		AgentsOnCell []*common.Agent  `json:"agents_on_cell,omitempty"`
	}{
		X:            c.x,
		Y:            c.y,
		Building:     c.Building,
		AgentsOnCell: c.AgentsOnCell,
	}
	jsonBytes, err := json.Marshal(cellJSON)
	if err != nil {
		return nil, err
	}
	return jsonBytes, nil
}
