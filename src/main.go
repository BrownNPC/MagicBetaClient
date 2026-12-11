package SDL

import (
	"mbc/sdl"
	"solod.dev/so/c"
	"solod.dev/so/time"
)

//so:embed sdl/app.h
var _ string

type AppState struct {
	lastTime time.Time
}

var state AppState

func AppInit(appState *any, argc c.Int, argv **c.Char) sdl.AppResult {
	if !sdl.Init(sdl.INIT_VIDEO | sdl.INIT_GAMEPAD) {
		sdl.Log("SDL init failed %s", sdl.ErrorMsg())
		return sdl.APP_FAILURE
	}
	window := sdl.CreateWindow("MagicBetaClient", 480, 272,
		sdl.WINDOW_RESIZABLE|
			sdl.WINDOW_HIGH_PIXEL_DENSITY)
	if window == nil {
		sdl.Log("SDL_CreateWindow Failed %s", sdl.ErrorMsg())
		return sdl.APP_FAILURE
	}
	renderer := sdl.CreateRenderer(window, "r")
	if renderer == nil {
		sdl.Log("SDL_CreateRenderer Failed %s", sdl.ErrorMsg())
		return sdl.APP_FAILURE
	}
	return sdl.APP_CONTINUE
}

func AppIterate(appState any) sdl.AppResult {
	return sdl.APP_CONTINUE
}

func AppEvent(appState any, e *sdl.Event) sdl.AppResult {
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
