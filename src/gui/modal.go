package gui

import (
	mu "mbc/gui/microui"

	"solod.dev/so/c"
)

// BeginModal draws a w x h box in the middle of the screen and blocks
// everything behind it. The caller decides when it is shown.
// If it returns true, call EndModal.
func BeginModal(title string, w, h c.Int) bool {
	screen := mu.NewRectGfx(UI)
	cnt := mu.GetContainer(Ctx, title)
	cnt.Rect = screen
	cnt.Open = 1 // microui closes popups on Escape; here the caller decides
	mu.BringToFront(Ctx, cnt)

	// a screen sized window dims the background and catches the mouse
	prev := *Ctx.Style
	Ctx.Style.Colors[mu.ColorWindowbg] = mu.NewColor(0, 0, 0, 160)
	flags := mu.OptNotitle | mu.OptNoresize | mu.OptNoscroll
	res := mu.BeginWindowEx(Ctx, title, screen, c.Int(flags))
	*Ctx.Style = prev
	if res == 0 {
		return false
	}
	Ctx.Popup = cnt // keeps keyboard navigation inside the modal

	box := mu.Rect{W: w, H: h}.Anchor2(UI, 50, 50)
	mu.DrawRect(Ctx, box, Ctx.Style.Colors[mu.ColorWindowbg])
	mu.LayoutSetNext(Ctx, mu.NewRect(box.X+8, box.Y+8, box.W-16, box.H-16), 0)
	mu.LayoutBeginColumn(Ctx)

	var width c.Int = -1
	mu.LayoutRow(Ctx, 1, &width, 12)
	mu.DrawControlText(Ctx, title, mu.LayoutNext(Ctx), mu.ColorText, mu.OptAligncenter)
	return true
}

func EndModal() {
	mu.LayoutEndColumn(Ctx)
	mu.EndWindow(Ctx)
}
