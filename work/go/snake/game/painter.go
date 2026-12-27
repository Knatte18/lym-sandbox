// painter.go draws the game: the board with the snake and the food, and the texts above and below it.

package main

import (
	"bytes"
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"

	"github.com/Knatte18/lym-test/snake/game/rules"
)

// Sizes in device-independent pixels.
const (
	minWindowWidth  = 360
	minWindowHeight = 320
	startWidth      = 480
	// usualBoardWidth and usualBoardHeight are what a new window's board fits in while its cells are large enough.
	usualBoardWidth  = 900
	usualBoardHeight = 640
	// smallestCell is the cell size below which a new window grows beyond the usual board instead.
	smallestCell = 20
	// screenReserve is what a new window leaves free of the screen's width and height, for a title bar and panels.
	screenReserve = 96

	margin       = 16
	headerHeight = 56
	footerHeight = 76
	// noticeHeight is what a notice adds to the footer.
	noticeHeight = 24
)

// Lengths of the animations in updates.
const (
	foodGrowTime  = 12
	ringTime      = 24
	deathFadeTime = 30
	// endingTime is how long the board stays bright after the game has ended.
	endingTime = 40
)

var (
	backgroundColor = color.NRGBA{R: 0x0f, G: 0x13, B: 0x18, A: 0xff}
	boardColor      = color.NRGBA{R: 0x1b, G: 0x22, B: 0x2c, A: 0xff}
	veilColor       = color.NRGBA{R: 0x0f, G: 0x13, B: 0x18, A: 0x60}
	snakeColor      = color.NRGBA{R: 0x4a, G: 0xde, B: 0x80, A: 0xff}
	headColor       = color.NRGBA{R: 0x86, G: 0xef, B: 0xac, A: 0xff}
	deadColor       = color.NRGBA{R: 0x64, G: 0x74, B: 0x8b, A: 0xff}
	flashColor      = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	foodColor       = color.NRGBA{R: 0xfb, G: 0x71, B: 0x85, A: 0xff}
	textColor       = color.NRGBA{R: 0xf1, G: 0xf5, B: 0xf9, A: 0xff}
	hintColor       = color.NRGBA{R: 0x94, G: 0xa3, B: 0xb8, A: 0xff}
	noticeColor     = color.NRGBA{R: 0xfb, G: 0xbf, B: 0x24, A: 0xff}
)

// scene is what one frame shows.
type scene struct {
	state rules.State
	// glideFrom is the state the snake comes from, and progress how far it is on its way, from 0 to 1.
	glideFrom rules.State
	progress  float64
	// lastMeal is the cell of the piece of food eaten last, and means nothing at a score of 0.
	lastMeal rules.Cell
	// sinceFood and sinceEnd count updates since the food appeared and since the game ended.
	sinceFood, sinceEnd int
	highScore           int
	// notice is a line about the score file, and is empty when there is nothing to tell.
	notice string
}

// painter draws scenes with its fonts.
type painter struct {
	regular, bold *text.GoTextFaceSource
}

// newPainter returns a painter with its fonts loaded.
func newPainter() (*painter, error) {
	regular, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		return nil, fmt.Errorf("load the font: %w", err)
	}
	bold, err := text.NewGoTextFaceSource(bytes.NewReader(gobold.TTF))
	if err != nil {
		return nil, fmt.Errorf("load the bold font: %w", err)
	}
	return &painter{regular: regular, bold: bold}, nil
}

// windowSize returns the width and height of a new window on a screen of the given size.
// The window fits the board of settings closely, and is larger for a large board as far as the screen has room.
func windowSize(settings rules.Settings, screenWidth, screenHeight int) (width, height int) {
	columns, rows := float64(settings.Width), float64(settings.Height)
	freeWidth := float64(screenWidth - screenReserve - 2*margin)
	freeHeight := float64(screenHeight - screenReserve - headerHeight - footerHeight)
	cell := max(smallestCell, min(usualBoardWidth/columns, usualBoardHeight/rows))
	cell = min(cell, freeWidth/columns, freeHeight/rows)
	width = int(math.Round(columns*cell)) + 2*margin
	height = int(math.Round(rows*cell)) + headerHeight + footerHeight
	return max(startWidth, width), max(minWindowHeight, height)
}

// draw fills screen with s, where scale is the number of pixels in one device-independent pixel.
func (p *painter) draw(screen *ebiten.Image, scale float64, s scene) {
	width, height := float64(screen.Bounds().Dx()), float64(screen.Bounds().Dy())
	screen.Fill(backgroundColor)
	noticeTop := height
	if s.notice != "" {
		noticeTop -= noticeHeight * scale
	}
	board := fitBoard(s.state.Settings, width, height, height-noticeTop+footerHeight*scale, scale)
	board.fill(screen, boardColor)
	board.drawFood(screen, s)
	board.drawSnake(screen, s)
	board.drawRings(screen, s)
	if s.state.Status == rules.Paused || s.sinceEnd >= endingTime {
		board.fill(screen, veilColor)
	}

	textWidth := width - 2*margin*scale
	p.drawText(screen, fmt.Sprintf("Score %d", s.state.Score), textStyle{
		source: p.bold, size: 24 * scale, color: textColor, align: text.AlignStart,
		x: margin * scale, y: headerHeight * scale / 2, maxWidth: (textWidth - margin*scale) / 2,
	})
	p.drawText(screen, fmt.Sprintf("High score %d", s.highScore), textStyle{
		source: p.regular, size: 18 * scale, color: hintColor, align: text.AlignEnd,
		x: width - margin*scale, y: headerHeight * scale / 2, maxWidth: (textWidth - margin*scale) / 2,
	})
	title, hint := footerTexts(s.state.Status)
	p.drawText(screen, title, textStyle{
		source: p.bold, size: 24 * scale, color: textColor, align: text.AlignCenter,
		x: width / 2, y: noticeTop - 52*scale, maxWidth: textWidth,
	})
	p.drawText(screen, hint, textStyle{
		source: p.regular, size: 15 * scale, color: hintColor, align: text.AlignCenter,
		x: width / 2, y: noticeTop - 20*scale, maxWidth: textWidth,
	})
	p.drawText(screen, s.notice, textStyle{
		source: p.regular, size: 14 * scale, color: noticeColor, align: text.AlignCenter,
		x: width / 2, y: height - 16*scale, maxWidth: textWidth,
	})
}

// footerTexts returns the two lines below the board: what a game of this status is doing, and the keys of use in it.
func footerTexts(status rules.Status) (title, hint string) {
	switch status {
	case rules.Waiting:
		return "Ready", "Press Up, Down, Right or W, S, D to start"
	case rules.Running:
		return "", "Space: pause     Enter: new game     Esc: quit"
	case rules.Paused:
		return "Paused", "Space: go on     Enter: new game     Esc: quit"
	case rules.Won:
		return "You won!", "Enter: new game     Esc: quit"
	default:
		return "Game over", "Enter: new game     Esc: quit"
	}
}

// textStyle is how and where one line of text stands, in pixels.
type textStyle struct {
	source *text.GoTextFaceSource
	size   float64
	color  color.Color
	// align says which point of the line x is; y is always its middle.
	align text.Align
	x, y  float64
	// maxWidth is the width a longer line is shrunk to.
	maxWidth float64
}

// drawText draws one line of text.
func (p *painter) drawText(screen *ebiten.Image, line string, style textStyle) {
	face := &text.GoTextFace{Source: style.source, Size: style.size}
	if width, _ := text.Measure(line, face, 0); width > style.maxWidth {
		face.Size *= style.maxWidth / width
	}
	options := &text.DrawOptions{}
	options.GeoM.Translate(style.x, style.y)
	options.ColorScale.ScaleWithColor(style.color)
	options.PrimaryAlign = style.align
	options.SecondaryAlign = text.AlignCenter
	text.Draw(screen, line, face, options)
}
