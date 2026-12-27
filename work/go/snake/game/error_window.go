// error_window.go holds the window that shows an error to a player who has no terminal to read it in.

package main

import (
	"os"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// Sizes in device-independent pixels.
const (
	errorWindowWidth  = 720
	errorWindowHeight = 360
	// maxMessageSize and minMessageSize are the font sizes between which a message is made to fit.
	maxMessageSize = 17
	minMessageSize = 9
	messageTop     = 72
	messageBottom  = 48
	lineSpacing    = 1.4
)

// errorWindow shows one error until the player closes it.
type errorWindow struct {
	title, message string
	painter        *painter
	lastFrame      *lastFrame
	// signals gets the signals that end the window.
	signals <-chan os.Signal
	// deviceScale is the number of pixels in one device-independent pixel.
	deviceScale float64
}

// showStartError shows why the game did not start, in a window of its own, and returns what went wrong with that.
func showStartError(startErr error, frame *lastFrame) error {
	painter, err := newPainter()
	if err != nil {
		return err
	}
	window := &errorWindow{
		title: "Snake did not start", message: startErr.Error(),
		painter: painter, lastFrame: frame, signals: endingSignals(),
	}
	if err := openWindow(window, errorWindowWidth, errorWindowHeight); err != nil {
		return err
	}
	return frame.checkSaved()
}

// Update implements ebiten.Game.
func (w *errorWindow) Update() error {
	ends, err := w.lastFrame.update()
	if err != nil {
		return err
	}
	if ends || isToldToClose(w.signals) {
		return ebiten.Termination
	}
	for _, key := range []ebiten.Key{ebiten.KeyEscape, ebiten.KeyEnter, ebiten.KeyNumpadEnter} {
		if inpututil.IsKeyJustPressed(key) {
			return ebiten.Termination
		}
	}
	return nil
}

// Draw implements ebiten.Game.
func (w *errorWindow) Draw(screen *ebiten.Image) {
	w.painter.drawError(screen, w.deviceScale, w.title, w.message)
	w.lastFrame.frameDrawn(screen)
}

// Layout implements ebiten.Game.
func (w *errorWindow) Layout(outsideWidth, outsideHeight int) (int, int) {
	return outsideWidth, outsideHeight
}

// LayoutF implements ebiten.LayoutFer.
func (w *errorWindow) LayoutF(outsideWidth, outsideHeight float64) (float64, float64) {
	w.deviceScale = ebiten.Monitor().DeviceScaleFactor()
	return outsideWidth * w.deviceScale, outsideHeight * w.deviceScale
}

// drawError fills screen with a title and a message, where scale is the number of pixels in one device-independent pixel.
// The end of a message too long for the smallest font is left out.
func (p *painter) drawError(screen *ebiten.Image, scale float64, title, message string) {
	width, height := float64(screen.Bounds().Dx()), float64(screen.Bounds().Dy())
	textWidth := width - 2*margin*scale
	screen.Fill(backgroundColor)
	p.drawText(screen, title, textStyle{
		source: p.bold, size: 24 * scale, color: noticeColor, align: text.AlignStart,
		x: margin * scale, y: 36 * scale, maxWidth: textWidth,
	})

	// The size limit of the window is only a request to the window manager, so the window can be lower than the margins.
	freeHeight := max(0, height-(messageTop+messageBottom)*scale)
	size := maxMessageSize * scale
	lines := p.wrap(message, size, textWidth)
	for size > minMessageSize*scale && float64(len(lines))*size*lineSpacing > freeHeight {
		size -= scale
		lines = p.wrap(message, size, textWidth)
	}
	for i, line := range lines[:min(len(lines), int(freeHeight/(size*lineSpacing)))] {
		p.drawText(screen, line, textStyle{
			source: p.regular, size: size, color: textColor, align: text.AlignStart,
			x: margin * scale, y: messageTop*scale + (float64(i)+0.5)*size*lineSpacing, maxWidth: textWidth,
		})
	}

	p.drawText(screen, "Enter or Esc: close", textStyle{
		source: p.regular, size: 15 * scale, color: hintColor, align: text.AlignStart,
		x: margin * scale, y: height - 22*scale, maxWidth: textWidth,
	})
}

// wrap returns message as lines no wider than maxWidth in the regular font of size.
// It breaks at spaces, and inside a word only when the word alone is too wide.
func (p *painter) wrap(message string, size, maxWidth float64) []string {
	face := &text.GoTextFace{Source: p.regular, Size: size}
	isTooWide := func(line string) bool {
		width, _ := text.Measure(line, face, 0)
		return width > maxWidth
	}
	var lines []string
	for _, paragraph := range strings.Split(message, "\n") {
		line := ""
		for _, word := range strings.Fields(paragraph) {
			if line != "" && !isTooWide(line+" "+word) {
				line += " " + word
				continue
			}
			if line != "" {
				lines = append(lines, line)
				line = ""
			}
			if !isTooWide(word) {
				line = word
				continue
			}
			for _, letter := range word {
				if line != "" && isTooWide(line+string(letter)) {
					lines = append(lines, line)
					line = ""
				}
				line += string(letter)
			}
		}
		lines = append(lines, line)
	}
	return lines
}
