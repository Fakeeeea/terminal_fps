package app

import (
	"terminal_fps/graphics"
	"terminal_fps/utilities"

	"github.com/gdamore/tcell/v3"
)

// Menu holds information about the menu, where:
// buttons []string : holds the title of the various buttons, and implicitly their ID
// focused int32 : holds the currently focused button
// i *Instance : pointer to the father instance
type Menu struct {
	buttons []string
	focused int32

	i *Instance
}

// Button holds information about a button, where:
// Label string : label of the button;
// Action func() APP_STATE : callback func returning next APP_STATE
type Button struct {
	Label  string
	Action func() APP_STATE
}

// mAX_BUTTON_QUEUE defines the max size of the button press queue
const mAX_BUTTON_QUEUE = 8

// pressQueue holds the last mAX_BUTTON_QUEUE IDs of the last pressed buttons
var pressQueue [mAX_BUTTON_QUEUE]int32

// GetMenu returns a new Menu with set buttons and set instance i
func GetMenu(i *Instance) Menu {
	var m Menu

	m.focused = 0

	m.i = i

	m.AddButton("Play")
	m.AddButton("Edit Level")
	m.AddButton("Quit")

	return m
}

// AddButton adds a button to the Menu
func (m *Menu) AddButton(title string) {
	m.buttons = append(m.buttons, title)
}

// HandleInput processes user input in the menu, and returns the new app state
func (m *Menu) HandleInput(in tcell.Key) APP_STATE {
	var appState APP_STATE = APP_MENU

	switch in {
	case tcell.KeyEnter:
		switch m.buttons[m.focused] {
		case "Play":
			appState = APP_RUN
		case "Quit":
			appState = APP_CLOSE
		}
	case tcell.KeyDown:
		m.MoveDown()
	case tcell.KeyUp:
		m.MoveUp()
	default:
		appState = APP_MENU
	}

	return appState
}

// MoveUp increments, and if needed wraps, focused
func (m *Menu) MoveUp() {
	m.focused++

	if int(m.focused) >= len(m.buttons) {
		m.focused = 0
	}
}

// MoveDown decrements, and if needed wraps, focused
func (m *Menu) MoveDown() {
	m.focused--

	if m.focused < 0 {
		m.focused = int32(len(m.buttons) - 1)
	}
}

// Draw draws out the menu
func (m *Menu) Draw(p graphics.Pane) {
	var sz utilities.Vec2i32 = p.ContentSize()

}
