package SDL

import (
	"mbc/gfx"
	_ "mbc/gfx"
	"mbc/gui"
	"mbc/sdl"

	"solod.dev/so/c"
	"solod.dev/so/time"
)

//so:embed sdl/app.h
var _ string

type AppState struct {
	window   *sdl.Window
	lastTime time.Time
}

var state AppState

func AppInit(appState *any, argc c.Int, argv **c.Char) sdl.AppResult {
	gfx.Init("MagicBetaClient")

	return sdl.APP_CONTINUE
}

func AppIterate(appState any) sdl.AppResult {
	gfx.BeginDrawing()
	gfx.Clear(gfx.White)

	gfx.DrawText(gfx.DefaultFont, "Hello", gfx.V2(100, 100), 2, 0, gfx.Red)

	gui.Render()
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

}
