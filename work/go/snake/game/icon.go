// icon.go draws the window's icon, which is the same drawing as icon.svg.

package main

import (
	"image"
	"image/color"
	"math"
)

// iconDrawingSize is the width and height of the drawing that the parts of the icon are placed in.
const iconDrawingSize = 128

// iconSizes holds the widths in pixels of the icons a desktop can choose from.
var iconSizes = []int{16, 32, 48, 64, 128}

// iconPart is every point of the drawing that lies within radius of a box, whose edges are given.
// A box without a width or a height makes a line with round ends, and one without both a circle.
type iconPart struct {
	left, top, right, bottom float64
	radius                   float64
	color                    color.NRGBA
}

// iconParts holds the parts of the icon, each drawn over the ones before it.
var iconParts = []iconPart{
	{30, 30, 98, 98, 26, boardColor},
	{28, 92, 74, 92, 9, snakeColor},
	{74, 64, 74, 92, 9, snakeColor},
	{40, 64, 74, 64, 9, snakeColor},
	{40, 36, 40, 64, 9, snakeColor},
	{40, 36, 76, 36, 9, snakeColor},
	{76, 36, 76, 36, 9, headColor},
	{78.5, 32, 78.5, 32, 2.2, backgroundColor},
	{78.5, 40, 78.5, 40, 2.2, backgroundColor},
	{102, 36, 102, 36, 8, foodColor},
}

// windowIcons returns the icon in each of its sizes.
func windowIcons() []image.Image {
	var icons []image.Image
	for _, size := range iconSizes {
		icons = append(icons, drawIcon(size))
	}
	return icons
}

// drawIcon returns the icon with a width and height of size pixels, on a transparent ground.
func drawIcon(size int) image.Image {
	icon := image.NewNRGBA(image.Rect(0, 0, size, size))
	scale := float64(size) / iconDrawingSize
	for y := range size {
		for x := range size {
			var pixel color.NRGBA
			for _, part := range iconParts {
				distance := part.distance((float64(x)+0.5)/scale, (float64(y)+0.5)/scale)
				coverage := max(0, min(1, 0.5-distance*scale))
				pixel = cover(pixel, part.color, coverage)
			}
			icon.SetNRGBA(x, y, pixel)
		}
	}
	return icon
}

// distance returns how far the point (x,y) lies outside the edge of p, and a negative number for a point inside.
func (p iconPart) distance(x, y float64) float64 {
	aside := max(p.left-x, 0, x-p.right)
	above := max(p.top-y, 0, y-p.bottom)
	return math.Hypot(aside, above) - p.radius
}

// cover returns the color of a pixel once an opaque color covers a share of it, from 0 to 1.
func cover(under, over color.NRGBA, share float64) color.NRGBA {
	if under.A == 0 {
		over.A = uint8(math.Round(0xff * share))
		return over
	}
	return mix(under, over, share)
}
