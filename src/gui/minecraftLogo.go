package gui

import (
	"mbc/asset"
	"mbc/gfx"
	mu "mbc/gui/microui"
	"mbc/sdl"

	"solod.dev/so/c"
)

func MinecraftLogo(Splash string) {
	parent := mu.GetCurrentContainer(Ctx).Body
	logo := mu.Rect{W: 150 + 120, H: 45}
	mu.LayoutSetNext(Ctx,
		logo.Anchor(parent, 50, 10),
		1,
	)
	r := mu.LayoutNext(Ctx)

	mu.DrawRect(Ctx, r, mu.NewColorGfx(gfx.Red))

	as := asset.ScaleForTexture(asset.Title_mclogo, gfx.Rectangle{W: 256, H: 256})
	dst1 := mu.Rect{W: 150, H: 45}.Anchor(r, 0, 0)
	src1 := gfx.Rectangle{W: 155, H: 45}.Scale(as)
	src2 := gfx.Rectangle{Y: 45, W: 120, H: 45}.Scale(as)
	dst2 := mu.Rect{W: 120, H: 45}.Anchor(r, 100, 0)
	_ = src2

	mu.DrawImage(Ctx, mu.NewRectGfx(src1), dst1, asset.Title_mclogo, mu.NewColorGfx(gfx.White), 0)
	mu.DrawImage(Ctx, mu.NewRectGfx(src2), dst2, asset.Title_mclogo, mu.NewColorGfx(gfx.White), 0)

	textBox := gfx.GetTextSize(*Ctx.Style.Font.(*gfx.MinecraftFont), []rune(Splash))

	t := float32(sdl.GetTicks()%1000) / 1000
	wave := sdl.Sinf(t*gfx.Tau) * .1
	textBox = textBox.Anchor(r.Gfx(), 85, 80)
	txtScale := 1.5- sdl.Fabsf(wave) + .5

	center := gfx.Rectangle{}.Anchor(r.Gfx(), 80, 75)
	mu.DrawTextOverlay(Ctx, Ctx.Style.Font,
		mu.NewRectGfx(center).Position().Add(2),
		Splash, c.Int(len(Splash)),
		mu.NewVec2(c.Int(textBox.W)/2, c.Int(textBox.H)/2),
		-20.0/360,
		txtScale,
		mu.NewColorGfx(gfx.Yellow.Darken()))
	mu.DrawTextOverlay(Ctx, Ctx.Style.Font,
		mu.NewRectGfx(center).Position(),
		Splash, c.Int(len(Splash)),
		mu.NewVec2(c.Int(textBox.W)/2, c.Int(textBox.H)/2),
		-20.0/360,
		txtScale,
		mu.NewColorGfx(gfx.Yellow))
}
