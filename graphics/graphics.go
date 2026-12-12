package graphics

import (
	"terminal_fps/utilities"

	"github.com/gdamore/tcell/v3"
)

var (
	blockStr = string(tcell.RuneBlock)
	emptyStr = " "
)

// Pane is a section of the Screen
// title string : title, if there is one, of the pane
// size utilities.Vec2i32 : size of the pane
// pos utilities.Vec2i32 : top-left corner of the pane relative to the Screen
// screenSize utilities.Vec2i32 : keeps track of Screen size
// Screen tcell.Screen : Screen the pane is a section of
// joinLeft, joinRight bool : flags if the pane is joined to another plane on the left or right
type Pane struct {
	title                 string
	size, pos, screenSize utilities.Vec2i32
	Screen                tcell.Screen
	joinLeft, joinRight   bool
}

// NewPane returns a new pane with the given parameters set.
func NewPane(t string, sz, pos utilities.Vec2i32, sc tcell.Screen) Pane {
	var x, y = sc.Size()
	var screenSize = utilities.Vec2i32{int32(x), int32(y)}
	return Pane{t, sz, pos, screenSize, sc, false, false}
}

// ContentSize returns the size of the content of the Pane
// Note that borders take away 2 units
func (p *Pane) ContentSize() utilities.Vec2i32 {
	return utilities.Vec2i32{p.size.X - 2, p.size.Y - 2}
}

// SetRect sets a Pane size and position
func (p *Pane) SetRect(size, pos utilities.Vec2i32) {
	p.pos = pos
	p.size = size
}

// SetJoins tells the pane which sides share a border with a neighbour
func (p *Pane) SetJoins(left, right bool) {
	p.joinLeft, p.joinRight = left, right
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
					if p.joinLeft {
						char = tcell.RuneTTee
					}
				} else {
					char = tcell.RuneLLCorner
					if p.joinLeft {
						char = tcell.RuneBTee
					}
				}
			} else if x == p.size.X-1 {
				if y == 0 {
					char = tcell.RuneURCorner
					if p.joinRight {
						char = tcell.RuneTTee
					}
				} else {
					char = tcell.RuneLRCorner
					if p.joinRight {
						char = tcell.RuneBTee
					}
				}
			} else if x >= DIST_FROM_UL && (x-DIST_FROM_UL) < int32(len(p.title)) && y == 0 {
				char = int32(p.title[x-DIST_FROM_UL])
			}

			p.Screen.Put(int(x+p.pos.X), int(y+p.pos.Y), string(char), tcell.StyleDefault)
		}
	}

	// Vertical lines
	for y := int32(1); y < p.size.Y-1; y++ {
		for x := int32(0); x < p.size.X; x += p.size.X - 1 {

			var char int32 = tcell.RuneVLine

			p.Screen.Put(int(x+p.pos.X), int(y+p.pos.Y), string(char), tcell.StyleDefault)
		}
	}
}

// Print prints out a string (text) on the pane at (x,y) relative pos
func (p *Pane) Print(x, y int32, text string, style tcell.Style) {
	for i := 0; i < len(text); i++ {
		p.Screen.Put(int(x+p.pos.X+1)+1, int(p.pos.Y+y+1), string(text[i]), style)
	}
}
