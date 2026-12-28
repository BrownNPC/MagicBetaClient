package gui

import (
	"mbc/gfx"
	mu "mbc/gui/microui"
	"mbc/sound"

	"solod.dev/so/c"
)

// A Minecraft style scrolling list, built on a microui panel. The panel does
// the clipping, scrolling, scrollbar dragging and keyboard auto-scrolling.
//
//	BeginScrollList("name", rect)
//	for i := range n {
//		if ScrollListEntry(c.Int(i), title, detail, i == selected) { ... }
//	}
//	EndScrollList()

const (
	scrollListEntryHeight c.Int = 24
	scrollListMargin      c.Int = 4 // empty space above and below the entries
	scrollbarWidth        c.Int = 6
	scrollbarMinThumb     c.Int = 16
)

// microui style to restore in EndScrollList
var scrollListPrevStyle mu.Style

// BeginScrollList starts a list filling rect. name must be unique in the window.
// Must be followed by EndScrollList.
func BeginScrollList(name string, rect mu.Rect) {
	scrollListPrevStyle = *Ctx.Style
	Ctx.Style.Padding = 0
	Ctx.Style.Spacing = 0
	Ctx.Style.ScrollbarSize = scrollbarWidth
	Ctx.Style.ThumbSize = scrollbarMinThumb

	// the panel draws its scrollbar through DrawFrame
	prevDrawFrame := Ctx.DrawFrame
	Ctx.DrawFrame = drawScrollbar
	mu.LayoutSetNext(Ctx, rect, 0)
	mu.BeginPanelEx(Ctx, name, mu.OptNoframe)
	Ctx.DrawFrame = prevDrawFrame

	scrollListSpacer()
	scrollListSpacer()
}

// ScrollListEntry adds a two line entry and reports whether it was picked,
// by mouse or keyboard. An empty title shows as a greyed out "[EMPTY]".
// idx keeps entries with the same text apart.
func ScrollListEntry(idx c.Int, title, detail string, selected bool) bool {
	key := idx
	id := mu.GetId(Ctx, &key, 4)

	var width c.Int = -1
	mu.LayoutRow(Ctx, 1, &width, scrollListEntryHeight)
	r := mu.LayoutNext(Ctx)

	// every entry is registered, even scrolled out ones, so that keyboard
	// navigation can reach it
	mu.UpdateControl(Ctx, id, r, 0)
	kf := mu.KbControl(Ctx, id, r, 0)

	picked := Ctx.MousePressed == mu.MouseLeft && Ctx.Focus == id
	if kf != 0 && Ctx.KeyPressed&(mu.KeyReturn|mu.KeySpace) != 0 {
		Ctx.KeyPressed &= ^(mu.KeyReturn | mu.KeySpace)
		picked = true
	}

	box := mu.NewRect(r.X+2, r.Y+1, r.W-4, r.H-2)
	if selected {
		mu.DrawRect(Ctx, box.Add(0, 0, 1, 1), mu.NewColorGfx(textBoxBorder))
		mu.DrawRect(Ctx, box, mu.NewColor(0, 0, 0, 255))
		mu.DrawBox(Ctx, box, mu.NewColor(128, 128, 128, 255))
	}

	titleColor := gfx.White
	if title == "" {
		title = "[EMPTY]"
		titleColor = gfx.DarkGray
	}
	if GetControlState(id) != ControlStateBase {
		titleColor = gfx.Yellow
	}

	mu.PushClipRect(Ctx, mu.NewRect(box.X+1, box.Y+1, box.W-2, box.H-2))
	titleY := box.Y + 3
	if detail == "" {
		titleY = box.Y + 7 // a single line sits in the middle
	}
	drawShadowText(title, mu.Vec2{X: box.X + 3, Y: titleY}, titleColor)
	drawShadowText(detail, mu.Vec2{X: box.X + 3, Y: box.Y + 12}, gfx.Color{R: 150, G: 150, B: 150, A: 255})
	mu.PopClipRect(Ctx)

	mu.DrawFocusRing(Ctx, id, box)

	if picked {
		sound.PlaySound(sound.RandomClick)
	}
	return picked
}

// EndScrollList closes the list opened by BeginScrollList.
func EndScrollList() {
	// scrollListSpacer()
	mu.EndPanel(Ctx)
	*Ctx.Style = scrollListPrevStyle
}

func scrollListSpacer() {
	var width c.Int = -1
	mu.LayoutRow(Ctx, 1, &width, scrollListMargin)
	mu.LayoutNext(Ctx)
}

// drawScrollbar replaces microui's DrawFrame while the panel draws its scrollbar.
func drawScrollbar(ctx *mu.Context, rect mu.Rect, colorid c.Int) {
	switch colorid {
	case mu.ColorScrollbase:
		// mu.DrawRect(ctx, rect, mu.NewColor(95, 95, 99, 255))
		mu.DrawRect(ctx, rect, mu.NewColor(32, 32, 32, 255))
	case mu.ColorScrollthumb:
		// light face with a darker bottom and right edge
		// mu.DrawRect(ctx, rect, mu.NewColor(32, 32, 32, 255))
		mu.DrawRect(ctx, mu.NewRect(rect.X, rect.Y, rect.W-1, rect.H-1), mu.NewColor(95, 95, 99, 255))
	}
}

func drawShadowText(text string, pos mu.Vec2, color gfx.Color) {
	if len(text) == 0 {
		return
	}
	fnt := Ctx.Style.Font.(*gfx.MinecraftFont)
	// the length is passed because text need not be null terminated
	mu.DrawText(Ctx, fnt, text, c.Int(len(text)), pos.Add(1), mu.NewColorGfx(color.Darken()))
	mu.DrawText(Ctx, fnt, text, c.Int(len(text)), pos, mu.NewColorGfx(color))
}
