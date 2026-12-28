package gui

import (
	mu "mbc/gui/microui"
)

func ShowModal(name string) { mu.OpenPopup(Ctx, name) }

func BeginModal(name string) bool {
	// the modal draws its own background, so hide microui's
	prev := *Ctx.Style
	Ctx.Style.Colors[mu.ColorWindowbg] = mu.NewColor(0, 0, 0, 0)
	Ctx.Style.Colors[mu.ColorBorder] = mu.NewColor(0, 0, 0, 0)
	res := mu.BeginPopup(Ctx, name)
	*Ctx.Style = prev

	if res != 0 {
		// microui can close a popup and still report it as begun
		if mu.GetCurrentContainer(Ctx).Open == 0 {
			mu.EndPopup(Ctx)
			return false
		}
		Ctx.Popup.Rect = Ctx.Popup.Rect.Anchor(mu.NewRectGfx(UI), 50, 50)
		if modalReady(Ctx.Popup) {
			mu.DrawRect(Ctx, Ctx.Popup.Rect, mu.NewColor(198, 198, 198, 255))
			mu.DrawBox(Ctx, Ctx.Popup.Rect, mu.NewColor(0, 0, 0, 255))
			mu.DrawBox(Ctx, Ctx.Popup.Rect.Expand(-1, -1), mu.NewColor(85, 85, 85, 255))
			mu.DrawBox(Ctx, Ctx.Popup.Rect.Expand(-2, -2), mu.NewColor(85, 85, 85, 255))
		}
		return true
	}
	return false
}

// modalReady reports whether the modal has been laid out at its full size.
// microui needs a frame or two to measure a popup, and draws it tiny until then.
func modalReady(cnt *mu.Container) bool {
	return cnt.ContentSize.X > 0 && cnt.Body.W >= cnt.ContentSize.X
}

// blockBehindModal runs at the start of a frame. While a modal is open nothing
// behind it can be hovered, and a click outside it only closes it.
func blockBehindModal(modal *mu.Container) {
	Ctx.HoverRoot = modal
	r, p := modal.Rect, Ctx.MousePos
	inside := p.X >= r.X && p.X < r.X+r.W && p.Y >= r.Y && p.Y < r.Y+r.H
	ready := modalReady(modal)
	if !ready {
		// this input was meant for whatever was on screen before the modal
		Ctx.KeyPressed &= ^mu.KeyReturn
	}
	if Ctx.MousePressed != 0 && !(ready && inside) {
		if ready {
			modal.Open = 0
		}
		Ctx.MousePressed = 0 // eat the click
	}
}

func EndModal() {
	mu.EndPopup(Ctx)
}
