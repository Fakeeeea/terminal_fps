package graphics

import (
	"fmt"
	"terminal_fps/game"
	"terminal_fps/utilities"
	"time"

	"github.com/gdamore/tcell/v3"
)

// DrawInfo prints out game info in p, like menu's do it.
func DrawInfo(g game.GameInfo, p Pane) {
	const elements int32 = 3

	var sz utilities.Vec2i32 = p.ContentSize()
	var startY int32 = (sz.Y - elements*2) / 2 // elements * 2 since each uses 2 columns
	var startX int32 = 1
	var style tcell.Style = tcell.StyleDefault

	p.Print(startX, startY, "Time:", style)
	p.Print(startX, startY+1, fmt.Sprintf("%s", time.Since(g.Start).Round(time.Second)), style)
	p.Print(startX, startY+2, "Stones:", style)
	p.Print(startX, startY+3, fmt.Sprintf("%d/%d", g.FoundStones, g.TotalStones), style)
	p.Print(startX, startY+4, "Size:", style)
	p.Print(startX, startY+5, fmt.Sprintf("%d , %d", g.MazeSize.X, g.MazeSize.Y), style)
}
