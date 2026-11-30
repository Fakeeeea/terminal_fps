package graphics

import (
	"terminal_fps/utilities"

	"github.com/gdamore/tcell/v3"
)

var (
	blockStr = string(tcell.RuneBlock)
	emptyStr = " "
)

// Pane is a section of the screen
// title string : title, if there is one, of the pane
// size utilities.Vec2i32 : size of the pane
// pos utilities.Vec2i32 : top-left corner of the pane relative to the screen
// screenSize utilities.Vec2i32 : keeps track of screen size
// screen tcell.Screen : screen the pane is a section of
type Pane struct {
	title                 string
	size, pos, screenSize utilities.Vec2i32
	screen                tcell.Screen
}

// NewPane returns a new pane with the given parameters set.
func NewPane(t string, sz, pos utilities.Vec2i32, sc tcell.Screen) Pane {
	var x, y = sc.Size()
	var screenSize = utilities.Vec2i32{int32(x), int32(y)}
	return Pane{t, sz, pos, screenSize, sc}
}

// ContentSize returns the size of the content of the Pane
// Note that borders take away 2 units
func (p *Pane) ContentSize() utilities.Vec2i32 {
	return utilities.Vec2i32{p.size.X - 2, p.size.Y - 2}
}

// HandleResize handles a screen resize, scaling and moving the pane accordingly.
func (p *Pane) HandleResize(utilities.Vec2i32) {
	
}

// DrawBorders draws a Pane title (if any) and borders
func (p *Pane) DrawBorders() {
	const DIST_FROM_UL = 3

	// Horizontal lines, title
	for y := int32(0); y < p.size.Y; y += p.size.Y - 1 {
		for x := int32(0); x < p.size.X; x++ {

			var char int32 = tcell.RuneHLine

			if x == 0 {
				if y == 0 {
					char = tcell.RuneULCorner
				} else {
					char = tcell.RuneLLCorner
				}
			} else if x == p.size.X-1 {
				if y == 0 {
					char = tcell.RuneURCorner
				} else {
					char = tcell.RuneLRCorner
				}
			} else if x >= DIST_FROM_UL && (x-DIST_FROM_UL) < int32(len(p.title)) && y == 0 {
				char = int32(p.title[x-DIST_FROM_UL])
			}

			p.screen.Put(int(x), int(y), string(char), tcell.StyleDefault)
		}
	}

	// Vertical lines
	for y := int32(1); y < p.size.Y-1; y++ {
		for x := int32(0); x < p.size.X; x += p.size.X - 1 {

			var char int32 = tcell.RuneVLine

			p.screen.Put(int(x), int(y), string(char), tcell.StyleDefault)
		}
	}
}
