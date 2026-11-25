package game

// GameMap represents a map as a collection of tiles of size W * H
type GameMap struct {
	W, H  int32
	Tiles []int32
}

// IsWall checks whenever a map's tile is solid or not. If the check happens outside the
// map region, 1 is returned.
func (m GameMap) IsWall(x, y int32) int32 {
	if x < 0 || x >= m.W || y < 0 || y >= m.H {
		return 1
	}
	return m.Tiles[y*m.W+x]
}

// GetExampleMap returns an example 8x8 map
func GetExampleMap() GameMap {
	return GameMap{
		W: 8,
		H: 8,
		Tiles: []int32{
			1, 1, 1, 1, 1, 1, 1, 1,
			1, 0, 0, 0, 0, 0, 0, 1,
			1, 0, 2, 0, 0, 3, 0, 1,
			1, 0, 0, 0, 0, 0, 0, 1,
			1, 0, 0, 0, 0, 0, 0, 1,
			1, 0, 4, 0, 0, 5, 0, 1,
			1, 0, 0, 0, 0, 0, 0, 1,
			1, 1, 1, 1, 1, 1, 1, 1,
		},
	}
}
