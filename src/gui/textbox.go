package gui

import (
	"mbc/gfx"
	mu "mbc/gui/microui"
	"mbc/sdl"

	"solod.dev/so/c"
)

// colors of the text field in Minecraft Beta
var (
	textBoxBorder = gfx.Color{R: 160, G: 160, B: 160, A: 255}
	textBoxText   = gfx.Color{R: 224, G: 224, B: 224, A: 255}
)

// the cursor is shown for this long, then hidden for as long (6 game ticks)
const cursorBlinkMs = 300

// Label draws a gray heading, as found above Minecraft's text fields.
func Label(text string) {
	r := mu.LayoutNext(Ctx)
	drawShadowText(text, mu.Vec2{X: r.X, Y: r.Y + (r.H-8)/2}, textBoxText)
}

// TextBox draws a Minecraft text field editing the null terminated string in
// buf. cursor is kept between frames by the caller.
// The result is the same as mu.TextboxEx.
func TextBox(buf []byte, cursor *c.Int) c.Int {
	// the buffer's address tells textboxes apart
	ptr := &buf[0]
	id := mu.GetId(Ctx, &ptr, c.Int(c.Sizeof[*byte]()))
	r := mu.LayoutNext(Ctx)
	str := c.Bitcast[*c.Char](ptr)
	res := mu.TextboxUpdate(Ctx, str, c.Int(len(buf)), cursor, id, r, 0)

	inner := mu.NewRect(r.X+1, r.Y+1, r.W-2, r.H-2)
	mu.DrawRect(Ctx, r, mu.NewColorGfx(textBoxBorder))
	mu.DrawRect(Ctx, r.Add(1, 1,0,0), mu.NewColorGfx(textBoxBorder))
	mu.DrawRect(Ctx, inner, mu.NewColor(0, 0, 0, 255))

	text := c.String(str)
	editing := Ctx.Focus == id
	pos := mu.Vec2{X: r.X + 4, Y: r.Y + (r.H-8)/2}

	// while editing, long text slides left to keep the cursor in view
	var cursorX c.Int
	if editing {
		fnt := Ctx.Style.Font.(*gfx.MinecraftFont)
		cursorX = c.Int(gfx.GetTextWidth(*fnt, []rune(text[:*cursor])))
		const cursorWidth = 6 // width of '_'
		pos.X -= max(0, cursorX-(r.W-8-cursorWidth))
	}

	mu.PushClipRect(Ctx, inner)
	drawShadowText(text, pos, textBoxText)
	if editing && (sdl.GetTicks()/cursorBlinkMs)%2 == 0 {
		at := mu.Vec2{X: pos.X + cursorX, Y: pos.Y}
		if int(*cursor) == len(text) {
			drawShadowText("_", at, textBoxText)
		} else {
			// a bar, so that it does not cover the next letter
			mu.DrawRect(Ctx, mu.NewRect(at.X-1, at.Y-1, 1, 10), mu.NewColorGfx(textBoxText))
		}
	}
	mu.PopClipRect(Ctx)

	mu.DrawFocusRing(Ctx, id, r)
	return res
}
