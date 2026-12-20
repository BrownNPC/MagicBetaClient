package gui

import (
	"mbc/gfx"
	mu "mbc/gui/microui"
	"mbc/sdl"

	"solod.dev/so/c"
)

func Begin() c.Int {
	mu.Begin(Ctx)

	var w, h c.Int
	sdl.GetWindowSizeInPixels(gfx.Window, &w, &h)
	rootFlags := mu.OptNotitle | mu.OptNoclose | mu.OptNoresize | mu.OptNointeract
	container := mu.GetContainer(Ctx, "RootWindow")
	if container != nil {
		container.Rect = mu.NewRect(0, 0, w, h)
	}

	prev := *Ctx.Style
	Ctx.Style.Colors[mu.ColorWindowbg] = mu.NewColor(0, 0, 0, 0)
	res := mu.BeginWindowEx(Ctx, "RootWindow", mu.NewRect(0, 0, w, h), c.Int(rootFlags))
	*Ctx.Style = prev

	return res
}
