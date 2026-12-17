package SDL

import (
	"mbc/gfx"
	_ "mbc/gfx"
	"mbc/gui"
	mu "mbc/gui/microui"
	"mbc/sdl"

	_ "mbc/dbg"
	"solod.dev/so/c"
)

//so:embed sdl/app.h
var _ string

type AppState struct {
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
	c.Raw(`TracyCZoneN(ctx,"Imgui",1);`)
	gui.Begin()
	{
		if mu.BeginWindowEx(gui.Ctx, "My Window", mu.NewRect(10, 10, 300, 400), 0) != 0 {
			if mu.ButtonEx(gui.Ctx, "My Button", 0, mu.OptAligncenter) != 0 {
				println("Button pressed.")
			}
			mu.EndWindow(gui.Ctx)
		}
	}
	gui.End()
	c.Raw("TracyCZoneEnd(ctx);")

	gfx.EndDrawing()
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

	gfx.HandleEvents(e)
	gui.HandleEvents(e)

	return sdl.APP_CONTINUE
}

func AppQuit(appState any, result sdl.AppResult) {

}
