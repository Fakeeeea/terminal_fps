package game

import (
	"fmt"
	"terminal_fps/utilities"
)

type Tile int8

// Different types of tiles
const (
	AIR Tile = iota
	AIR_SEEN
	END_SEEN
	WALL_OUT
	WALL_GREY
	WALL_RED
	WALL_BLUE
	WALL_GREEN
	TILE_END
	TILE_VISITED_GEN
	TILE_STONE
	STONE_SEEN
)

// Map represents a map as a collection of tiles of size W * H
type Map struct {
	W, H  int32
	Tiles []Tile

	Generated bool
}

// GetTile returns the map's tile at p. Returns 1 if outside bounds
func (m *Map) GetTile(p utilities.Vec2i32) Tile {
	if !m.Generated {
		return WALL_OUT
	}

	if p.X < 0 || p.X >= m.W || p.Y < 0 || p.Y >= m.H {
		return WALL_OUT
	}
	return m.Tiles[p.Y*m.W+p.X]
}

// IsWalkable checks whenever a map's tile is walkable. Returns false if out of bounds
func (m *Map) IsWalkable(p utilities.Vec2i32) bool {
	var tile Tile = m.GetTile(p)

	if tile == AIR || tile == AIR_SEEN || tile == TILE_END || tile == END_SEEN || tile == TILE_STONE || tile == STONE_SEEN {
		return true
	}

	return false
}

// IsTransparent checks whenever a map's tile is transparent (raycast ignored) or not.
func (m *Map) IsTransparent(p utilities.Vec2i32) bool {
	var tile Tile = m.GetTile(p)

	if tile == AIR || tile == AIR_SEEN {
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
	if tile == TILE_END || tile == END_SEEN {
		return true
	}
	return false
}

// IsStone checks whenever a map's tile is a TILE_STONE tile or not.
func (m *Map) IsStone(p utilities.Vec2i32) bool {
	var tile Tile = m.GetTile(p)
	if tile == TILE_STONE || tile == STONE_SEEN {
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

// printMap prints the map to terminal
func (m *Map) printMap() {
	if !m.Generated {
		return
	}

	for y := int32(0); y < m.H; y++ {
		for x := int32(0); x < m.W; x++ {

			var currentTile utilities.Vec2i32 = utilities.Vec2i32{x, y}
			fmt.Print(m.GetTile(currentTile))
		}
		fmt.Print("\n")
	}
}
