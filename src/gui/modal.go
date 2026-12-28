package gui

import (
	mu "mbc/gui/microui"
)

func ShowModal(name string) { mu.OpenPopup(Ctx, name) }

func BeginModal(name string) bool {
	if mu.BeginPopup(Ctx, name) != 0 {
		Ctx.Popup.Rect = Ctx.Popup.Rect.Anchor(mu.NewRectGfx(UI), 50, 50)
		return true
	}
	return false
}

func EndModal() { mu.EndPopup(Ctx) }

