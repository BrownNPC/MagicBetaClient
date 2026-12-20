package gui

import (
	"mbc/gfx"
	mu "mbc/gui/microui"

	"solod.dev/so/c"
)

func BeginDirtWindow() c.Int {
	flags := mu.OptNotitle | mu.OptNoclose | mu.OptNoresize | mu.OptNointeract
	screen := c.Bitcast[mu.Rect](gfx.Screen)
	container := mu.GetContainer(Ctx, "window.Background")
	if container != nil {
		container.Rect = mu.NewRect(0, 0, c.Int(gfx.Screen.W), c.Int(gfx.Screen.H))
	}
	res := mu.BeginWindowEx(Ctx, "window.Background", screen, c.Int(flags))
	if res == 0 {
		return 0
	}

	tint := gfx.White.Scale(.75)
	mu.DrawImageTiled(Ctx, screen, ImageGuiDirtBackground, 1, c.Bitcast[mu.Color](tint))
	return res
}
