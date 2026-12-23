package gui

import (
	"mbc/asset"
	"mbc/gfx"
	mu "mbc/gui/microui"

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
	textBox = textBox.Anchor(r.Gfx(), 85, 80)

	mu.DrawTextOverlay(Ctx, Ctx.Style.Font,
		mu.NewRectGfx(textBox).Position(),
		Splash, c.Int(len(Splash)),
		-20, //rotation
		mu.NewColorGfx(gfx.Yellow))
}
