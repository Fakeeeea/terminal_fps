package app

import (
	"strconv"
	"terminal_fps/graphics"
	"terminal_fps/utilities"

	"github.com/gdamore/tcell/v3"
)

// Widget is an interface implementing both a
// Text() function, returning the label
// HandleKey(k tcell.Key) function, returning a new app state and if it should change
type Widget interface {
	Text() string
	HandleKey(k tcell.Key) (APP_STATE, bool)
}

// TextElement is an interface implementing a
// Text() function, returning the label
type TextElement interface {
	Text() string
}

// Button holds information about a button, where:
// Label string : label of the button;
// Action func() APP_STATE : callback func returning next APP_STATE
// Button also implements the Widget interface
type Button struct {
	Label  string
	Action func() APP_STATE
}

// Text returns the button's label
func (b *Button) Text() string { return b.Label }

// HandleKey calls the button callback function
func (b *Button) HandleKey(k tcell.Key) (APP_STATE, bool) {

	if k == tcell.KeyEnter {
		return b.Action(), true
	}

	return 0, false
}

// Stepper holds information about a stepper, where:
// Label string : label of the stepper;
// Value *int32 : ptr to the value to edit;
// Min, Max, Step int32 : min allowed value, max allowed value, step
// OnChange func() : optional function to call when a change happens
// Stepper also implements the Widget interface
type Stepper struct {
	Label          string
	Value          *int32
	Min, Max, Step int32
	OnChange       func()
}

// Text returns the button's label
func (s *Stepper) Text() string { return s.Label + "- < " + strconv.Itoa(int(*s.Value)) + " >" }

// HandleKey calls the button callback function
func (s *Stepper) HandleKey(k tcell.Key) (APP_STATE, bool) {

	switch k {
	case tcell.KeyLeft:
		*s.Value = max(s.Min, *s.Value-s.Step)
	case tcell.KeyRight:
		*s.Value = min(s.Max, *s.Value+s.Step)
	default:
		return 0, false
	}
	if s.OnChange != nil {
		s.OnChange()
	}
	return 0, false
}

// Menu holds information about the menu, where:
// widgets []Widget : holds the various page widgets (Interactable)
// focused int32 : holds the currently focused widget
type Menu struct {
	widgets []Widget
	focused int32
}

// NewMenu returns a new menu with the set title and widgets
func NewMenu(w ...Widget) Menu {
	return Menu{w, 0}
}

// HandleKey takes a key event and passes it down to the focused button if
// it's a key different from KeyUp or KeyDown, otherwise it changes the focused widget.
// It returns both a new APP_STATE and if it should change
func (m *Menu) HandleKey(ev *tcell.EventKey) (APP_STATE, bool) {
	var n int32 = int32(len(m.widgets))

	switch ev.Key() {
	case tcell.KeyUp:
		m.focused = (m.focused - 1 + n) % n
		return 0, false
	case tcell.KeyDown:
		m.focused = (m.focused + 1) % n
		return 0, false
	}

	switch ev.Str() {
	case "w", "W":
		m.focused = (m.focused - 1 + n) % n
		return 0, false
	case "s", "S":
		m.focused = (m.focused + 1) % n
		return 0, false
	}

	return m.widgets[m.focused].HandleKey(ev.Key())
}

// DrawWidgets draws the menu page, with its widgets centered
func (m *Menu) DrawWidgets(p graphics.Pane) {
	var sz utilities.Vec2i32 = p.ContentSize()
	var startY int32 = (sz.Y - int32(len(m.widgets))) / 2

	for i := int32(0); i < int32(len(m.widgets)); i++ {
		var style tcell.Style = tcell.StyleDefault
		if i == m.focused {
			style = style.Reverse(true)
		}
		var text string = m.widgets[i].Text()
		var x int32 = (sz.X / 2) - int32(len(m.widgets[i].Text())/2)
		p.Print(x, startY+i, text, style)
	}
}
