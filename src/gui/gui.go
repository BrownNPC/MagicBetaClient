package gui

import (
	"mbc/gfx"
	mu "mbc/gui/microui"
	"unsafe"

	"solod.dev/so/c"
)

const MaxAutoScale = 3

var Base = gfx.Rectangle{W: 320, H: 180}

// wrap gfx.Font.TextWidth
func text_width(font any, str *c.ConstChar, len c.Int) c.Int {
	fnt := font.(*gfx.Font)
	var s string
	if len == -1 {
		s = c.String(str)
	} else {
		buf := c.Bytes((*byte)(unsafe.Pointer(str)), int(len))
		s = string(buf)
	}

	width := fnt.TextWidth([]rune(s)) * int(Scale)
	return c.Int(width)
}

// wrap gfx.Font.TextHeight
func text_height(font any) c.Int {
	fnt := font.(*gfx.Font)
	return c.Int(fnt.TextHeight() * int(Scale))
}

var (
	ActivePack gfx.TexturePack
	// 0 = automatic scaling
	Scale float32

	ctx mu.Context
)

func Init() {
	mu.Init(&ctx)
	ctx.TextWidth = text_width
	ctx.TextHeight = text_height
	ctx.Style.Font = ActivePack.Font()
}

// Must be called whenever screen size changes.
func Update(screenW, screenH float32, pack gfx.TexturePack) {
	ActivePack = pack

	var scale int
	sx := screenW / Base.W
	sy := screenH / Base.H

	scale = int(min(sx, sy))

	scale = max(1, scale)
	Scale = min(float32(scale), MaxAutoScale)
}
