package graphics

import (
	"math"
	"terminal_fps/game"

	"terminal_fps/utilities"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
)

const (
	shadeLevels   = 8 // distinct brightness steps
	minBrightness = 0.12
)

var (
	blockStr   = string(tcell.RuneBlock)
	emptyStr   = " "
	ceilStyle  = tcell.StyleDefault.Background(color.NewRGBColor(20, 20, 30))
	floorStyle = tcell.StyleDefault.Background(color.NewRGBColor(45, 40, 35))
)

// Raycast fills the framebuffer with the rendered scene
// by performing 2D wolfenstein style raycasting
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

		var hit game.Tile = 0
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

		for hit <= 0 {
			if sideDist.X < sideDist.Y {
				sideDist.X += deltaDist.X
				mapPos.X += stepX
				side = 0
			} else {
				sideDist.Y += deltaDist.Y
				mapPos.Y += stepY
				side = 1
			}

			hit = loadedMap.GetTile(mapPos.X, mapPos.Y)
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
		var wallStyle = tcell.StyleDefault.Foreground(getColorFromDist(hit, perpWallDist))

		drawVerticalLine(lineHeight, wallStyle, x, s)
	}
}

func drawVerticalLine(lineHeight int, wallStyle tcell.Style, x int, s tcell.Screen) {
	var _, sy int = s.Size()

	var drawStart int = -lineHeight/2 + sy/2
	if drawStart < 0 {
		drawStart = 0
	}

	var drawEnd int = lineHeight/2 + sy/2
	if drawEnd > sy {
		drawEnd = sy
	}

	for y := 0; y < drawStart; y++ {
		s.Put(x, y, emptyStr, ceilStyle)
	}
	for y := drawStart; y < drawEnd; y++ {
		s.Put(x, y, blockStr, wallStyle)
	}
	for y := drawEnd; y < sy; y++ {
		s.Put(x, y, emptyStr, floorStyle)
	}
}

func getColorFromDist(tile game.Tile, dist float32) tcell.Color {
	var r, g, b float32
	switch tile {
	case game.WALL_GREY:
		r = 150
		g = 150
		b = 150
	case game.WALL_RED:
		r = 255
		g = 0
		b = 0
	case game.WALL_GREEN:
		r = 0
		g = 255
		b = 0
	case game.WALL_BLUE:
		r = 0
		g = 0
		b = 255
	case 5:
		r = 0
		g = 255
		b = 255
	case 6:
		r = 255
		g = 0
		b = 255
	}

	brightness := 1 / dist
	if brightness > 1 {
		brightness = 1
	}
	if brightness < minBrightness {
		brightness = minBrightness
	}

	brightness = float32(math.Round(float64(brightness*shadeLevels))) / shadeLevels

	return color.NewRGBColor(int32(r*brightness), int32(g*brightness), int32(b*brightness))
}
