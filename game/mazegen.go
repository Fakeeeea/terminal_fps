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
	out.Generated = true

	out.initEmptyMap()

	var start utilities.Vec2i32 = utilities.Vec2i32{1, 1}
	out.primsGen(start)
	out.genCleanup()

	out.SetTile(out.findFarthestTile(start), TILE_END)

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
		var leafIndex int = rand.IntN(len(leaves))
		var leaf utilities.Vec2i32 = leaves[leafIndex]

		leaves[leafIndex] = leaves[len(leaves)-1]
		leaves = leaves[:len(leaves)-1]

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
func (m *Map) updateLeavesSlice(leaves *[]utilities.Vec2i32, p utilities.Vec2i32) {
	var dirs [4]utilities.Vec2i32 = [4]utilities.Vec2i32{
		{0, 2},
		{2, 0},
		{0, -2},
		{-2, 0}}

	for i := 0; i < 4; i++ {
		var newPos utilities.Vec2i32 = utilities.Add(p, dirs[i])
		if m.IsWalkable(newPos) && m.GetTile(newPos) != AIR_SEEN {
			*leaves = append(*leaves, newPos)
			m.SetTile(newPos, AIR_SEEN)
		}
	}
}

// findFarthestTile returns the farthest tile in Map from p
func (m *Map) findFarthestTile(p utilities.Vec2i32) utilities.Vec2i32 {
	var farthest utilities.Vec2i32

	farthest, _ = m.travelTile(p, p)

	return farthest
}

// travelTile tries to travel in a direction different from the coming from direction.
// It returns the farthest traveled tile, and amount traveled from first call.
// base case: cannot move in any direction that isn't the coming from direction
// recursive case: can move to some direction that isn't the coming from direction,
// try to move in one direction and see the end result of length. if it's higher than
// on other directions, store.
func (m *Map) travelTile(comingFrom utilities.Vec2i32, currentTile utilities.Vec2i32) (utilities.Vec2i32, int32) {
	var dirs [4]utilities.Vec2i32 = [4]utilities.Vec2i32{
		{0, 1},
		{1, 0},
		{0, -1},
		{-1, 0}}

	var maxTraveled int32 = int32(0)
	var maxPos utilities.Vec2i32 = currentTile

	for i := 0; i < 4; i++ {
		var newPos utilities.Vec2i32 = utilities.Add(currentTile, dirs[i])
		if newPos == comingFrom {
			continue
		}

		var currentTravel int32 = int32(0)
		var currentPos utilities.Vec2i32

		if m.IsWalkable(newPos) {
			currentPos, currentTravel = m.travelTile(currentTile, newPos)
			currentTravel++

			if currentTravel > maxTraveled {
				maxTraveled = currentTravel
				maxPos = currentPos
			}
		}
	}

	return maxPos, maxTraveled
}
