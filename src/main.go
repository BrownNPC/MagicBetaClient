package SDL

import (
	"mbc/asset"
	"mbc/gfx"
	_ "mbc/gfx"
	"mbc/gui"
	mu "mbc/gui/microui"
	"mbc/sdl"
	"mbc/sound"

	_ "mbc/dbg"

	"solod.dev/so/c"
	"solod.dev/so/mem"
)

//so:embed sdl/app.h
var _ string

type AppState struct {
	SplashText string
}

var state AppState

func AppInit(appState *any, argc c.Int, argv **c.Char) sdl.AppResult {
	gfx.Init("MagicBetaClient")
	state.SplashText = asset.LoadRandomSplashText(mem.System)

	return sdl.APP_CONTINUE
}

func AppIterate(appState any) sdl.AppResult {
	gui.Iterate()
	_ = sound.SoundID(1)

	gfx.BeginDrawing()
	gfx.Clear(gfx.White)

	c.Raw(`TracyCZoneN(ctx,"Imgui",1);`)
	if gui.Begin() != 0 {
		if gui.BeginDirtWindow() != 0 {
			gui.MinecraftLogo(state.SplashText)

			menu := mu.Rect{W: 200,
				// H: 3 buttons * 20px + 2 gaps of 4px
				H: (3*20 + 2*4)}.
				Anchor2(gui.UI, 50, 55)

			mu.LayoutSetNext(gui.Ctx, menu, 0)
			mu.LayoutBeginColumn(gui.Ctx)
			var width c.Int = -1
			mu.LayoutRow(gui.Ctx, 1, &width, 20)

			if gui.Button("Join Server", 0) {
				println("joiin")
			}
			gui.Button("Options", mu.OptNointeract)
			if gui.Button("Quit", 0) {
				println("quit")
			}
			mu.LayoutEndColumn(gui.Ctx)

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
