package gui

import (
	mu "mbc/gui/microui"
)

func ShowModal(name string) { mu.OpenPopup(Ctx, name) }

func BeginModal(name string) bool {
	if mu.BeginPopup(Ctx, name) != 0 {
		// microui can close a popup and still report it as begun
		if mu.GetCurrentContainer(Ctx).Open == 0 {
			mu.EndPopup(Ctx)
			return false
		}
		Ctx.Popup.Rect = Ctx.Popup.Rect.Anchor(mu.NewRectGfx(UI), 50, 50)
		mu.DrawRect(Ctx, Ctx.Popup.Rect, mu.NewColor(198, 198, 198, 255))
		mu.DrawBox(Ctx, Ctx.Popup.Rect, mu.NewColor(0, 0, 0, 255))
		mu.DrawBox(Ctx, Ctx.Popup.Rect.Expand(-1, -1), mu.NewColor(85, 85, 85, 255))
		mu.DrawBox(Ctx, Ctx.Popup.Rect.Expand(-2, -2), mu.NewColor(85, 85, 85, 255))
		return true
	}
	return false
}

// blockBehindModal runs at the start of a frame. While a modal is open nothing
// behind it can be hovered, and a click outside it only closes it.
func blockBehindModal(modal *mu.Container) {
	Ctx.HoverRoot = modal
	r, p := modal.Rect, Ctx.MousePos
	inside := p.X >= r.X && p.X < r.X+r.W && p.Y >= r.Y && p.Y < r.Y+r.H
	if Ctx.MousePressed != 0 && !inside {
		modal.Open = 0
		Ctx.MousePressed = 0 // eat the click
	}
}

func EndModal() {
	mu.EndPopup(Ctx)
}
