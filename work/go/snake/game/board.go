// board.go draws the board, the gliding snake, the food and the animations of a meal and a death.

package main

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/Knatte18/lym-test/snake/game/rules"
)

// Sizes as parts of a cell.
const (
	snakeThickness = 0.78
	foodRadius     = 0.34
	eyeRadius      = 0.09
	ringThickness  = 0.12
)

// boardArea is the part of the window that the board covers, in pixels.
type boardArea struct {
	left, top     float32
	width, height float32
	cell          float32
}

// point is a place on the board in cells, where the middle of the top left cell is (0,0).
type point struct {
	x, y float32
}

// fitBoard returns the largest area of square cells between the header and a footer, whose height is in pixels.
func fitBoard(settings rules.Settings, windowWidth, windowHeight, footer, scale float64) boardArea {
	columns, rows := float64(settings.Width), float64(settings.Height)
	freeWidth := windowWidth - 2*margin*scale
	freeHeight := windowHeight - headerHeight*scale - footer
	cell := min(freeWidth/columns, freeHeight/rows)
	return boardArea{
		left:   float32((windowWidth - columns*cell) / 2),
		top:    float32(headerHeight*scale + (freeHeight-rows*cell)/2),
		width:  float32(columns * cell),
		height: float32(rows * cell),
		cell:   float32(cell),
	}
}

// pixels returns where p is in the window.
func (b boardArea) pixels(p point) (x, y float32) {
	return b.left + (p.x+0.5)*b.cell, b.top + (p.y+0.5)*b.cell
}

// fill covers the board with one color.
func (b boardArea) fill(screen *ebiten.Image, c color.Color) {
	vector.FillRect(screen, b.left, b.top, b.width, b.height, c, true)
}

// drawFood draws the food, which grows when it appears, and the piece the snake is about to reach, which shrinks.
func (b boardArea) drawFood(screen *ebiten.Image, s scene) {
	if s.state.Score > s.glideFrom.Score {
		b.fillCircle(screen, middleOf(s.lastMeal), foodRadius*float32(1-s.progress), foodColor)
	}
	if s.state.Status != rules.Won {
		size := min(1, float32(s.sinceFood)/foodGrowTime)
		b.fillCircle(screen, middleOf(s.state.Food), foodRadius*size, foodColor)
	}
}

// drawSnake draws the snake on its way between two states, and pale once it is dead.
func (b boardArea) drawSnake(screen *ebiten.Image, s scene) {
	body, head := snakeColor, headColor
	if s.state.Status == rules.Over {
		body = mix(flashColor, deadColor, float64(s.sinceEnd)/deathFadeTime)
		head = body
	}
	bends := glide(s.glideFrom.Snake, s.state.Snake, float32(s.progress))
	path := &vector.Path{}
	path.MoveTo(b.pixels(bends[0]))
	for _, bend := range bends[1:] {
		path.LineTo(b.pixels(bend))
	}
	options := &vector.DrawPathOptions{AntiAlias: true}
	options.ColorScale.ScaleWithColor(body)
	vector.StrokePath(screen, path, &vector.StrokeOptions{
		Width: snakeThickness * b.cell, LineCap: vector.LineCapRound, LineJoin: vector.LineJoinRound,
	}, options)

	b.fillCircle(screen, bends[0], snakeThickness/2, head)
	for _, eye := range eyes(bends[0], s.state.Direction) {
		b.fillCircle(screen, eye, eyeRadius, backgroundColor)
	}
}

// drawRings draws the ring that spreads from the snake's last meal and the one that spreads from its death.
// Neither reaches outside the board.
func (b boardArea) drawRings(screen *ebiten.Image, s scene) {
	bounds := image.Rect(int(b.left), int(b.top), int(b.left+b.width), int(b.top+b.height))
	board := screen.SubImage(bounds).(*ebiten.Image)
	if s.state.Score > 0 {
		b.drawRing(board, middleOf(s.lastMeal), s.sinceFood, foodColor)
	}
	if s.state.Status == rules.Over {
		b.drawRing(board, middleOf(s.state.Snake[0]), s.sinceEnd, flashColor)
	}
}

// drawRing draws a ring around center that has spread and faded for age updates.
func (b boardArea) drawRing(screen *ebiten.Image, center point, age int, c color.NRGBA) {
	if age >= ringTime {
		return
	}
	spread := float64(age) / ringTime
	c.A = uint8(math.Round(0xff * (1 - spread)))
	x, y := b.pixels(center)
	vector.StrokeCircle(screen, x, y, float32(0.4+spread)*b.cell, ringThickness*b.cell, c, true)
}

// fillCircle draws a filled circle whose radius is given in cells.
func (b boardArea) fillCircle(screen *ebiten.Image, center point, radius float32, c color.Color) {
	x, y := b.pixels(center)
	vector.FillCircle(screen, x, y, radius*b.cell, c, true)
}

// middleOf returns the middle of c.
func middleOf(c rules.Cell) point {
	return point{x: float32(c.X), y: float32(c.Y)}
}

// between returns the point that lies progress of the way from one cell to another.
func between(from, to rules.Cell, progress float32) point {
	a, b := middleOf(from), middleOf(to)
	return point{x: a.x + (b.x-a.x)*progress, y: a.y + (b.y-a.y)*progress}
}

// glide returns the line through a snake that is progress of the way from one state's cells to the next's.
// It runs from the head to the tail and holds only the ends and the bends.
func glide(from, to []rules.Cell, progress float32) []point {
	line := []point{between(from[0], to[0], progress)}
	add := func(p point) {
		end := len(line) - 1
		if end > 0 && (line[end-1].x == line[end].x && line[end].x == p.x ||
			line[end-1].y == line[end].y && line[end].y == p.y) {
			line[end] = p
			return
		}
		line = append(line, p)
	}
	for _, c := range to[1:] {
		add(middleOf(c))
	}
	add(between(from[len(from)-1], to[len(to)-1], progress))
	return line
}

// eyes returns the middles of the two eyes of a head that looks in direction.
func eyes(head point, direction rules.Direction) [2]point {
	const forward, aside = 0.1, 0.17
	switch direction {
	case rules.Up:
		return [2]point{{head.x - aside, head.y - forward}, {head.x + aside, head.y - forward}}
	case rules.Down:
		return [2]point{{head.x - aside, head.y + forward}, {head.x + aside, head.y + forward}}
	case rules.Left:
		return [2]point{{head.x - forward, head.y - aside}, {head.x - forward, head.y + aside}}
	default:
		return [2]point{{head.x + forward, head.y - aside}, {head.x + forward, head.y + aside}}
	}
}

// mix returns the color that lies progress of the way from one color to another, and the last one beyond that.
func mix(from, to color.NRGBA, progress float64) color.NRGBA {
	progress = min(1, progress)
	channel := func(a, b uint8) uint8 {
		return uint8(math.Round(float64(a) + (float64(b)-float64(a))*progress))
	}
	return color.NRGBA{
		R: channel(from.R, to.R), G: channel(from.G, to.G), B: channel(from.B, to.B), A: channel(from.A, to.A),
	}
}
