package grid

import (
	com "IA04/simulation/pkg/common"
	"encoding/json"
)

// Command types for the grid actor
type cmdType int

const (
	cmdGetCell cmdType = iota
	cmdAddAgent
	cmdRemoveAgent
	cmdMoveAgent
	cmdAddBuilding
	cmdRemoveBuilding
	cmdGetAgentPos
	cmdGetBuildingPos
	cmdGetBuildings
	cmdMarshalJSON
	cmdString
	cmdStop
)

// Command sent to the grid actor
type gridCmd struct {
	typ       cmdType
	pos       com.Position
	pos2      com.Position // for move operations
	agent     *com.Agent
	building  *com.Building
	buildType com.BuildingType
	reply     chan any
}

// Grid represents a 2D grid of cells managed by an actor goroutine
type Grid struct {
	width   int
	height  int
	cells   [][]Cell
	agtPos  map[*com.Agent]com.Position
	cmdChan chan gridCmd
	done    chan struct{}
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

// Start launches the grid actor goroutine
func (g *Grid) Start() {
	go g.run()
}

// Stop terminates the grid actor
func (g *Grid) Stop() {
	close(g.done)
}

// run is the main loop of the grid actor
func (g *Grid) run() {
	for {
		select {
		case <-g.done:
			return
		case cmd := <-g.cmdChan:
			g.handleCommand(cmd)
		}
	}
}

func (g *Grid) handleCommand(cmd gridCmd) {
	switch cmd.typ {
	case cmdGetCell:
		if !g.validateCoordinates(cmd.pos) {
			cmd.reply <- nil
		} else {
			cmd.reply <- g.cells[cmd.pos.Y][cmd.pos.X]
		}

	case cmdAddAgent:
		ok := g.addAgentInternal(cmd.pos, cmd.agent)
		cmd.reply <- ok

	case cmdRemoveAgent:
		ok := g.removeAgentInternal(cmd.pos, cmd.agent)
		cmd.reply <- ok

	case cmdMoveAgent:
		ok := g.moveAgentInternal(cmd.agent, cmd.pos, cmd.pos2)
		cmd.reply <- ok

	case cmdAddBuilding:
		ok := g.addBuildingInternal(cmd.pos, cmd.building)
		cmd.reply <- ok

	case cmdRemoveBuilding:
		ok := g.removeBuildingInternal(cmd.pos)
		cmd.reply <- ok

	case cmdGetAgentPos:
		pos, exists := g.agtPos[cmd.agent]
		if exists {
			cmd.reply <- pos
		} else {
			cmd.reply <- nil
		}

	case cmdGetBuildingPos:
		pos, ok := g.getBuildingPosInternal(cmd.buildType)
		if ok {
			cmd.reply <- pos
		} else {
			cmd.reply <- nil
		}

	case cmdGetBuildings:
		cmd.reply <- g.getBuildingsInternal()

	case cmdMarshalJSON:
		data, err := g.marshalJSONInternal()
		if err != nil {
			cmd.reply <- nil
		} else {
			cmd.reply <- data
		}

	case cmdString:
		cmd.reply <- g.stringInternal()
	}
}

func (g *Grid) addAgentInternal(pos com.Position, agent *com.Agent) bool {
	if !g.validateCoordinates(pos) {
		return false
	}
	g.cells[pos.Y][pos.X].addAgent(agent)
	g.agtPos[agent] = pos
	return true
}

func (g *Grid) removeAgentInternal(pos com.Position, agent *com.Agent) bool {
	if !g.validateCoordinates(pos) {
		return false
	}
	g.cells[pos.Y][pos.X].removeAgent(agent)
	delete(g.agtPos, agent)
	return true
}

func (g *Grid) moveAgentInternal(agent *com.Agent, from, to com.Position) bool {
	if !g.validateCoordinates(from) || !g.validateCoordinates(to) {
		return false
	}
	g.cells[from.Y][from.X].removeAgent(agent)
	g.cells[to.Y][to.X].addAgent(agent)
	g.agtPos[agent] = to
	return true
}

func (g *Grid) addBuildingInternal(pos com.Position, building *com.Building) bool {
	if !g.validateCoordinates(pos) {
		return false
	}
	g.cells[pos.Y][pos.X].setBuilding(building)
	return true
}

func (g *Grid) removeBuildingInternal(pos com.Position) bool {
	if !g.validateCoordinates(pos) {
		return false
	}
	g.cells[pos.Y][pos.X].setBuilding(nil)
	return true
}

func (g *Grid) getBuildingPosInternal(buildType com.BuildingType) (com.Position, bool) {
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

func (g *Grid) getBuildingsInternal() []*com.Building {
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

func (g *Grid) stringInternal() string {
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

func (g *Grid) marshalJSONInternal() ([]byte, error) {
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
	return json.Marshal(gridJSON)
}

// Public API

func (g *Grid) GetCell(pos com.Position) (cell Cell, ok bool) {
	reply := make(chan any, 1)
	g.cmdChan <- gridCmd{typ: cmdGetCell, pos: pos, reply: reply}
	result := <-reply
	if result == nil {
		return Cell{}, false
	}
	return result.(Cell), true
}

func (g *Grid) AddAgentToCell(pos com.Position, agent *com.Agent) bool {
	reply := make(chan any, 1)
	g.cmdChan <- gridCmd{typ: cmdAddAgent, pos: pos, agent: agent, reply: reply}
	return (<-reply).(bool)
}

func (g *Grid) RemoveAgentFromCell(pos com.Position, agent *com.Agent) bool {
	reply := make(chan any, 1)
	g.cmdChan <- gridCmd{typ: cmdRemoveAgent, pos: pos, agent: agent, reply: reply}
	return (<-reply).(bool)
}

func (g *Grid) MoveAgent(agent *com.Agent, from, to com.Position) bool {
	reply := make(chan any, 1)
	g.cmdChan <- gridCmd{typ: cmdMoveAgent, agent: agent, pos: from, pos2: to, reply: reply}
	return (<-reply).(bool)
}

func (g *Grid) AddBuildingToCell(pos com.Position, building *com.Building) bool {
	reply := make(chan any, 1)
	g.cmdChan <- gridCmd{typ: cmdAddBuilding, pos: pos, building: building, reply: reply}
	return (<-reply).(bool)
}

func (g *Grid) RemoveBuildingFromCell(pos com.Position) bool {
	reply := make(chan any, 1)
	g.cmdChan <- gridCmd{typ: cmdRemoveBuilding, pos: pos, reply: reply}
	return (<-reply).(bool)
}

func (g *Grid) GetAgentPosition(agent *com.Agent) (pos com.Position, ok bool) {
	reply := make(chan any, 1)
	g.cmdChan <- gridCmd{typ: cmdGetAgentPos, agent: agent, reply: reply}
	result := <-reply
	if result == nil {
		return com.Position{}, false
	}
	return result.(com.Position), true
}

func (g *Grid) GetBuildingPosition(buildType com.BuildingType) (com.Position, bool) {
	reply := make(chan any, 1)
	g.cmdChan <- gridCmd{typ: cmdGetBuildingPos, buildType: buildType, reply: reply}
	result := <-reply
	if result == nil {
		return com.Position{}, false
	}
	return result.(com.Position), true
}

func (g *Grid) GetBuildings() []*com.Building {
	reply := make(chan any, 1)
	g.cmdChan <- gridCmd{typ: cmdGetBuildings, reply: reply}
	return (<-reply).([]*com.Building)
}

func (g *Grid) String() string {
	reply := make(chan any, 1)
	g.cmdChan <- gridCmd{typ: cmdString, reply: reply}
	return (<-reply).(string)
}

func (g *Grid) MarshalJSON() ([]byte, error) {
	reply := make(chan any, 1)
	g.cmdChan <- gridCmd{typ: cmdMarshalJSON, reply: reply}
	result := <-reply
	if result == nil {
		return nil, nil
	}
	return result.([]byte), nil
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
		width:   width,
		height:  height,
		cells:   cells,
		agtPos:  make(map[*com.Agent]com.Position),
		cmdChan: make(chan gridCmd, 100), // buffered for performance
		done:    make(chan struct{}),
	}
}
