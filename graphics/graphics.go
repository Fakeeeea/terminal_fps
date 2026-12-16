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
// runeTL, runeTR, runeBR, runeBL rune : intersection codes of the various corners
type Pane struct {
	title                          string
	size, pos, screenSize          utilities.Vec2i32
	Screen                         tcell.Screen
	runeTL, runeTR, runeBR, runeBL int32
}

// Flags for the border lookup;
// CONN_U: up
// CONN_R: right
// CONN_D: down
// CONN_L: left
const (
	CONN_U int32 = 0x1
	CONN_R int32 = 0x2
	CONN_D int32 = 0x4
	CONN_L int32 = 0x8
)

// borderLookup
// 0 is no connection
// 1 is up
// 2 is right
// 3 is up, right

// 4 is down
// 5 is down, up
// 6 is down, right
// 7 is down, right, up

// 8 is left
// 9 is left, up
// 10 is left, right
// 11 is left, right, up

// 12 is left, down
// 13 is left, down, up
// 14 is left, down, right
// 15 is left, down, right, up
var borderLookup [16]rune = [16]rune{
	' ', 0x2575, 0x2576, 0x2514,
	0x2577, 0x2502, 0x250C, 0x251C,
	0x2574, 0x2518, 0x2500, 0x2534,
	0x2510, 0x2524, 0x252C, 0x253C,
}

// NewPane returns a new pane with the given parameters set.
func NewPane(t string, sz, pos utilities.Vec2i32, sc tcell.Screen) Pane {
	var x, y = sc.Size()
	var screenSize = utilities.Vec2i32{int32(x), int32(y)}
	return Pane{t, sz, pos, screenSize, sc,
		CONN_R | CONN_D,
		CONN_L | CONN_D,
		CONN_L | CONN_U,
		CONN_R | CONN_U}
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

// SetBorders tells the pane which sides share a border with a neighbor, 0 to not edit
// corners order: tl, tr, br, bl
func (p *Pane) SetBorders(corners ...rune) {
	var l int = len(corners)

	if l > 0 && corners[0] != 0 {
		p.runeTL = corners[0]
	}
	if l > 1 && corners[1] != 0 {
		p.runeTR = corners[1]
	}
	if l > 2 && corners[2] != 0 {
		p.runeBR = corners[2]
	}
	if l > 3 && corners[3] != 0 {
		p.runeBL = corners[3]
	}
}

// DrawBorders draws a Pane title (if any) and borders
func (p *Pane) DrawBorders() {
	const DIST_FROM_UL = 3

	// Horizontal lines, title
	for y := int32(0); y < p.size.Y; y += p.size.Y - 1 {
		for x := int32(0); x < p.size.X; x++ {

			var next rune = borderLookup[CONN_L|CONN_R]

			if x == 0 {
				if y == 0 {
					next = borderLookup[p.runeTL]
				} else if y == p.size.Y-1 {
					next = borderLookup[p.runeBL]
				}
			} else if x == p.size.X-1 {
				if y == 0 {
					next = borderLookup[p.runeTR]
				} else if y == p.size.Y-1 {
					next = borderLookup[p.runeBR]
				}
			}

			if x >= DIST_FROM_UL && (x-DIST_FROM_UL) < int32(len(p.title)) && y == 0 {
				next = rune(p.title[x-DIST_FROM_UL])
			}

			p.Screen.Put(int(x+p.pos.X), int(y+p.pos.Y), string(next), tcell.StyleDefault)
		}
	}

	// Vertical lines
	for y := int32(1); y < p.size.Y-1; y++ {
		for x := int32(0); x < p.size.X; x += p.size.X - 1 {

			var char int32 = borderLookup[CONN_U|CONN_D]

			p.Screen.Put(int(x+p.pos.X), int(y+p.pos.Y), string(char), tcell.StyleDefault)
		}
	}
}

// Print prints out a string (text) on the pane at (x,y) relative pos
func (p *Pane) Print(x, y int32, text string, style tcell.Style) {
	for i := 0; i < len(text); i++ {
		p.Screen.Put(int(x+p.pos.X+1)+i, int(p.pos.Y+y+1), string(text[i]), style)
	}
}
