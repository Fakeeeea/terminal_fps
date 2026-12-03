package main

import (
	"log"
	"math"
	"terminal_fps/game"
	"terminal_fps/graphics"
	"terminal_fps/utilities"
	"time"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
)

/*

main idea:
terminal fps; raycasted map.

-step 1: learn go

-step 2:
implement core engine logic:
camera, map, rendering

-step 3:
implement secondary engine logic:
maze generation, menu

-step 4:
implement networking, connect to other players (pvp?), matchmaking (?)

MILESTONES:
[100%] Render a 3D-looking room
[90%] Walk around the room
[100%] Navigate a complete map
[50%] Set game finish
[50%] Generate mazes on the go
[ ] Complete a playable match
[ ] Connect two players
[ ] Play a multiplayer match
*/

const rotSpeed float32 = math.Pi * 0.125

func main() {

	//var exampleMap = game.GenerateMap(utilities.Vec2i32{7, 7})
	//exampleMap.UpdateMinimap(utilities.Vec2i32{7, 7})

	// Setup tcell
	s, err := tcell.NewScreen()
	if err != nil {
		log.Fatalf("%+v", err)
	}
	if err := s.Init(); err != nil {
		log.Fatalf("%+v", err)
	}
	s.SetStyle(tcell.StyleDefault.Background(color.Reset).Foreground(color.Reset))
	s.EnablePaste()
	s.Clear()

	quit := func() {
		maybePanic := recover()
		s.Fini()
		if maybePanic != nil { panic(maybePanic) }
	}
	defer quit()

	ticker := time.NewTicker(time.Second / 30)
	defer ticker.Stop()

	var mapSize utilities.Vec2i32 = utilities.Vec2i32{100, 100}
	var loadedMap game.Map = game.GenerateMap(mapSize)
	var player = game.Player{
		Pos: utilities.Vec2f32{1.5, 1.5},
		Dir: utilities.Vec2f32{1, 0},
	}

	var x, y = s.Size()
	var x32 = int32(x)
	var y32 = int32(y)
	var rightPane = graphics.NewPane("game", utilities.Vec2i32{x32 - 30, y32}, utilities.Vec2i32{31, 0}, s)
	var leftPane = graphics.NewPane("info", utilities.Vec2i32{30, y32}, utilities.Vec2i32{0, 0}, s)

	rightPane.SetJoins(true, false)
	leftPane.SetJoins(false, true)

	for {
		select {
		case ev := <-s.EventQ():
			switch e := ev.(type) {
			case *tcell.EventKey:
				if e.Key() == tcell.KeyCtrlC || e.Key() == tcell.KeyEscape {
					return
				}
				if e.Key() == tcell.KeyRight {
					player.Dir = player.Dir.Rotate(rotSpeed)
				} else if e.Key() == tcell.KeyLeft {
					player.Dir = player.Dir.Rotate(-rotSpeed)
				} else {
					switch e.Str() {
					case "w", "W":
						player.Press(game.FORWARD)
					case "s", "S":
						player.Press(game.BACKWARD)
					case "d", "D":
						player.Press(game.RIGHT)
					case "a", "A":
						player.Press(game.LEFT)
					case "q", "Q":
						player.Dir = player.Dir.Rotate(-rotSpeed)
					case "e", "E":
						player.Dir = player.Dir.Rotate(rotSpeed)
					}
				}

			case *tcell.EventResize:
				x, y := s.Size()

				var ratio float32 = 0.1
				rightPane.SetRect(utilities.Vec2i32{int32(float32(x)*ratio) - 1, int32(0)},
					utilities.Vec2i32{int32(float32(x)-float32(x)*ratio) + 1, int32(y)})
				leftPane.SetRect(utilities.Vec2i32{0, int32(0)},
					utilities.Vec2i32{int32(float32(x) * ratio), int32(y)})
				s.Sync()
			}
		case <-ticker.C:
			player.Update(&loadedMap)
			loadedMap.UpdateMinimap(utilities.V2f32toV2i32(player.Pos))

			s.Clear()
			graphics.Raycast(player, loadedMap, rightPane)
			graphics.DrawMinimap(player, loadedMap, leftPane)
			rightPane.DrawBorders()
			leftPane.DrawBorders()
			s.Show()
		}
	}
}
