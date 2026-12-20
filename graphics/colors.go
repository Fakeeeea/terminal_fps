package graphics

import (
	"math"
	"terminal_fps/game"
	"time"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
)

var (
	ceilStyle  = tcell.StyleDefault.Background(color.NewRGBColor(20, 20, 30))
	floorStyle = tcell.StyleDefault.Background(color.NewRGBColor(45, 40, 35))
)

const (
	shadeLevels   = 8 // distinct brightness steps
	minBrightness = 0.12
)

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
	case game.TILE_END,
		game.END_SEEN:
		r = 255
		g = 255
		b = 0
	case game.TILE_STONE,
		game.STONE_SEEN:
		t := float64(time.Now().UnixMilli()) / 1000

		r = float32(127 + 127*math.Sin(t))
		g = float32(127 + 127*math.Sin(t+2*math.Pi/3))
		b = float32(127 + 127*math.Sin(t+4*math.Pi/3))
	default:
		r = 255
		g = 255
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
