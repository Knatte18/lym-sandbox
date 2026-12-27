// Package steering chooses the direction of a snake's next step: to the food, on for as long as it can live, or into a wall.
package steering

import (
	"slices"

	"github.com/Knatte18/lym-test/snake/player/gameclient"
)

var directions = []string{"up", "right", "down", "left"}

// board is the size of a board in cells.
type board struct {
	width, height int
}

// ToFood returns the direction of the next step on a free way to the food that leaves the snake a way out.
// While there is none, it returns a direction that keeps the snake alive for long.
func ToFood(state gameclient.State) string {
	b := board{state.Config.Width, state.Config.Height}
	food, _ := state.Food()
	path := b.shortestPath(state.Snake, func(c gameclient.Cell) bool { return c == food })
	if path != nil {
		eaten := follow(state.Snake, path)
		if len(eaten) == b.width*b.height || b.pathToTail(eaten) != nil {
			return directionTo(state.Snake[0], path[0])
		}
	}
	return b.survive(state)
}

// ToWall returns the direction of the next step on the shortest free way into a wall.
// While there is none, it returns a direction that keeps the snake alive for long.
func ToWall(state gameclient.State) string {
	b := board{state.Config.Width, state.Config.Height}
	head := state.Snake[0]
	for _, direction := range directions {
		if !b.holds(head.Beside(direction)) {
			return direction
		}
	}
	path := b.shortestPath(state.Snake, func(c gameclient.Cell) bool {
		return c.X == 0 || c.Y == 0 || c.X == b.width-1 || c.Y == b.height-1
	})
	if path == nil {
		return b.survive(state)
	}
	return directionTo(head, path[0])
}

// survive returns the direction from which the way to the snake's tail is longest, so that the snake has room to follow it.
// Without a way to the tail it returns the direction with the most cells in reach, and the present one when none is free.
func (b board) survive(state gameclient.State) string {
	food, _ := state.Food()
	best, bestRoom := state.Direction, 0
	for _, direction := range directions {
		next := state.Snake[0].Beside(direction)
		if !b.holds(next) || slices.Contains(state.Snake[:len(state.Snake)-1], next) {
			continue
		}
		moved := append([]gameclient.Cell{next}, state.Snake...)
		if next != food {
			moved = moved[:len(moved)-1]
		}
		var room int
		if path := b.pathToTail(moved); path != nil {
			// More than any count of cells in reach, so that a way to the tail always comes first.
			room = b.width*b.height + len(path)
		} else {
			room = 1 + b.countReachable(moved)
		}
		if room > bestRoom {
			best, bestRoom = direction, room
		}
	}
	return best
}

// pathToTail returns the shortest free way from the snake's head to the cell its tail is in, or nil when there is none.
func (b board) pathToTail(snake []gameclient.Cell) []gameclient.Cell {
	tail := snake[len(snake)-1]
	return b.shortestPath(snake, func(c gameclient.Cell) bool { return c == tail })
}

// countReachable returns how many cells the snake's head has a free way to.
func (b board) countReachable(snake []gameclient.Cell) int {
	count := 0
	b.shortestPath(snake, func(gameclient.Cell) bool {
		count++
		return false
	})
	return count
}

// shortestPath returns the cells of the shortest free way from the snake's head to a cell that isGoal accepts,
// without the head's own, or nil when there is none.
// It calls isGoal once for each cell it reaches, the nearest first.
func (b board) shortestPath(snake []gameclient.Cell, isGoal func(gameclient.Cell) bool) []gameclient.Cell {
	// freeFrom holds the step on which the snake has left a cell of its own, when it does not eat on the way.
	freeFrom := make([]int, b.width*b.height)
	for i, cell := range snake {
		freeFrom[b.index(cell)] = len(snake) - i
	}
	type arrival struct {
		cell gameclient.Cell
		step int
		// from is the arrival before this one, by its place in the queue.
		from int
	}
	queue := []arrival{{cell: snake[0], from: -1}}
	isReached := make([]bool, b.width*b.height)
	isReached[b.index(snake[0])] = true
	for i := 0; i < len(queue); i++ {
		for _, direction := range directions {
			next := arrival{cell: queue[i].cell.Beside(direction), step: queue[i].step + 1, from: i}
			if !b.holds(next.cell) || isReached[b.index(next.cell)] || next.step < freeFrom[b.index(next.cell)] {
				continue
			}
			isReached[b.index(next.cell)] = true
			queue = append(queue, next)
			if !isGoal(next.cell) {
				continue
			}
			var path []gameclient.Cell
			for at := len(queue) - 1; at > 0; at = queue[at].from {
				path = append(path, queue[at].cell)
			}
			slices.Reverse(path)
			return path
		}
	}
	return nil
}

// holds reports whether cell is on the board.
func (b board) holds(cell gameclient.Cell) bool {
	return cell.X >= 0 && cell.X < b.width && cell.Y >= 0 && cell.Y < b.height
}

// index returns the place of a cell of the board, counted row by row.
func (b board) index(cell gameclient.Cell) int {
	return cell.Y*b.width + cell.X
}

// follow returns the snake once it has gone along path and eaten a piece of food on the last cell.
func follow(snake, path []gameclient.Cell) []gameclient.Cell {
	moved := slices.Clone(path)
	slices.Reverse(moved)
	return append(moved, snake...)[:len(snake)+1]
}

// directionTo returns the direction from a cell to one beside it.
func directionTo(from, to gameclient.Cell) string {
	i := slices.IndexFunc(directions, func(direction string) bool { return from.Beside(direction) == to })
	return directions[i]
}
