package game

import "terminal_fps/utilities"

const vIEW_DISTANCE int32 = int32(5)

// UpdateVisited sets the map p tile to AIR_SEEN,
// or END_SEEN if it's the end tile
func (m *Map) UpdateVisited(p utilities.Vec2i32) {

	var t Tile = m.GetTile(p)

	if t == AIR_SEEN || t == END_SEEN || t == STONE_SEEN {
		return
	}

	if t == TILE_END {
		m.SetTile(p, END_SEEN)
	} else if t == TILE_STONE {
		m.SetTile(p, STONE_SEEN)
	} else {
		m.SetTile(p, AIR_SEEN)
	}
}

// UpdateMinimap sets the minimap tiles around the player (max dist vIEW_DISTANCE) to AIR_SEEN
func (m *Map) UpdateMinimap(p utilities.Vec2i32) {
	var dirs [4]utilities.Vec2i32 = [4]utilities.Vec2i32{ // diagonal directions are never generated anyways
		{0, -1},
		{1, 0},
		{0, 1},
		{-1, 0},
	}

	m.UpdateVisited(p)

	for i := 0; i < 4; i++ {
		for d := int32(1); d <= vIEW_DISTANCE; d++ {
			var scaledDir utilities.Vec2i32 = dirs[i].ScalarMult(d)
			var viewPos utilities.Vec2i32 = utilities.Add(p, scaledDir)

			if !m.IsWalkable(viewPos) {
				break
			}

			m.UpdateVisited(viewPos)
		}
	}
}
