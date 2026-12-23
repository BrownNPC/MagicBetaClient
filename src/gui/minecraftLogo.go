package gui

import (
	"mbc/gfx"
	mu "mbc/gui/microui"
)

func MinecraftLogo(Splash string) {
	body := mu.GetCurrentContainer(Ctx).Body
	logo := mu.Rect{W: 150 + 120, H: 45}
	mu.LayoutSetNext(Ctx,
		logo.Anchor(body, 50, 10),
		1,
	)
	r := mu.LayoutNext(Ctx)
	
	mu.DrawRect(Ctx, r, mu.NewColorGfx(gfx.Red))
}
