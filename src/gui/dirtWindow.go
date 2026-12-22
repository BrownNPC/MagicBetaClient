package gui

import (
	"mbc/asset"
	"mbc/gfx"
	mu "mbc/gui/microui"

	"solod.dev/so/c"
)

func BeginDirtWindow() c.Int {
	flags := mu.OptNotitle | mu.OptNoclose | mu.OptNoresize | mu.OptNointeract
	container := mu.GetContainer(Ctx, "gui.Background")

	// scale window to screen size
	screen := mu.NewRectGfx(gfx.Screen)
	if container != nil {
		container.Rect = screen
	}
	// initialize window
	if res := mu.BeginWindowEx(Ctx, "gui.Background", screen, c.Int(flags)); res != 0 {
		tint := gfx.White.Darken()
		src := asset.MeasureSrcRect(
			asset.Gui_background,
			gfx.NewRectangle(0, 0, 16, 16),
			gfx.NewRectangle(0, 0, 16, 16),
		)
		mu.DrawImageTiled(Ctx, mu.NewRectGfx(src), screen, asset.Gui_background, 2, mu.NewColorGfx(tint))
		return res
	}
	return 0
}
