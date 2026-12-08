package graphics

import (
	"math"
	"terminal_fps/game"
	"terminal_fps/utilities"

	"github.com/gdamore/tcell/v3"
)

// Raycast fills the Pane with the rendered scene
// by performing 2D wolfenstein style raycasting
func Raycast(cam game.Player, loadedMap game.Map, p Pane) {
	const FOV = 90.0 * math.Pi / 180

	var playerPos = cam.Pos
	var lookDir = cam.Dir
	var t = float32(math.Tan(FOV / 2.0))

	var plane = utilities.Vec2f32{-cam.Dir.Y * t, cam.Dir.X * t}

	for x := int32(0); x < p.size.X; x++ {

		// translate plane into -1 ... 1 range; so if we shoot left, plane is negative as wanted
		var cameraX = 2*float32(x)/float32(p.size.X) - 1

		var rayDir = utilities.Vec2f32{lookDir.X + plane.X*cameraX, lookDir.Y + plane.Y*cameraX}
		var mapPos = utilities.V2f32toV2i32(playerPos)

		var sideDist utilities.Vec2f32
		var deltaDist utilities.Vec2f32

		if rayDir.X == 0 {
			deltaDist.X = float32(1e30)
		} else {
			deltaDist.X = float32(math.Abs(1 / float64(rayDir.X)))
		}

		if rayDir.Y == 0 {
			deltaDist.Y = float32(1e30)
		} else {
			deltaDist.Y = float32(math.Abs(1 / float64(rayDir.Y)))
		}

		var perpWallDist float32

		var stepX, stepY int32

		var transparent bool = true
		var side int8

		if rayDir.X < 0 {
			stepX = -1
			sideDist.X = (playerPos.X - float32(mapPos.X)) * deltaDist.X
		} else {
			stepX = 1
			sideDist.X = (float32(mapPos.X) + 1.0 - playerPos.X) * deltaDist.X
		}

		if rayDir.Y < 0 {
			stepY = -1
			sideDist.Y = (playerPos.Y - float32(mapPos.Y)) * deltaDist.Y
		} else {
			stepY = 1
			sideDist.Y = (float32(mapPos.Y) + 1.0 - playerPos.Y) * deltaDist.Y
		}

		for transparent {
			if sideDist.X < sideDist.Y {
				sideDist.X += deltaDist.X
				mapPos.X += stepX
				side = 0
			} else {
				sideDist.Y += deltaDist.Y
				mapPos.Y += stepY
				side = 1
			}

			transparent = loadedMap.IsTransparent(mapPos)
		}

		if side == 0 {
			perpWallDist = sideDist.X - deltaDist.X
		} else {
			perpWallDist = sideDist.Y - deltaDist.Y
		}

		if perpWallDist < 0.0001 {
			perpWallDist = 0.0001
		}

		var lineHeight = int32(float32(p.size.Y) / perpWallDist)
		var wallStyle = tcell.StyleDefault.Foreground(getColorFromDist(loadedMap.GetTile(mapPos), perpWallDist))

		drawVerticalLine(lineHeight, wallStyle, x, p)
	}
}

func drawVerticalLine(lineHeight int32, wallStyle tcell.Style, x int32, p Pane) {

	x += p.pos.X

	var drawStart int32 = -lineHeight/2 + p.size.Y/2 + p.pos.Y
	if drawStart < 0 {
		drawStart = 0
	}

	var drawEnd int32 = lineHeight/2 + p.size.Y/2 + p.pos.Y
	if drawEnd > p.size.Y {
		drawEnd = p.size.Y
	}

	for y := p.pos.Y; y < drawStart; y++ {
		p.Screen.Put(int(x), int(y), emptyStr, ceilStyle)
	}
	for y := drawStart; y < drawEnd; y++ {
		p.Screen.Put(int(x), int(y), blockStr, wallStyle)
	}
	for y := drawEnd; y < p.size.Y; y++ {
		p.Screen.Put(int(x), int(y), emptyStr, floorStyle)
	}
}
