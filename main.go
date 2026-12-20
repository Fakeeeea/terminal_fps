package main

import (
	"log"
	"terminal_fps/app"
	"time"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
)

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

	instance.Init(s)

	for {
		select {
		case ev := <-s.EventQ():
			switch e := ev.(type) {
			case *tcell.EventKey:
				if e.Key() == tcell.KeyCtrlC || e.Key() == tcell.KeyEscape {
					return
				}

				instance.HandleInput(e)

			case *tcell.EventResize:
				instance.ResizePanes(s)
				s.Sync()
			}
		case <-ticker.C:
			s.Clear()
			instance.Run()
			s.Show()

			if instance.ShouldQuit() {
				return
			}
		}
	}
}
