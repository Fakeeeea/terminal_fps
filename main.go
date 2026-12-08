package main

import (
	"log"
	"terminal_fps/app"
	"terminal_fps/game"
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

var instance app.Instance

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

	//Setup ticker
	ticker := time.NewTicker(time.Second / 30)
	defer ticker.Stop()

	//Setup game
	var mapSize utilities.Vec2i32 = utilities.Vec2i32{7, 7}
	var loadedMap game.Map = game.GenerateMap(mapSize)
	var player = game.Player{
		Pos: utilities.Vec2f32{1.5, 1.5},
		Dir: utilities.Vec2f32{1, 0},
	}

	instance.Init(s)
	instance.SetPlayer(player)
	instance.SetMap(loadedMap)

	for {
		select {
		case ev := <-s.EventQ():
			switch e := ev.(type) {
			case *tcell.EventKey:
				if e.Key() == tcell.KeyCtrlC || e.Key() == tcell.KeyEscape {
					return
				} else {
					instance.HandleInput(e.Str())
				}
			case *tcell.EventResize:
				instance.ResizePanes(s)
				s.Sync()
			}
		case <-ticker.C:
			s.Clear()
			instance.Run()
			s.Show()
		}
	}
}
