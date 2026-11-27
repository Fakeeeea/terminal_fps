package game

type Tile int8

// Different types of tiles
const (
	AIR Tile = iota
	WALL_GREY
	WALL_RED
	WALL_BLUE
	WALL_GREEN
	TILE_END
)

// GameMap represents a map as a collection of tiles of size W * H
type GameMap struct {
	W, H  int32
	Tiles []Tile
}

// GetTile checks whenever a map's tile is solid or not. If the check happens outside the
// map region, WALL_GREY is returned.
func (m GameMap) GetTile(x, y int32) Tile {
	if x < 0 || x >= m.W || y < 0 || y >= m.H {
		return 1
	}
	return m.Tiles[y*m.W+x]
}

// IsEnd checks whenever a map's tile is the end tile or not.
func (m GameMap) IsEnd(x, y int32) bool {
	if x < 0 || x >= m.W || y < 0 || y >= m.H {
		return false
	}
	return m.Tiles[y*m.W+x] == TILE_END
}

// GetExampleMap returns an example 8x8 map
func GetExampleMap() GameMap {
	return GameMap{
		W: 16,
		H: 16,
		Tiles: []Tile{
			1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
			1, 0, 0, 0, 0, 0, 0, 1, 1, 0, 0, 0, 0, 0, 0, 1,
			1, 0, 2, 0, 0, 3, 0, 1, 1, 0, 0, 0, 0, 0, 0, 1,
			1, 0, 0, 0, 0, 0, 0, 1, 1, 0, 0, 0, 0, 0, 0, 1,
			1, 0, 0, 0, 0, 0, 0, 1, 1, 0, 0, 0, 0, 0, 0, 1,
			1, 0, 4, 0, 0, 5, 0, 1, 1, 0, 0, 0, 0, 0, 0, 1,
			1, 0, 0, 0, 0, 0, 0, 1, 1, 0, 0, 0, 0, 0, 0, 1,
			1, 1, 1, 0, 0, 1, 1, 1, 1, 0, 0, 0, 0, 0, 0, 1,
			1, 1, 1, 0, 0, 1, 1, 1, 1, 0, 0, 0, 0, 0, 0, 1,
			1, 0, 0, 0, 0, 0, 0, 1, 1, 0, 0, 0, 0, 0, 0, 1,
			1, 0, 2, 0, 0, 3, 0, 1, 1, 0, 0, 0, 0, 0, 0, 1,
			1, 0, 0, 0, 0, 0, 0, 1, 1, 0, 0, 0, 0, 0, 0, 1,
			1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1,
			1, 0, 4, 0, 0, 5, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1,
			1, 0, 0, 0, 0, 0, 0, 1, 1, 0, 0, 0, 0, 0, 0, 1,
			1, 1, 1, 1, 1, 1, 1, 1, 1, 0, 0, 0, 0, 0, 0, 1,
		},
	}
}
