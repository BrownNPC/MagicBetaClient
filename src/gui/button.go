package gui

import (
	"mbc/asset"
	"mbc/gfx"
	mu "mbc/gui/microui"

	"solod.dev/so/c"
)

func Button(Label string, opt c.Int) c.Int {
	var res, kf c.Int
	id := mu.GetId(Ctx, []byte(Label), c.Int(len(Label)))

	r := mu.LayoutNext(Ctx)
	mu.UpdateControl(Ctx, id, r, opt)
	kf = mu.KbControl(Ctx, id, opt)
	/* handle click */
	if Ctx.MousePressed == mu.MouseLeft && Ctx.Focus == id {
		res |= mu.ResSubmit
	}
	/* handle keyboard */
	if kf != 0 && (Ctx.KeyPressed&(mu.KeyReturn|mu.KeySpace)) != 0 {
		Ctx.KeyPressed &= ^(mu.KeyReturn | mu.KeySpace)
		res |= mu.ResSubmit
	}
	/* draw */
	var state int32 = 1
	if opt&mu.OptNointeract != 0 {
		state = 0
	} else if Ctx.Focus == id || kf != 0 {
		state = 2
	}

	// baseline of /gui/gui.png
	baseline := gfx.Rectangle{W: 256, H: 256}
	texScale := asset.ScaleForTexture(asset.Gui_gui, baseline)

	// draw button in two halves.
	src := gfx.NewRectangle(0, 46+state*20, 100, 20).
		Scale(texScale)
	dst := r.Gfx()
	dst.W /= 2 // half width

	mu.DrawImage(Ctx,
		mu.NewRectGfx(src),
		mu.NewRectGfx(dst),
		asset.Gui_gui, mu.NewColorGfx(gfx.White), 0)

	return res
}
