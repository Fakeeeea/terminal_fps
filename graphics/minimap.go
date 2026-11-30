package graphics

import (
	"terminal_fps/game"
	"terminal_fps/utilities"

	"github.com/gdamore/tcell/v3"
)

//{tcell.RuneULCorner, tcell.RuneTTee, tcell.RuneURCorner,
//tcell.RuneLTee, tcell.RunePlus, tcell.RuneRTee,
//tcell.RuneLLCorner, tcell.RuneBTee, tcell.RuneLRCorner}

/*
Minimap milestones:

[] draw a full minimap - this in graphics tho
[] show what was visited - maybe I have to store visited cells
[] show what was seen, together with visited - or seen cells? AIR_SEEN tag

*/

// if up is 0001 = 1 = 0x1
// and right is 0010 = 2 = 0x2
// and down is 0100 = 4 = 0x4
// and left is 1000 = 8 = 0x8
// then, every combination of directions is unique
// 0 is no dirs allowed
// 1 is up
// 2 is right
// 3 is up, right

// 4 is down
// 5 is down, up
// 6 is down, right
// 7 is down, right, up

// 8 is left
// 9 is left, up
// 10 is left, right
// 11 is left, right, up

// 12 is left, down
// 13 is left, down, up
// 14 is left, down, right
// 15 is left, down, right, up
var corridorLookup [16]rune = [16]rune{
	' ', 0x2568, 0x255E, 0x255A,
	0x2565, 0x2551, 0x2554, 0x2560,
	0x2561, 0x255D, 0x2550, 0x2569,
	0x2557, 0x2563, 0x2566, 0x256C,
}

func DrawMinimap(cam game.Player, loadedMap game.Map, p Pane) {
	var radius int32 = int32(float32(p.size.X) * 0.5)

	var dirs [4]utilities.Vec2i32 = [4]utilities.Vec2i32{
		{0, -1},
		{1, 0},
		{0, 1},
		{-1, 0},
	}

	for y := int32(cam.Pos.Y) - radius; y < int32(cam.Pos.Y)+radius; y++ {
		for x := int32(cam.Pos.X) - radius; x < int32(cam.Pos.X)+radius; x++ {

			var out rune

			var pos = utilities.Vec2i32{x, y}

			if pos == utilities.V2f32toV2i32(cam.Pos) {
				out = '*'
			} else if loadedMap.IsWalkable(pos) {
				var code int32 = int32(0)
				for i := 0; i < 4; i++ {
					var newPos = utilities.Add(pos, dirs[i])

					if loadedMap.IsWalkable(newPos) {
						code |= 1 << i
					}
				}
				out = corridorLookup[code]
			}

			p.screen.Put(int(x), int(y), string(out), tcell.StyleDefault)
		}
	}
}
