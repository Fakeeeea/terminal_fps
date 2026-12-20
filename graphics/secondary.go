package graphics

import (
	"fmt"
	"terminal_fps/game"
	"terminal_fps/utilities"
	"time"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
)

// DrawWin prints out win screen in p Pane
// text is centered
func DrawWin(g game.GameInfo, p Pane) {

	const elements int32 = 6 // You win! ; 2 buffer cols ; Total time ; Total stones ; Maze size

	var sz utilities.Vec2i32 = p.ContentSize()
	var startY int32 = (sz.Y - elements) / 2
	var style tcell.Style = tcell.StyleDefault
	style.Foreground(color.LightGoldenrodYellow)

	var getStart func(l string) int32 = func(l string) int32 { return sz.X/2 - int32(len(l))/2 }

	//todo clearpane?
	p.Screen.FillArea(int(p.pos.X)+1, int(p.pos.Y)+1, int(sz.X), int(sz.Y), ' ', style)
	var winTxt = "Congrats! You win!"
	p.Print(getStart(winTxt), startY, winTxt, style)

	style.Foreground(color.Default)
	var timeTxt string = fmt.Sprintf("Elapsed time: %s", g.End.Sub(g.Start).Round(time.Second))
	p.Print(getStart(timeTxt), startY+3, timeTxt, style)
	var stonesTxt string = fmt.Sprintf("Total stones: %d/%d", g.FoundStones, g.TotalStones)
	p.Print(getStart(stonesTxt), startY+4, stonesTxt, style)
	var mazeTxt string = fmt.Sprintf("Maze size: W:%d , H:%d", g.MazeSize.X, g.MazeSize.Y)
	p.Print(getStart(mazeTxt), startY+5, mazeTxt, style)
}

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
