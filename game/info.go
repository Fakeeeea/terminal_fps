package game

import (
	"terminal_fps/utilities"
	"time"
)

// GameInfo is a struct containing information about the game, where:
// Start time.Time : the time in nanoseconds, when the game started
// TotalStones int32 : total stones in map
// FoundStones int32 : stones found by the player
// MazeSize utilities.Vec2i32 : size of the maze
// End time.Time : the time in nanoseconds, when the game has finished
type GameInfo struct {
	Start, End  time.Time
	TotalStones int32
	FoundStones int32
	MazeSize    utilities.Vec2i32
}

// NewGameInfo returns a new game info struct, initialized with default values
func NewGameInfo() GameInfo {
	return GameInfo{
		Start:       time.Now(),
		TotalStones: 3,
		FoundStones: 0,
		MazeSize:    utilities.Vec2i32{X: 15, Y: 15},
		End:         time.Now(),
	}
}

// LogStart renews the Start parameter of GameInfo with current starting time
func (g *GameInfo) LogStart() {
	g.Start = time.Now()
}

// LogEnd renews the End parameter of GameInfo with the current time
func (g *GameInfo) LogEnd() {
	g.End = time.Now()
}
