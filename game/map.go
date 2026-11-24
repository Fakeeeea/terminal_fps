package game

type GameMap struct {
	W, H  int32
	Tiles []int32
}

func (m GameMap) IsWall(x, y int32) int32 {
	if x < 0 || x >= m.W || y < 0 || y >= m.H {
		return 1
	}
	return m.Tiles[y*m.W+x]
}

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
