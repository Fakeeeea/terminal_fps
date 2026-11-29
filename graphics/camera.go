package graphics

import (
	"math"
	"terminal_fps/game"
	"terminal_fps/utilities"
)

// Camera represents the player location and facing direction
// Pos Vec2f32 : player location
// Dir Vec2f32 : player facing direction
type Camera struct {
	Pos, Dir utilities.Vec2f32
}

// Direction represents the 4 possible movement directions
type Direction int8

const (
	FORWARD Direction = iota
	BACKWARD
	RIGHT
	LEFT
)

// Move moves the camera into direction d based on it's Dir vector. If the
// new position is inside a wall, movement does not happen.
func (c Camera) Move(m game.Map, d Direction) Camera {
	var newPos utilities.Vec2f32

	var amount utilities.Vec2f32 = c.Dir.ScalarMult(0.25);

	switch d {
	case FORWARD:
		newPos = utilities.Add(c.Pos, amount)
	case BACKWARD:
		newPos = utilities.Sub(c.Pos, amount)
	case RIGHT:
		newPos = utilities.Add(c.Pos, amount.Rotate(float32(math.Pi/2)))
	case LEFT:
		newPos = utilities.Add(c.Pos, amount.Rotate(float32(-math.Pi/2)))
	}

	if m.IsWalkable(utilities.V2f32toV2i32(newPos)) {
		c.Pos = newPos
	}

	return c
}

// NewCamera returns a Camera structure with Pos = initialPos and Dir = initialDir
func NewCamera(initialPos utilities.Vec2f32, initialDir utilities.Vec2f32) Camera {
	return Camera{Pos: initialPos, Dir: initialDir}
}
