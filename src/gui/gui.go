package gui

import (
	"mbc/gfx"
	"mbc/gfx/assets"
	mu "mbc/gui/microui"
	"mbc/sdl"
	"unsafe"

	"solod.dev/so/c"
)

const MaxAutoScale = 3

var Base = gfx.Rectangle{W: 320, H: 180}

var (
	ActivePack gfx.TexturePack
	Scale      float32

	ctx mu.Context
)

func init() {
	init_image_uvs()
	init_button_map()
	init_key_map()

	mu.Init(&ctx)
	ctx.TextWidth = text_width
	ctx.TextHeight = text_height
}

var ButtonMap [256]c.Int

func init_button_map() {
	ButtonMap[sdl.BUTTON_LEFT&0xff] = mu.MouseLeft
	ButtonMap[sdl.BUTTON_RIGHT&0xff] = mu.MouseRight
	ButtonMap[sdl.BUTTON_MIDDLE&0xff] = mu.MouseMiddle
}

var KeyMap [256]c.Int

func init_key_map() {
	KeyMap[sdl.KeyLSHIFT&0xff] = mu.KeySHIFT
	KeyMap[sdl.KeyRSHIFT&0xff] = mu.KeySHIFT
	KeyMap[sdl.KeyLCTRL&0xff] = mu.KeyCTRL
	KeyMap[sdl.KeyRCTRL&0xff] = mu.KeyCTRL
	KeyMap[sdl.KeyLALT&0xff] = mu.KeyALT
	KeyMap[sdl.KeyRALT&0xff] = mu.KeyALT
	KeyMap[sdl.KeyRETURN&0xff] = mu.KeyRETURN
	KeyMap[sdl.KeyBACKSPACE&0xff] = mu.KeyBACKSPACE
}

func HandleEvent(ev *sdl.Event) {
	switch ev.Type() {
	case sdl.EVENT_MOUSE_MOTION:
		e := ev.MouseMotion()
		mu.InputMousemove(&ctx, c.Int(e.X), c.Int(e.Y))
	case sdl.EVENT_MOUSE_BUTTON_DOWN, sdl.EVENT_MOUSE_BUTTON_UP:
		e := ev.MouseButton()
		b := ButtonMap[e.Button&0xff]
		if b == 0 {
			return
		}
		if e.Type == sdl.EVENT_MOUSE_BUTTON_UP {
			mu.InputMouseup(&ctx, c.Int(e.X), c.Int(e.Y), b)
		}
		if e.Type == sdl.EVENT_MOUSE_BUTTON_DOWN {
			mu.InputMousedown(&ctx, c.Int(e.X), c.Int(e.Y), b)
		}
	case sdl.EVENT_KEY_UP, sdl.EVENT_KEY_DOWN:
		e := ev.Keyboard()
		k := KeyMap[e.Key&0xff]
		if k == 0 {
			return
		}
		if e.Type == sdl.EVENT_KEY_UP {
			mu.InputKeyup(&ctx, k)
		}
		if e.Type == sdl.EVENT_KEY_DOWN {
			mu.InputKeydown(&ctx, k)
		}
	}
}

// Must be called whenever screen size changes.
func Update(screen gfx.Rectangle, pack gfx.TexturePack) {
	ActivePack = pack
	ctx.Style.Font = ActivePack.Font()

	var scale int
	sx := screen.W / Base.W
	sy := screen.H / Base.H

	scale = int(min(sx, sy))

	scale = max(1, scale)
	Scale = min(float32(scale), MaxAutoScale)
}
func Render() {
	var cmd *mu.Command
	for mu.NextCommand(&ctx, &cmd) != 0 {
		switch cmd.Type {
		case mu.CommandImage:
			GuiTexture := ActivePack.GetTexture(assets.Gui_gui)
			as := float32(GuiTexture.Width) / 256 // atlas scale
			src := imageUVs[cmd.Image.Id].Scale(as)

			r := cmd.Image.Rect
			dst := gfx.NewRectangle(float32(r.X), float32(r.Y), float32(r.W), float32(r.H)).
				Scale(Scale)

		}
	}
}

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

	width := fnt.TextWidth([]rune(s))
	return c.Int(width)
}

// wrap gfx.Font.TextHeight
func text_height(font any) c.Int {
	fnt := font.(*gfx.Font)
	return c.Int(fnt.TextHeight() * int(Scale))
}

var imageUVs = [maxImages]gfx.Rectangle{}

func init_image_uvs() {
	imageUVs[ImageButtonDisabled] = gfx.Rectangle{X: 0, Y: 46, W: 200, H: 20}
	imageUVs[ImageButton] = gfx.Rectangle{X: 0, Y: 46 + 20, W: 200, H: 20}
	imageUVs[ImageButtonFocused] = gfx.Rectangle{X: 0, Y: 46 + 40, W: 200, H: 20}

}

const (
	imageInvalid = iota
	ImageButton
	ImageButtonFocused
	ImageButtonDisabled

	maxImages
)
