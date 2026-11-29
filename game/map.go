package game

import (
	"fmt"
	"math/rand/v2"
	"terminal_fps/utilities"
)

type Tile int8

// Different types of tiles
const (
	AIR Tile = iota
	WALL_GREY
	WALL_RED
	WALL_BLUE
	WALL_GREEN
	TILE_END
	TILE_VISITED
)

// Map represents a map as a collection of tiles of size W * H
type Map struct {
	W, H  int32
	Tiles []Tile
}

// GetTile returns the map's tile at p. Returns 1 if outside bounds
func (m *Map) GetTile(p utilities.Vec2i32) Tile {
	if p.X < 0 || p.X >= m.W || p.Y < 0 || p.Y >= m.H {
		return 1
	}
	return m.Tiles[p.Y*m.W+p.X]
}

// IsWalkable checks whenever a map's tile is walkable. Returns false if out of bounds
func (m *Map) IsWalkable(p utilities.Vec2i32) bool {
	var tile Tile = m.GetTile(p)

	if tile == AIR || tile == TILE_END {
		return true
	}

	return false
}

// SetTile changes the map's tile at p to t
func (m *Map) SetTile(p utilities.Vec2i32, t Tile) {
	m.Tiles[p.Y*m.W+p.X] = t
}

// IsEnd checks whenever a map's tile is the end tile or not.
func (m *Map) IsEnd(p utilities.Vec2i32) bool {
	var tile Tile = m.GetTile(p)
	if tile == TILE_END {
		return true
	}
	return false
}

// GetExampleMap returns an example 8x8 map
func GetExampleMap() Map {
	return Map{
		W: 16,
		H: 16,
		Tiles: []Tile{
			1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
			1, 0, 0, 0, 0, 0, 0, 1, 1, 0, 0, 0, 0, 0, 0, 1,
			1, 0, 2, 0, 0, 2, 0, 1, 1, 0, 0, 5, 0, 0, 0, 1,
			1, 0, 0, 0, 0, 0, 0, 1, 1, 0, 0, 0, 0, 0, 0, 1,
			1, 0, 0, 0, 0, 0, 0, 1, 1, 0, 0, 0, 0, 0, 0, 1,
			1, 0, 3, 0, 0, 3, 0, 1, 1, 0, 0, 0, 0, 0, 0, 1,
			1, 0, 0, 0, 0, 0, 0, 1, 1, 0, 0, 0, 0, 0, 0, 1,
			1, 1, 1, 0, 0, 1, 1, 1, 1, 0, 0, 0, 0, 0, 0, 1,
			1, 1, 1, 0, 0, 1, 1, 1, 1, 0, 0, 0, 0, 0, 0, 1,
			1, 0, 0, 0, 0, 0, 0, 1, 1, 0, 0, 0, 0, 0, 0, 1,
			1, 0, 2, 0, 0, 2, 0, 1, 1, 0, 0, 0, 0, 0, 0, 1,
			1, 0, 0, 0, 0, 0, 0, 1, 1, 0, 0, 0, 0, 0, 0, 1,
			1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1,
			1, 0, 3, 0, 0, 3, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1,
			1, 0, 0, 0, 0, 0, 0, 1, 1, 0, 0, 0, 0, 0, 0, 1,
			1, 1, 1, 1, 1, 1, 1, 1, 1, 0, 0, 0, 0, 0, 0, 1,
		},
	}
}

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
// next position, and the map is carved and replaced with TILE_VISITED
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
			m.SetTile(newPos, TILE_VISITED)
			m.SetTile(wallToCarve, TILE_VISITED)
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

// printMap prints the map to terminal
func (m *Map) printMap() {
	for y := int32(0); y < m.H; y++ {
		for x := int32(0); x < m.W; x++ {

			var currentTile utilities.Vec2i32 = utilities.Vec2i32{x, y}
			fmt.Print(m.GetTile(currentTile))
		}
		fmt.Print("\n")
	}
}

// genCleanup removes the TILE_VISITED left off by the generation algorithm
func (m *Map) genCleanup() {
	for y := int32(0); y < m.H; y++ {
		for x := int32(0); x < m.W; x++ {
			var currentTile utilities.Vec2i32 = utilities.Vec2i32{x, y}
			if m.GetTile(currentTile) == TILE_VISITED {
				m.SetTile(currentTile, AIR)
			}
		}
	}
}
