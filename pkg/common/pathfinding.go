package common

import (
	"container/heap"
	"fmt"
	"math"
)

// AStar calcul optimal
func AStar(start, goal Position, e EnvironnementForAgent, agentId AgentId) []Position {
	if e == nil {
		fmt.Println("AStar: EnvironnementForAgent est nil")
		return nil
	}

	width := e.GetWidth()
	height := e.GetHeight()
	if width <= 0 || height <= 0 {
		fmt.Println("AStar: dimensions invalides de la grille")
		return nil
	}

	openSet := &PriorityQueue{}
	heap.Init(openSet)

	startNode := &Node{pos: start}
	startNode.hCost = heuristic(start, goal)
	startNode.fCost = startNode.hCost
	heap.Push(openSet, startNode)

	gScore := map[Position]float64{start: 0}
	cameFrom := make(map[Position]Position)
	closed := make(map[Position]bool)

	maxIter := width * height * 10
	iter := 0

	for openSet.Len() > 0 {
		iter++
		if iter > maxIter {
			fmt.Println("AStar: limite d'itérations atteinte")
			return nil
		}

		current := heap.Pop(openSet).(*Node)
		if closed[current.pos] {
			continue
		}
		if current.pos == goal {
			return reconstructPathFromMap(cameFrom, current.pos)
		}

		closed[current.pos] = true

		for _, d := range directions {
			neighbor := Position{X: current.pos.X + d.X, Y: current.pos.Y + d.Y}

			if neighbor.X < 0 || neighbor.Y < 0 || neighbor.X >= width || neighbor.Y >= height {
				continue
			}

			if neighbor != goal && !isPositionFreeForAgent(e, neighbor, agentId) {
				continue
			}

			moveCost := distanceCost(current.pos, neighbor)
			tentativeG := gScore[current.pos] + moveCost

			if oldG, ok := gScore[neighbor]; !ok || tentativeG < oldG {
				cameFrom[neighbor] = current.pos
				gScore[neighbor] = tentativeG
				h := heuristic(neighbor, goal)
				heap.Push(openSet, &Node{pos: neighbor, gCost: tentativeG, hCost: h, fCost: tentativeG + h})
			}
		}
	}
	return nil
}

// Node & PriorityQueue
type Node struct {
	pos   Position
	gCost float64
	hCost float64
	fCost float64
	index int
}

type PriorityQueue []*Node

func (pq PriorityQueue) Len() int            { return len(pq) }
func (pq PriorityQueue) Less(i, j int) bool  { return pq[i].fCost < pq[j].fCost }
func (pq PriorityQueue) Swap(i, j int)       { pq[i], pq[j] = pq[j], pq[i]; pq[i].index = i; pq[j].index = j }
func (pq *PriorityQueue) Push(x interface{}) { *pq = append(*pq, x.(*Node)) }
func (pq *PriorityQueue) Pop() interface{} {
	old := *pq
	item := old[len(old)-1]
	*pq = old[:len(old)-1]
	return item
}

// Utilitaires
func heuristic(a, b Position) float64 { return math.Abs(float64(a.X-b.X)) + math.Abs(float64(a.Y-b.Y)) }
func distanceCost(a, b Position) float64 {
	if abs(a.X-b.X)+abs(a.Y-b.Y) == 2 {
		return math.Sqrt2
	}
	return 1
}
func abs(x int) float64 { return math.Abs(float64(x)) }

var directions = []Position{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {1, -1}, {-1, 1}, {-1, -1}}

func reconstructPathFromMap(cameFrom map[Position]Position, current Position) []Position {
	var path []Position
	for path = []Position{current}; ; {
		parent, ok := cameFrom[current]
		if !ok {
			break
		}
		path = append([]Position{parent}, path...)
		current = parent
	}
	return path
}

func isPositionFreeForAgent(e EnvironnementForAgent, pos Position, agentId AgentId) bool {
	for _, other := range e.GetAllAgents() {
		if other == nil || other.Id == agentId {
			continue
		}
		otherPos, ok := e.GetPositionOf(other.Id)
		if ok && otherPos == pos {
			return false
		}
		if other.PathIndex < len(other.Path) && other.PathIndex >= 0 {
			if other.Path[other.PathIndex] == pos {
				return false
			}
		}
	}
	return true
}
