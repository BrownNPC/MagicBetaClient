package gui

import (
	"mbc/gfx"
	mu "mbc/gui/microui"

	"solod.dev/so/c"
)

func BeginDirtWindow() c.Int {
	flags := mu.OptNotitle | mu.OptNoclose | mu.OptNoresize | mu.OptNointeract
	res := mu.BeginWindowEx(Ctx, "window.Background", c.Bitcast[mu.Rect](gfx.Screen), c.Int(flags))
	if res == 0 {
		return 0
	}

	mu.DrawImage(Ctx)
}
