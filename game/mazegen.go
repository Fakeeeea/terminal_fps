package game

import (
	"math/rand/v2"
	"terminal_fps/utilities"
)

// GenerateMapL generates a Map of size s, with the farthest tile set to END
func GenerateMapL(s utilities.Vec2i32) Map {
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

// GenerateMapS generates a Map of size s, placing N stones around
func GenerateMapS(s utilities.Vec2i32, n int32) Map {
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

	out.spawnStones(n, start)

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

// spawnStones places n stones at dead ends through the map, avoiding starting position "p"
// if dead ends count is lower than stones count, stones count is reduced to match dead ends count, -1
func (m *Map) spawnStones(n int32, p utilities.Vec2i32) {
	// A dead end is any tile that has 3 non-walkable tiles around it.
	// The only illegal position, if it is a dead-end, is the starting position.

	var deadEnds []utilities.Vec2i32 = m.listDeadEnds()

	if len(deadEnds) == int(n) {
		n = int32(len(deadEnds)) - 1
	}

	for i := int32(0); i < n; i++ {
		var newPos = p
		for newPos == p {
			newPos = deadEnds[rand.IntN(len(deadEnds))]
		}
		m.SetTile(newPos, TILE_STONE)
	}
}

// listDeadEnds returns a slice with the positions of all the various dead-ends.
func (m *Map) listDeadEnds() []utilities.Vec2i32 {
	var startPos utilities.Vec2i32 = utilities.Vec2i32{1, 1}

	return m.travelTileD(startPos, startPos)
}

// travelTileD tries to travel in a direction different from the coming from direction.
// It returns the farthest traveled tile, together with a found deadEnds.
// base case: cannot move in any direction that isn't the coming from direction
// recursive case: can move to some direction that isn't the coming from direction,
// try to move in one direction, when recursive case returns dead-ends, append then to own dead-ends slice.
// at the end, return own dead-end slice, having both own and all inner recursive branches dead-ends.
func (m *Map) travelTileD(comingFrom utilities.Vec2i32, currentTile utilities.Vec2i32) []utilities.Vec2i32 {
	var deadEnds []utilities.Vec2i32

	var dirs [4]utilities.Vec2i32 = [4]utilities.Vec2i32{
		{0, 1},
		{1, 0},
		{0, -1},
		{-1, 0}}

	var hasTraveled bool = false

	for i := 0; i < 4; i++ {
		var newPos utilities.Vec2i32 = utilities.Add(currentTile, dirs[i])
		if newPos == comingFrom {
			continue
		}

		if m.IsWalkable(newPos) {
			hasTraveled = true

			deadEnds = append(deadEnds, m.travelTileD(currentTile, newPos)...)
		}
	}

	if !hasTraveled {
		deadEnds = append(deadEnds, currentTile)
	}

	return deadEnds
}

// findFarthestTile returns the farthest tile in Map from p
func (m *Map) findFarthestTile(p utilities.Vec2i32) utilities.Vec2i32 {
	var farthest utilities.Vec2i32

	farthest, _ = m.travelTileL(p, p)

	return farthest
}

// travelTileL tries to travel in a direction different from the coming from direction.
// It returns the farthest traveled tile, and amount traveled from first call.
// base case: cannot move in any direction that isn't the coming from direction
// recursive case: can move to some direction that isn't the coming from direction,
// try to move in one direction and see the end result of length. if it's higher than
// on other directions, store.
func (m *Map) travelTileL(comingFrom utilities.Vec2i32, currentTile utilities.Vec2i32) (utilities.Vec2i32, int32) {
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
			currentPos, currentTravel = m.travelTileL(currentTile, newPos)
			currentTravel++

			if currentTravel > maxTraveled {
				maxTraveled = currentTravel
				maxPos = currentPos
			}
		}
	}

	return maxPos, maxTraveled
}
