package graphics

import (
	"math"
	"terminal_fps/game"

	"terminal_fps/utilities"

	"github.com/gdamore/tcell/v3"
)

/*
 * Player represents the player location and facing direction
 * - pos Vec2f : player location
 * - dir Vec2f : player facing direction
 */
type Camera struct {
	Pos, Dir utilities.Vec2f32
}

type RenderSettings struct {
	Fov int
}

/*
 * Raycast fills the framebuffer with the rendered scene
 * by performing 2D wolfenstein style raycasting
 * Initial vector setting (before rot):
 * | <- planeY + dir + pos
 * |
 * | - - - POS
 * |
 * | <- -PlaneY + dir + pos
 */
func Raycast(cam Camera, loadedMap game.GameMap, s tcell.Screen) {
	const FOV = 90.0 * math.Pi / 180

	var sx, sy int = s.Size() // screen size

	var playerPos = cam.Pos
	var plane = utilities.Vec2f32{0, float32(math.Tan(FOV / 2.0))}
	var lookDir = utilities.Vec2f32{-1, 0} // looking direction vec

	for x := 0; x < sx; x++ {
		/*
			translate plane into -1 ... 1 range; so if we shoot left, plane is negative as wanted
		*/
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

		var lineHeight = int(float32(sy) / perpWallDist)

		var drawStart int = -lineHeight/2 + sy/2
		if drawStart < 0 {
			drawStart = 0
		}

		var drawEnd int = lineHeight/2 + sy/2
		if drawEnd >= sy {
			drawEnd = sy - 1
		}

		var draw string

		perpWallDist = float32(math.Abs(float64(perpWallDist)))

		switch {
		case perpWallDist >= 0 && perpWallDist <= 1:
			draw = "o"
		case perpWallDist > 1 && perpWallDist <= 2:
			draw = "O"
		case perpWallDist > 2 && perpWallDist <= 3:
			draw = "&"
		case perpWallDist > 3:
			draw = "#"
		}

		for y := drawStart; y < drawEnd; y++ {
			s.Put(x, y, draw, tcell.StyleDefault)
		}
	}
}

/*
func magnitude(a utilities.Vec2f32) float32 {
	return float32(math.Sqrt(float64(a.X*a.X + a.Y*a.Y)))
}

func addVec(a, b Vec2f32) Vec2f32 {
	return Vec2f32{a.x + b.x, a.y + b.y}
}

func subVec(a, b Vec2f32) Vec2f32 {
	return Vec2f32{a.x - b.x, a.y - b.y}
}

func dotProduct(a, b Vec2f32) float32 {
	return a.x*b.x + a.y*b.y
}

func rotateVec(v Vec2f32, w float32) Vec2f32 {
	a := float64(w)
	c := float32(math.Cos(a))
	s := float32(math.Sin(a))

	return Vec2f32{v.x*c - v.y*s, v.x*s + v.y*c}
}*/
