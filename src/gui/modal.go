package gui

import (
	mu "mbc/gui/microui"
)

func ShowModal(name string) { mu.OpenPopup(Ctx, name) }

func BeginModal(name string) bool {
	if mu.BeginPopup(Ctx, name) != 0 {
		Ctx.Popup.Rect = Ctx.Popup.Rect.Anchor(mu.NewRectGfx(UI), 50, 50)
		mu.DrawRect(Ctx, Ctx.Popup.Rect, mu.NewColor(198, 198, 198, 255))
		mu.DrawBox(Ctx, Ctx.Popup.Rect, mu.NewColor(0, 0, 0, 255))
		mu.DrawBox(Ctx, Ctx.Popup.Rect.Expand(-1, -1), mu.NewColor(85, 85, 85, 255))
		mu.DrawBox(Ctx, Ctx.Popup.Rect.Expand(-2, -2), mu.NewColor(85, 85, 85, 255))
		return true
	}
	return false
}

func EndModal() {
	mu.EndPopup(Ctx)
}
