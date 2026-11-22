package graphics

import (
	"math"

	"github.com/gdamore/tcell/v3"
)

/* Vec2f32 represents a x, y vector with float32 components*/
type Vec2f32 struct {
	x, y float32
}

/*
 * Player represents the player location and facing direction
 * - pos Vec2f : player location
 * - dir Vec2f : player facing direction
 */
type Player struct {
	pos, dir Vec2f32
}

var ExampleMap = [64]bool{true, true, true, true, true, true, true, true,
	true, false, true, false, false, false, false, true,
	true, false, false, false, false, false, false, true,
	true, false, true, false, false, true, false, true,
	true, false, false, false, false, false, false, true,
	true, false, false, false, false, false, false, true,
	true, false, false, false, false, false, false, true,
	true, true, true, true, true, true, true, true}

/*
 * Raycast fills the framebuffer with the rendered scene
 * by performing 2D wolfenstein style raycasting
 */
func Raycast(loadedMap [64]bool, s tcell.Screen) {
	var sx, sy int = s.Size() // screen size

	var px, py float32 = 4, 3 //player pos

	var planeX, planeY float32 = 0, 0.66

	var dx, dy float32 = -1, 0 //direction vec

	for i := 0; i < sx; i++ {
		var cameraX = 2*float32(i)/float32(sx) - 1

		var rayDirX = dx + planeX*cameraX
		var rayDirY = dy + planeY*cameraX

		var mapX, mapY = int(px), int(py)
		var sDistX, sDistY float32

		var deltaDistX, deltaDistY float32

		if rayDirX == 0 {
			deltaDistX = float32(1e30)
		} else {
			deltaDistX = float32(math.Abs(1 / float64(rayDirX)))
		}

		if rayDirY == 0 {
			deltaDistY = float32(1e30)
		} else {
			deltaDistY = float32(math.Abs(1 / float64(rayDirY)))
		}

		var perpWallDist float32

		var stepX, stepY int

		var hit = 0
		var side int

		if rayDirX < 0 {
			stepX = -1
			sDistX = (px - float32(mapX)) * deltaDistX
		} else {
			stepX = 1
			sDistX = (float32(mapX) + 1.0 - px) * deltaDistX
		}

		if rayDirY < 0 {
			stepY = -1
			sDistY = (py - float32(mapY)) * deltaDistY
		} else {
			stepY = 1
			sDistY = (float32(mapY) + 1.0 - py) * deltaDistY
		}

		for hit == 0 {
			if sDistX < sDistY {
				sDistX += deltaDistX
				mapX += stepX
				side = 0
			} else {
				sDistY += deltaDistY
				mapY += stepY
				side = 1
			}

			if loadedMap[mapY*8+mapX] {
				hit = 1
			}
		}

		if side == 0 {
			perpWallDist = sDistX - deltaDistX
		} else {
			perpWallDist = sDistY - deltaDistY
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
		switch {
		case perpWallDist > 0 && perpWallDist <= 1:
			draw = "o"
		case perpWallDist > 1 && perpWallDist <= 2:
			draw = "O"
		case perpWallDist > 2 && perpWallDist <= 3:
			draw = "&"
		case perpWallDist > 3:
			draw = "#"
		}

		for y := drawStart; y < drawEnd; y++ {
			s.Put(i, y, draw, tcell.StyleDefault)
		}
	}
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
}
