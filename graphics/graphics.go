package graphics

import (
	"math"
	"terminal_fps/game"

	"terminal_fps/utilities"

	"github.com/gdamore/tcell/v3"
)

type RenderSettings struct {
	Fov int
}

// Raycast fills the framebuffer with the rendered scene
// by performing 2D wolfenstein style raycasting
// Initial vector setting (before rot):
// | <- planeY + dir + pos
// |
// | - - - POS
// |
// | <- -PlaneY + dir + pos
func Raycast(cam Camera, loadedMap game.GameMap, s tcell.Screen) {
	const FOV = 90.0 * math.Pi / 180

	var sx, sy int = s.Size() // screen size

	var playerPos = cam.Pos
	var lookDir = cam.Dir
	var t = float32(math.Tan(FOV / 2.0))

	var plane = utilities.Vec2f32{-cam.Dir.Y * t, cam.Dir.X * t}

	for x := 0; x < sx; x++ {

		// translate plane into -1 ... 1 range; so if we shoot left, plane is negative as wanted
		var cameraX = 2*float32(x)/float32(sx) - 1

		var rayDir = utilities.Vec2f32{lookDir.X + plane.X*cameraX, lookDir.Y + plane.Y*cameraX}
		var mapPos = utilities.Vec2i32{int32(playerPos.X), int32(playerPos.Y)}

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

		var hit = false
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

		for !hit {
			if sideDist.X < sideDist.Y {
				sideDist.X += deltaDist.X
				mapPos.X += stepX
				side = 0
			} else {
				sideDist.Y += deltaDist.Y
				mapPos.Y += stepY
				side = 1
			}

			if loadedMap.IsWall(mapPos.X, mapPos.Y) != 0 {
				hit = true
			}
		}

		if side == 0 {
			perpWallDist = sideDist.X - deltaDist.X
		} else {
			perpWallDist = sideDist.Y - deltaDist.Y
		}

		if perpWallDist < 0.0001 {
			perpWallDist = 0.0001
		}

		var lineHeight = int(float32(sy) / perpWallDist)
		var drawChar string = getCharFromDistance(perpWallDist)

		drawVerticalLine(lineHeight, drawChar, x, s)
	}
}

func drawVerticalLine(lineHeight int, drawChar string, x int, s tcell.Screen) {
	var _, sy int = s.Size()

	var drawStart int = -lineHeight/2 + sy/2
	if drawStart < 0 {
		drawStart = 0
	}

	var drawEnd int = lineHeight/2 + sy/2
	if drawEnd > sy {
		drawEnd = sy
	}

	for y := drawStart; y < drawEnd; y++ {
		s.Put(x, y, drawChar, tcell.StyleDefault)
	}
}

func getCharFromDistance(perpWallDist float32) string {
	switch {
	case perpWallDist >= 0 && perpWallDist <= 1:
		return "o"
	case perpWallDist > 1 && perpWallDist <= 2:
		return "O"
	case perpWallDist > 2 && perpWallDist <= 3:
		return "&"
	default:
		return "#"
	}
}
