package SDL

import (
	"mbc/gfx"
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
	if !sdl.Init(sdl.INIT_VIDEO | sdl.INIT_GAMEPAD) {
		sdl.Log("SDL init failed %s", sdl.GetErrorMsg())
		return sdl.APP_FAILURE
	}
	window := sdl.CreateWindow("MagicBetaClient", 480, 272,
		sdl.WINDOW_RESIZABLE|
			sdl.WINDOW_HIGH_PIXEL_DENSITY)
	if window == nil {
		sdl.Log("SDL_CreateWindow Failed %s", sdl.GetErrorMsg())
		return sdl.APP_FAILURE
	}
	state.window = window
	var gapi gfx.GraphicsAPI = nil
	_ = gapi

	return sdl.APP_CONTINUE
}

func AppIterate(appState any) sdl.AppResult {
	surface := sdl.GetWindowSurface(state.window)
	sdl.FillSurfaceRect(surface, nil, sdl.MapSurfaceRGB(surface, 40, 40, 45))
	sdl.UpdateWindowSurface(state.window)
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
