package game

import (
	"math/rand/v2"
	"slices"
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

	//var start utilities.Vec2i32 = utilities.Vec2i32{-1, 1}
	//var _, maxPos = out.carvePassageFrom(start)
	//out.genCleanup()

	//out.SetTile(maxPos, TILE_END)

	var start utilities.Vec2i32 = utilities.Vec2i32{1, 1}
	out.primsGen(start)
	out.genCleanup()

	//out.printMap()
	//time.Sleep(200 * time.Second)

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

// primsGen generates a Map maze from starting position p using Prim's algorithm.
// Every cell close to an already visited cell is added as a leaf, every time a random
// leaf is selected and a path to it and a random adjacent cell is carved. When there are no
// more leaves, the algorithm returns
func (m *Map) primsGen(p utilities.Vec2i32) {
	var leaves []utilities.Vec2i32

	var dirs [4]utilities.Vec2i32 = [4]utilities.Vec2i32{
		{0, 2},
		{2, 0},
		{0, -2},
		{-2, 0}}

	m.SetTile(p, TILE_VISITED_GEN)
	m.updateLeavesSlice(&leaves, p)

	for len(leaves) > 0 {
		var leafIndex int = rand.Int() % len(leaves)
		var leaf utilities.Vec2i32 = leaves[leafIndex]
		leaves = slices.Delete(leaves, leafIndex, leafIndex+1)

		rand.Shuffle(len(dirs), func(i, j int) {
			dirs[i], dirs[j] = dirs[j], dirs[i]
		})

		for i := 0; i < 4; i++ {
			var comingPos utilities.Vec2i32 = utilities.Add(leaf, dirs[i])
			var wallToCarve utilities.Vec2i32 = utilities.Add(leaf, dirs[i].ScalarDiv(2))
			if m.GetTile(comingPos) == TILE_VISITED_GEN {
				m.SetTile(leaf, TILE_VISITED_GEN)
				m.SetTile(wallToCarve, TILE_VISITED_GEN)
				m.updateLeavesSlice(&leaves, leaf)
				break
			}
		}
	}

}

// updateLeavesSlice adds the non-TILE_VISITED_GEN tiles surrounding p to leaves slice
// todo: remember if a tile is already in the slice or not otherwise makes a lot of loops
func (m *Map) updateLeavesSlice(leaves *[]utilities.Vec2i32, p utilities.Vec2i32) {
	var dirs [4]utilities.Vec2i32 = [4]utilities.Vec2i32{
		{0, 2},
		{2, 0},
		{0, -2},
		{-2, 0}}

	for i := 0; i < 4; i++ {
		var newPos utilities.Vec2i32 = utilities.Add(p, dirs[i])
		if m.IsWalkable(newPos) && m.GetTile(p) != AIR_SEEN {
			*leaves = append(*leaves, newPos)
			m.SetTile(newPos, AIR_SEEN)
		}
	}
}
