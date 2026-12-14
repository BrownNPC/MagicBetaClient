package gui

import (
	"mbc/gfx"
	mu "mbc/gui/microui"
	"mbc/sdl"

	"solod.dev/so/c"
	"solod.dev/so/mem"
)

var (
	ctx *mu.Context
)
var ButtonMap [256]c.Int

func init_button_map() {
	ButtonMap[sdl.BUTTON_LEFT&0xff] = mu.MouseLeft
	ButtonMap[sdl.BUTTON_RIGHT&0xff] = mu.MouseRight
	ButtonMap[sdl.BUTTON_MIDDLE&0xff] = mu.MouseMiddle
}

var KeyMap [256]c.Int

func init_key_map() {
	KeyMap[sdl.SDLK_LSHIFT&0xff] = mu.KeyShift
	KeyMap[sdl.SDLK_RSHIFT&0xff] = mu.KeyShift
	KeyMap[sdl.SDLK_LCTRL&0xff] = mu.KeyCtrl
	KeyMap[sdl.SDLK_RCTRL&0xff] = mu.KeyCtrl
	KeyMap[sdl.SDLK_LALT&0xff] = mu.KeyAlt
	KeyMap[sdl.SDLK_RALT&0xff] = mu.KeyAlt
	KeyMap[sdl.SDLK_RETURN&0xff] = mu.KeyReturn
	KeyMap[sdl.SDLK_BACKSPACE&0xff] = mu.KeyBackspace
}

var imageUVs = [maxImages]gfx.Rectangle{}

func init_image_uvs() {
	imageUVs[ImageButtonDisabled] = gfx.Rectangle{X: 0, Y: 46, W: 200, H: 20}
	imageUVs[ImageButton] = gfx.Rectangle{X: 0, Y: 46 + 20, W: 200, H: 20}
	imageUVs[ImageButtonFocused] = gfx.Rectangle{X: 0, Y: 46 + 40, W: 200, H: 20}

}

func init() {
	ctx = mem.Alloc[mu.Context](mem.System)

	init_image_uvs()
	init_button_map()
	init_key_map()

	mu.Init(ctx)
	ctx.TextWidth = text_width
	ctx.TextHeight = text_height
}

func HandleEvents(ev *sdl.Event) {
	switch ev.Type {
	case sdl.EVENT_MOUSE_MOTION:
		e := ev.Motion
		mu.InputMousemove(ctx, c.Int(e.X), c.Int(e.Y))
	case sdl.EVENT_MOUSE_BUTTON_DOWN, sdl.EVENT_MOUSE_BUTTON_UP:
		e := ev.Button
		b := ButtonMap[e.Button&0xff]
		if b != 0 {
			if e.Type == sdl.EVENT_MOUSE_BUTTON_UP {
				mu.InputMouseup(ctx, c.Int(e.X), c.Int(e.Y), b)
			}
			if e.Type == sdl.EVENT_MOUSE_BUTTON_DOWN {
				mu.InputMousedown(ctx, c.Int(e.X), c.Int(e.Y), b)
			}
		}
	case sdl.EVENT_KEY_UP, sdl.EVENT_KEY_DOWN:
		e := ev.Key
		k := KeyMap[e.Key&0xff]
		if k != 0 {
			if e.Type == sdl.EVENT_KEY_UP {
				mu.InputKeyup(ctx, k)
			}
			if e.Type == sdl.EVENT_KEY_DOWN {
				mu.InputKeydown(ctx, k)
			}
		}
	}
}
func Render() {
	var cmd *mu.Command
	for mu.NextCommand(ctx, &cmd) != 0 {
		switch cmd.Type {
		case mu.CommandRect:
			gfx.DrawRectangle(
				c.Bitcast[gfx.Rectangle](cmd.Rect.Rect),
				c.Bitcast[gfx.Color](cmd.Rect.Color))
		case mu.CommandClip:
			// MicroUI sends a big ass rectangle to indicate you should close the
			// scissor.
			//
			// this code below is safe because SetScissor is designed with this kind of usage
			// in mind.
			gfx.Device.SetScissor(c.Bitcast[gfx.Rectangle](cmd.Clip.Rect))
		case mu.CommandText:
			txt := cmd.Text
			char := &txt.Str[0]
			str := c.String(char)

			var scale float32 = 1
			gfx.DrawText(gfx.DefaultFont, str,
				gfx.Vector2D{
					X: float32(txt.Pos.X),
					Y: float32(txt.Pos.Y)},
				scale,
				0, // rotation
				c.Bitcast[gfx.Color](txt.Color))
		case mu.CommandIcon:
			// ...
		}
	}
}

const (
	imageInvalid = iota
	ImageButton
	ImageButtonFocused
	ImageButtonDisabled

	maxImages
)

// wrap gfx.Font.TextWidth
func text_width(font any, str *c.ConstChar, len c.Int) c.Int {
	fnt := font.(*gfx.MinecraftFont)
	var s string
	if len == -1 {
		s = c.String(str)
	} else {
		buf := c.Bytes(c.Bitcast[*byte](str), int(len))
		s = string(buf)
	}
	width := gfx.GetTextWidth(*fnt, []rune(s))
	return c.Int(width)
}

// wrap gfx.Font.TextHeight
func text_height(font any) c.Int {
	fnt := font.(*gfx.MinecraftFont)
	return c.Int(gfx.GetTextHeight(*fnt))
}
