package gui

import (
	"mbc/asset"
	"mbc/gfx"
	mu "mbc/gui/microui"

	"solod.dev/so/c"
)

type ControlState int

const (
	// Control is in its base state
	ControlStateBase ControlState = iota
	// Control is being hovered over but is not clicked yet
	ControlStateHover
	// Control was interacted with
	ControlStateFocus
)

func get_control_state(id c.UInt) ControlState {
	if Ctx.Focus == id || (Ctx.KbActive != 0 && Ctx.KbFocus == id) {
		return ControlStateFocus
	} else if Ctx.Hover == id {
		return ControlStateHover
	}
	return ControlStateBase
}

func Button(Label string, opt c.Int) c.Int {
	var res, kf c.Int
	id := mu.GetId(Ctx, []byte(Label), c.Int(len(Label)))

	r := mu.LayoutNext(Ctx)
	mu.UpdateControl(Ctx, id, r, opt)
	kf = mu.KbControl(Ctx, id, r, opt)
	/* handle click */
	if Ctx.MousePressed == mu.MouseLeft && Ctx.Focus == id {
		res |= mu.ResSubmit
	}
	/* handle keyboard */
	if kf != 0 && Ctx.KeyPressed&(mu.KeyReturn|mu.KeySpace) != 0 {
		Ctx.KeyPressed &= ^(mu.KeyReturn | mu.KeySpace)
		res |= mu.ResSubmit
	}
	/* draw */

	// these are the button states the minecraft gui texture provides.
	// there is no seperation of hover and focus states.
	const (
		ButtonStateDisabled = iota
		ButtonStateBase
		ButtonStateHovered
	)
	var btnState int32
	switch get_control_state(id) {
	case ControlStateBase:
		btnState = ButtonStateBase
	case ControlStateFocus, ControlStateHover:
		btnState = ButtonStateHovered
	}
	if opt&mu.OptNointeract != 0 {
		btnState = ButtonStateDisabled
	}
	drawButtonBackground(r.Gfx(), btnState)
	textColor := gfx.White
	switch btnState {
	case ButtonStateDisabled:
		textColor = gfx.Gray
	case ButtonStateHovered:
		textColor = gfx.Yellow
	}
	mu.DrawControlTextEx(Ctx, Label, r, mu.NewColorGfx(textColor), opt)
	mu.DrawFocusRing(Ctx, id, r)
	return res
}

// drawButtonBackground draws the button texture into dst without squishing it.
// The left half of dst shows the left end of the texture and the right half
// shows the right end, so both borders keep their proportions.
func drawButtonBackground(dst gfx.Rectangle, btnState int32) {
	// size of one button in /gui/gui.png, assuming a 256x256 baseline
	const (
		texWidth  = 200
		texHeight = 20
		texTop    = 46
	)
	texScale := asset.ScaleForTexture(asset.Gui_gui, gfx.Rectangle{W: 256, H: 256})
	texY := texTop + btnState*texHeight

	left, right := dst, dst
	left.W = dst.W / 2
	right.X += left.W
	right.W = dst.W - left.W // takes the extra pixel on odd widths

	// crop the texture to match the vertical scale, up to half of it per side
	leftTexW := min(left.W*texHeight/dst.H, texWidth/2)
	rightTexW := min(right.W*texHeight/dst.H, texWidth/2)

	leftSrc := gfx.NewRectangle(0, texY, leftTexW, texHeight).Scale(texScale)
	rightSrc := gfx.NewRectangle(texWidth-rightTexW, texY, rightTexW, texHeight).Scale(texScale)

	{
		dst := left
		mu.DrawImage(Ctx, mu.NewRectGfx(leftSrc), mu.NewRectGfx(dst), asset.Gui_gui, mu.NewColorGfx(gfx.White), 0)
	}
	{
		dst := right
		mu.DrawImage(Ctx, mu.NewRectGfx(rightSrc), mu.NewRectGfx(dst), asset.Gui_gui, mu.NewColorGfx(gfx.White), 0)
	}
}
