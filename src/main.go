package SDL

import (
	"mbc/asset"
	"mbc/gfx"
	_ "mbc/gfx"
	"mbc/gui"
	"mbc/sdl"

	_ "mbc/dbg"
	"solod.dev/so/c"
	"solod.dev/so/mem"
	"solod.dev/so/net"
)

//so:embed sdl/app.h
var _ string

type AppState struct {
	ShouldQuit bool

	SplashText string

	Screen int

	conn            net.TCPConn
	ConnectionError error
	Game            Game

	serverlist ServerListData
	editor     ServerEditor
	config     ConfigData
}

const (
	SCREEN_MAINMENU = iota
	SCREEN_OPTIONS
	SCREEN_SERVERLIST
	SCREEN_INGAME
)

var state AppState

func AppInit(appState *any, argc c.Int, argv **c.Char) sdl.AppResult {
	gfx.Init("MagicBetaClient")
	state.SplashText = asset.LoadRandomSplashText(mem.System)
	userStorage := sdl.OpenUserStorage("BrownNPC", "MagicBetaClient", 0)
	state.serverlist.init(userStorage)
	state.config.init(userStorage)

	return sdl.APP_CONTINUE
}

func AppIterate(appState any) sdl.AppResult {
	if state.ShouldQuit {
		return sdl.APP_SUCCESS
	}

	gui.Iterate()

	gfx.BeginDrawing()
	gfx.Clear(gfx.White)

	c.Raw(`TracyCZoneN(ctx,"Imgui",1);`)
	switch state.Screen {
	case SCREEN_MAINMENU:
		state.MainMenu()
	case SCREEN_OPTIONS:
		state.OptionsMenu()
	case SCREEN_SERVERLIST:
		state.ServerListMenu()
	case SCREEN_INGAME:
		state.Game.UpdateAndRender()
	}
	c.Raw("TracyCZoneEnd(ctx);")

	gfx.EndDrawing()
	return sdl.APP_CONTINUE
}

func AppEvent(appState any, e *sdl.Event) sdl.AppResult {
	gfx.HandleEvents(e)
	gui.HandleEvents(e)
	switch e.Type {
	case sdl.EVENT_QUIT:
		return sdl.APP_SUCCESS

	case sdl.EVENT_GAMEPAD_ADDED:
		added := e.Gdevice
		sdl.OpenGamepad(added.Which)
		return sdl.APP_CONTINUE
	}

	return sdl.APP_CONTINUE
}

func AppQuit(appState any, result sdl.AppResult) {
	gfx.CloseWindow()
}
