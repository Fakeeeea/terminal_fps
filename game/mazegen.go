package game

import (
	"math/rand/v2"
	"terminal_fps/utilities"
)

// GenerateMap generates a Map of size s
func GenerateMap(s utilities.Vec2i32) Map {
	if s.X%2 == 0 {
		s.X++
	}
	if s.Y%2 == 0 {
		s.Y++
	}

	var out Map = Map{
		W:     s.X,
		H:     s.Y,
		Tiles: make([]Tile, s.X*s.Y),
	}

	out.initEmptyMap()

	var start utilities.Vec2i32 = utilities.Vec2i32{-1, 1}
	var _, maxPos = out.carvePassageFrom(start)
	out.genCleanup()

	out.SetTile(maxPos, TILE_END)

	out.printMap()

	return out
}

// initEmptyMap sets up a grid like structure inside of map, creating "air pockets" inside walls
func (m *Map) initEmptyMap() {
	//Outer walls
	for y := int32(0); y < m.H; y++ {
		for x := int32(0); x < m.W; x++ {

			var currentTile utilities.Vec2i32 = utilities.Vec2i32{x, y}

			if x == 0 || x == m.W-1 || y == 0 || y == m.H-1 { // Outer walls
				m.SetTile(currentTile, WALL_GREY)
			} else if x%2 == 0 || y%2 == 0 { // Inner walls
				m.SetTile(currentTile, WALL_GREY)
			} else {
				m.SetTile(currentTile, AIR)
			}
		}
	}
}

// carvePassageFrom tries to move randomly in all directions, if the
// movement is possible, the function is recursively called on the
// next position, and the map is carved and replaced with TILE_VISITED_GEN
// keeps track of biggest distance from start point. Returns, together with
// the longest distance, the position of the longest distance tile.
func (m *Map) carvePassageFrom(p utilities.Vec2i32) (int32, utilities.Vec2i32) {
	// Note how dir movement is actually 2 steps; to go from one air pocket to the other.
	var dirs [4]utilities.Vec2i32 = [4]utilities.Vec2i32{
		{0, 2},
		{2, 0},
		{0, -2},
		{-2, 0}}

	rand.Shuffle(len(dirs), func(i, j int) {
		dirs[i], dirs[j] = dirs[j], dirs[i]
	})

	var maxTraveled int32 = 0
	var maxPos utilities.Vec2i32 = p

	for i := 0; i < 4; i++ {
		var newPos utilities.Vec2i32 = utilities.Add(p, dirs[i])
		var wallToCarve utilities.Vec2i32 = utilities.Add(p, dirs[i].ScalarDiv(2))
		var lastTraveled int32 = 0
		var lastPos utilities.Vec2i32 = p

		if m.IsWalkable(newPos) {
			m.SetTile(newPos, TILE_VISITED_GEN)
			m.SetTile(wallToCarve, TILE_VISITED_GEN)
			lastTraveled, lastPos = m.carvePassageFrom(newPos)
			lastTraveled += 2
		}

		if lastTraveled > maxTraveled {
			maxTraveled = lastTraveled
			maxPos = lastPos
		}
	}

	return maxTraveled, maxPos
}

// genCleanup removes the TILE_VISITED_GEN left off by the generation algorithm
func (m *Map) genCleanup() {
	for y := int32(0); y < m.H; y++ {
		for x := int32(0); x < m.W; x++ {
			var currentTile utilities.Vec2i32 = utilities.Vec2i32{x, y}
			if m.GetTile(currentTile) == TILE_VISITED_GEN {
				m.SetTile(currentTile, AIR)
			}
		}
	}
}
