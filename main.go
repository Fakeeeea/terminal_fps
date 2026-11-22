package main

import (
	"log"
	"terminal_fps/graphics"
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
[ ] Render a 3D-looking room
[ ] Walk around the room
[ ] Navigate a complete map
[ ] Shoot and hit targets
[ ] Complete a playable match
[ ] Connect two players
[ ] Play a multiplayer match
*/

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

	for {
		select {
		case ev := <-s.EventQ():
			switch e := ev.(type) {
			case *tcell.EventKey:
				if e.Key() == tcell.KeyCtrlC || e.Key() == tcell.KeyEscape {
					return
				}
			case *tcell.EventResize:
				s.Sync()
			}
		case <-ticker.C:
			s.Clear()
			graphics.Raycast(graphics.ExampleMap, s)
			s.Show()
		}
	}
}
