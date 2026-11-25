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
camera, player, map, rendering

-step 3:
implement secondary engine logic:
menu, shooting, health

-step 4:
implement networking, connect to other players, matchmaking (?)

MILESTONES:
[50%] Render a 3D-looking room
[100%] Walk around the room
[50%] Navigate a complete map
[ ] Shoot and hit targets
[ ] Complete a playable match
[ ] Connect two players
[ ] Play a multiplayer match
*/

const rotSpeed float32 = math.Pi * 0.1

func main() {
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
		if maybePanic != nil {
			panic(maybePanic)
		}
	}
	defer quit()

	ticker := time.NewTicker(time.Second / 30)
	defer ticker.Stop()

	var loadedMap game.GameMap = game.GetExampleMap()
	var cam = graphics.Camera{
		Pos: utilities.Vec2f32{5, 4},
		Dir: utilities.Vec2f32{-1, 0},
	}

	for {
		select {
		case ev := <-s.EventQ():
			switch e := ev.(type) {
			case *tcell.EventKey:
				if e.Key() == tcell.KeyCtrlC || e.Key() == tcell.KeyEscape {
					return
				}
				switch e.Str() {
				case "w", "W":
					cam = cam.Move(loadedMap, graphics.FORWARD)
				case "s", "S":
					cam = cam.Move(loadedMap, graphics.BACKWARD)
				case "d", "D":
					cam = cam.Move(loadedMap, graphics.RIGHT)
				case "a", "A":
					cam = cam.Move(loadedMap, graphics.LEFT)
				case "q", "Q":
					cam.Dir = cam.Dir.Rotate(-rotSpeed)
				case "e", "E":
					cam.Dir = cam.Dir.Rotate(rotSpeed)
				}
			case *tcell.EventResize:
				s.Sync()
			}
		case <-ticker.C:
			s.Clear()
			graphics.Raycast(cam, loadedMap, s)
			s.Show()
		}
	}
}
