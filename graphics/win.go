package graphics

import (
	"fmt"
	"terminal_fps/game"
	"terminal_fps/utilities"
	"time"

	"github.com/gdamore/tcell/v3"
)

// DrawWin prints out win screen
func DrawWin(g game.GameInfo, p Pane) {
	const elements int32 = 6 // You win! ; 2 buffer cols ; Total time ; Total stones ; Maze size

	var sz utilities.Vec2i32 = p.ContentSize()
	var startY int32 = (sz.Y - elements) / 2
	var startX int32 = 1
	var style tcell.Style = tcell.StyleDefault

	p.Print(startX, startY, "Congrats! You win!", style)

	p.Print(startX, startY+3, fmt.Sprintf("Elapsed time: %s", time.Since(g.Start).Round(time.Second)), style)
	p.Print(startX, startY+4, fmt.Sprintf("Total stones: %d/%d", g.FoundStones, g.TotalStones), style)
	p.Print(startX, startY+5, fmt.Sprintf("Maze size: %d , %d", g.MazeSize.X, g.MazeSize.Y), style)
}
