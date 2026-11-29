package game

import (
	"math"
	"terminal_fps/utilities"
)

// Player represents the player location and facing direction
// Pos Vec2f32 : player location
// Dir Vec2f32 : player facing direction
// Speed Vec2f32: player speed on x and y axes
// held [4]int8: player held buttons
type Player struct {
	Pos, Dir utilities.Vec2f32
	Speed    utilities.Vec2f32
	held     [4]int8
}

const (
	MAX_SPEED       = float32(0.12) // Tiles per tick
	ACCELERATION    = float32(0.03)
	SPEED_DAMPENING = float32(0.80)
	RADIUS          = float32(0.2) // Player collision radius
)

// Direction represents the 4 possible movement directions
type Direction int8

const (
	FORWARD Direction = iota
	BACKWARD
	RIGHT
	LEFT
)

// Press updates held, adding to it the pressed key.
func (p *Player) Press(d Direction) {
	p.held[d] = 4
}

// Accelerate accelerates the player into direction d based on it's Dir vector.
// If player has already reached max speed, acceleration does not happen
func (p *Player) accelerate(d Direction) {
	var dir utilities.Vec2f32

	switch d {
	case FORWARD:
		dir = p.Dir
	case BACKWARD:
		dir = p.Dir.ScalarMult(-1)
	case RIGHT:
		dir = p.Dir.Rotate(float32(math.Pi / 2))
	case LEFT:
		dir = p.Dir.Rotate(float32(-math.Pi / 2))
	}

	p.Speed = utilities.Add(p.Speed, dir.ScalarMult(ACCELERATION))

	var mag float32 = p.Speed.Magnitude()

	if mag > MAX_SPEED {
		p.Speed = p.Speed.ScalarMult(MAX_SPEED / mag)
	}
}

// Blocked checks the four corners of the player's bounding box, returning false if the player is blocked.
func blocked(m *Map, pos utilities.Vec2f32) bool {
	var dirs [4]utilities.Vec2f32 = [4]utilities.Vec2f32{
		{-RADIUS, -RADIUS},
		{RADIUS, -RADIUS},
		{-RADIUS, RADIUS},
		{RADIUS, RADIUS},
	}

	for i := 0; i < 4; i++ {
		if !m.IsWalkable(utilities.V2f32toV2i32(utilities.Add(pos, dirs[i]))) {
			return true
		}
	}
	return false
}

// Update accelerates the player if any key is pressed, assuming it's possible to;
// and it moves the player, assuming again it's possible to.
// Lastly, it dampens the speed
func (p *Player) Update(m *Map) {
	for i := 0; i < 4; i++ {
		if p.held[i] > 0 {
			p.accelerate(Direction(i))
			p.held[i]--
		}
	}

	// axes separated collision detection
	var nx utilities.Vec2f32 = utilities.Vec2f32{p.Pos.X + p.Speed.X, p.Pos.Y}
	if blocked(m, nx) {
		p.Speed.X = 0
	} else {
		p.Pos = nx
	}

	var ny utilities.Vec2f32 = utilities.Vec2f32{p.Pos.X, p.Pos.Y + p.Speed.Y}
	if blocked(m, ny) {
		p.Speed.Y = 0
	} else {
		p.Pos = ny
	}

	p.Speed = p.Speed.ScalarMult(SPEED_DAMPENING)
}

// NewPlayer returns a Player structure with Pos = initialPos and Dir = initialDir
func NewPlayer(initialPos utilities.Vec2f32, initialDir utilities.Vec2f32) Player {
	return Player{Pos: initialPos, Dir: initialDir}
}
