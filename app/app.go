package app

import (
	"math"
	"terminal_fps/game"
	"terminal_fps/graphics"
	"terminal_fps/utilities"

	"github.com/gdamore/tcell/v3"
)

type APP_STATE int8

// An APP_STATE represents one of the possible states of the application:
// APP_MENU when the user is in the menu
// APP_EDIT when the user is editing the level
// APP_RUN when the user is actively in a game
// APP_WON when the user has just finished a game, and not returned to menu yet
// APP_CLOSE when the user has quit the application
const (
	APP_MENU APP_STATE = iota
	APP_EDIT
	APP_RUN
	APP_WON
	APP_CLOSE
)

type PANES int8

// PANES indexes all the various panes in the app, where:
// PANE_MENU is the menu pane;
// PANE_GAME is the raycasted, game pane;
// PANE_MINIMAP is the minimap small pane;
// PANE_INFO is the extra info pane underneath minimap;
// PANE_TOP_OVERLAY is the announcements' pane, "children" of the game pane
// PANE_TOP_OVERLAY_BIG is the announcement's pane, but bigger
const (
	PANE_MENU PANES = iota
	PANE_GAME
	PANE_MINIMAP
	PANE_INFO
	PANE_TOP_OVERLAY
	PANE_TOP_OVERLAY_BIG
	PANE_COUNT
)

type MENUS int8

// MENUS indexes all the various menus in the app, where:
// MENU_MAIN is the main menu;
// MENU_EDIT is the level editing menu;
const (
	MENU_MAIN MENUS = iota
	MENU_EDIT
	MENU_COUNT
)

// rotSpeed is the amount a player rotates in one press
const rotSpeed float32 = math.Pi * 0.125

// Instance is an instance of the game,
// storing current player, loaded map, app_state, and panes
type Instance struct {
	state APP_STATE

	player    game.Player
	loadedMap game.Map

	panes [PANE_COUNT]graphics.Pane

	menus [MENU_COUNT]Menu

	gameInfo game.GameInfo
}

// Init creates the various panes and sets up the instance
func (i *Instance) Init(c tcell.Screen) {
	i.state = APP_MENU

	i.player = game.NewPlayer(utilities.Vec2f32{1.5, 1.5}, utilities.Vec2f32{1, 0})
	i.loadedMap = game.GetExampleMap()
	i.gameInfo = game.NewGameInfo()

	i.initPanes(c)
	i.initMenus()
}

// initPanes creates the various panes used by the instance
func (i *Instance) initPanes(c tcell.Screen) {
	sx, sy := c.Size()
	sx32, sy32 := int32(sx), int32(sy)

	// note: -1s are to overlap
	var minimapSize utilities.Vec2i32 = utilities.Vec2i32{17, 17}
	var minimapPos utilities.Vec2i32 = utilities.Vec2i32{0, 0}
	var infoPos utilities.Vec2i32 = utilities.Vec2i32{0, minimapSize.Y - 1}
	var infoSize utilities.Vec2i32 = utilities.Vec2i32{minimapSize.X, sy32 - infoPos.Y}
	var gameSize utilities.Vec2i32 = utilities.Vec2i32{sx32 - minimapSize.X + 1, sy32}
	var gamePos utilities.Vec2i32 = utilities.Vec2i32{minimapSize.X - 1, 0}

	i.panes[PANE_MENU] = graphics.NewPane("mazegame",
		utilities.Vec2i32{sx32, sy32},
		utilities.Vec2i32{0, 0},
		c)

	i.panes[PANE_GAME] = graphics.NewPane("game", gameSize, gamePos, c)
	i.panes[PANE_GAME].SetBorders(graphics.CONN_R|graphics.CONN_L|graphics.CONN_D,
		0,
		0,
		0)

	// minimap and info panes should be max 15 wide content size, so 15x15 minimap and 15 x rest info
	i.panes[PANE_MINIMAP] = graphics.NewPane("minimap", minimapSize, minimapPos, c)
	i.panes[PANE_MINIMAP].SetBorders(0,
		graphics.CONN_R|graphics.CONN_L|graphics.CONN_D,
		graphics.CONN_D|graphics.CONN_U|graphics.CONN_L,
		graphics.CONN_D|graphics.CONN_U|graphics.CONN_R)

	i.panes[PANE_INFO] = graphics.NewPane("info", infoSize, infoPos, c)
	i.panes[PANE_INFO].SetBorders(graphics.CONN_R|graphics.CONN_U|graphics.CONN_D,
		graphics.CONN_D|graphics.CONN_U|graphics.CONN_L,
		graphics.CONN_L|graphics.CONN_U|graphics.CONN_R,
		0)

	//big ann. and ann. should take 90% of game width. small takes 5 cols; big takes 15 cols

	var announcementSize = utilities.Vec2i32{int32(0.9 * float32(gameSize.X)), 5}
	var announcementPos = utilities.Vec2i32{gamePos.X + (gameSize.X-announcementSize.X)/2, 2}
	var announcementSizeB = utilities.Vec2i32{announcementSize.X, 15}
	var announcementPosB = announcementPos

	i.panes[PANE_TOP_OVERLAY] = graphics.NewPane("announcement", announcementSize, announcementPos, c)
	i.panes[PANE_TOP_OVERLAY_BIG] = graphics.NewPane("announcement", announcementSizeB, announcementPosB, c)
}

// initMenus creates the various menus used by the instance
func (i *Instance) initMenus() {
	i.menus[MENU_MAIN] = NewMenu(
		&Button{"Play", handlePlay},
		&Button{"Edit level", handleEdit},
		&Button{"Quit", handleQuit})

	i.menus[MENU_EDIT] = NewMenu(
		&Stepper{"Map Size W", &i.gameInfo.MazeSize.X, 7, 1001, 2, nil},
		&Stepper{"Map Size H", &i.gameInfo.MazeSize.Y, 7, 1001, 2, nil},
		&Stepper{"Stones", &i.gameInfo.TotalStones, 1, 1001, 1, nil},
		&Button{"Go Back", handleBack})
}

// ResizePanes renews the size of the various panes used by the instance
func (i *Instance) ResizePanes(c tcell.Screen) {
	sx, sy := c.Size()
	sx32, sy32 := int32(sx), int32(sy)

	// note: -1s are to overlap
	var minimapSize utilities.Vec2i32 = utilities.Vec2i32{17, 17}
	var infoPos utilities.Vec2i32 = utilities.Vec2i32{0, minimapSize.Y - 1}
	var infoSize utilities.Vec2i32 = utilities.Vec2i32{minimapSize.X, sy32 - infoPos.Y}
	var gameSize utilities.Vec2i32 = utilities.Vec2i32{sx32 - minimapSize.X + 1, sy32}
	var gamePos utilities.Vec2i32 = utilities.Vec2i32{minimapSize.X - 1, 0}

	i.panes[PANE_MENU].SetRect(utilities.Vec2i32{sx32, sy32},
		utilities.Vec2i32{0, 0})

	i.panes[PANE_GAME].SetRect(gameSize, gamePos)

	// no minimap resize as fixed size 17x17 ( 15 content size )

	i.panes[PANE_INFO].SetRect(infoSize, infoPos)

	// minimap and info panes should be max 15 wide content size, so 15x15 minimap and 15 x rest info
	// big ann. and ann. should take 90% of game width. small takes 5 cols; big takes 15 cols

	var announcementSize = utilities.Vec2i32{int32(0.9 * float32(gameSize.X)), 5}
	var announcementPos = utilities.Vec2i32{gamePos.X + (gameSize.X-announcementSize.X)/2, 2}
	var announcementSizeB = utilities.Vec2i32{announcementSize.X, 15}
	var announcementPosB = announcementPos

	i.panes[PANE_TOP_OVERLAY].SetRect(announcementSize, announcementPos)
	i.panes[PANE_TOP_OVERLAY_BIG].SetRect(announcementSizeB, announcementPosB)
}

// SetState sets the app state to state
func (i *Instance) SetState(state APP_STATE) {
	i.state = state
}

// SetPlayer sets the player to p
func (i *Instance) SetPlayer(p game.Player) {
	i.player = p
}

// SetMap sets the loaded map to m
func (i *Instance) SetMap(m game.Map) {
	i.loadedMap = m
}

// Run runs one app tick, handling drawing and game state updating
func (i *Instance) Run() {
	switch i.state {
	case APP_MENU:
		i.menus[MENU_MAIN].DrawWidgets(i.panes[PANE_MENU])
	case APP_EDIT:
		i.menus[MENU_EDIT].DrawWidgets(i.panes[PANE_MENU])
	case APP_RUN:
		i.player.Update(&i.loadedMap)
		i.loadedMap.UpdateMinimap(utilities.V2f32toV2i32(i.player.Pos))

		if i.loadedMap.IsEnd(utilities.V2f32toV2i32(i.player.Pos)) {
			i.state = APP_WON
			i.gameInfo.LogEnd()
			return
		}

		if i.gameInfo.FoundStones == i.gameInfo.TotalStones {
			i.state = APP_WON
			i.gameInfo.LogEnd()
			return
		}

		if i.loadedMap.IsStone(utilities.V2f32toV2i32(i.player.Pos)) {
			i.loadedMap.SetTile(utilities.V2f32toV2i32(i.player.Pos), game.AIR_SEEN)
			i.gameInfo.FoundStones++
		}

		graphics.Raycast(i.player, i.loadedMap, i.panes[PANE_GAME])
		graphics.DrawMinimap(i.player, i.loadedMap, i.panes[PANE_MINIMAP])
		graphics.DrawInfo(i.gameInfo, i.panes[PANE_INFO])

		i.panes[PANE_GAME].DrawBorders()
		i.panes[PANE_MINIMAP].DrawBorders()
		i.panes[PANE_INFO].DrawBorders()
	case APP_WON:

		graphics.Raycast(i.player, i.loadedMap, i.panes[PANE_GAME])
		graphics.DrawMinimap(i.player, i.loadedMap, i.panes[PANE_MINIMAP])
		graphics.DrawInfo(i.gameInfo, i.panes[PANE_INFO])

		i.panes[PANE_GAME].DrawBorders()
		i.panes[PANE_MINIMAP].DrawBorders()
		i.panes[PANE_INFO].DrawBorders()

		graphics.DrawWin(i.gameInfo, i.panes[PANE_TOP_OVERLAY_BIG])
		i.panes[PANE_TOP_OVERLAY_BIG].DrawBorders()
	case APP_CLOSE:
		return
	}

}

// HandleInput processes user input based on APP_STATE;
// moving player and or rotating his player direction on APP_RUN,
// or passing down the key event to the menus in APP_MENU or APP_EDIT
func (i *Instance) HandleInput(ev *tcell.EventKey) {
	var in string = ev.Str()

	var newState APP_STATE
	var shouldChange bool

	switch i.state {
	case APP_MENU:
		newState, shouldChange = i.menus[MENU_MAIN].HandleKey(ev)
	case APP_EDIT:
		newState, shouldChange = i.menus[MENU_EDIT].HandleKey(ev)
	case APP_RUN:
		switch in {
		case "w", "W":
			i.player.Press(game.FORWARD)
		case "s", "S":
			i.player.Press(game.BACKWARD)
		case "d", "D":
			i.player.Press(game.RIGHT)
		case "a", "A":
			i.player.Press(game.LEFT)
		case "q", "Q":
			i.player.Dir = i.player.Dir.Rotate(-rotSpeed)
		case "e", "E":
			i.player.Dir = i.player.Dir.Rotate(rotSpeed)
		}
	case APP_WON:
		if ev.Key() == tcell.KeyEnter {
			i.resetInstance()
		}
	default:
	}

	if shouldChange {
		i.state = newState

		if newState == APP_RUN {
			//i.loadedMap = game.GenerateMapL(i.gameInfo.MazeSize)
			i.loadedMap, i.gameInfo.TotalStones = game.GenerateMapS(i.gameInfo.MazeSize, i.gameInfo.TotalStones)

			i.gameInfo.LogStart()
			i.gameInfo.MazeSize = utilities.Vec2i32{i.loadedMap.W, i.loadedMap.H}
		}
	}
}

// resetInstance brings the instance back to initial state, as if no game was played
func (i *Instance) resetInstance() {
	i.state = APP_MENU
	i.loadedMap.Generated = false
	i.gameInfo = game.NewGameInfo()
}

// ShouldQuit returns true if APP_STATE is set to APP_CLOSE
func (i *Instance) ShouldQuit() bool {
	return i.state == APP_CLOSE
}
