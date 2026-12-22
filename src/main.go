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
	gui.Iterate()

	gfx.BeginDrawing()
	gfx.Clear(gfx.White)

	gfx.DrawText(gfx.DefaultFont, "Hello", gfx.V2(100, 100), 2, 0, gfx.Red)
	c.Raw(`TracyCZoneN(ctx,"Imgui",1);`)
	if gui.Begin() != 0 {
		if mu.ButtonEx(gui.Ctx, "Heloo", 0, 0) != 0 {
		}
		if gui.BeginDirtWindow() != 0 {
			lay := []c.Int{50}
			mu.LayoutRow(gui.Ctx, 1, &lay[0], 20)
			gui.Button("Play", 0)
			gui.Button("Connect", mu.OptNointeract)
			gui.Button("Options", 0)
			lay = []c.Int{200}
			mu.LayoutRow(gui.Ctx, 1, &lay[0], 20)
			gui.Button("Play2", 0)
			gui.Button("Connect2", mu.OptNointeract)
			gui.Button("Options2", 0)
			gui.EndWindow()
		}

		gui.End()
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

}
