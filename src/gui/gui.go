package gui

import (
	"mbc/asset"
	_ "mbc/dbg"
	"mbc/gfx"
	mu "mbc/gui/microui"
	"mbc/sdl"

	"solod.dev/so/c"
	"solod.dev/so/fmt"
	"solod.dev/so/mem"
)

var (
	Ctx   *mu.Context
	Scale c.Int = 1
	Base        = gfx.Rectangle{W: 320, H: 180}
)

const (
	MaxAutoScale = 3
)

func calculateGuiScale(screen gfx.Rectangle) {
	if screen.W <= 0 || screen.H <= 0 {
		return
	}

	var scale int
	sx := screen.W / Base.W
	sy := screen.H / Base.H

	scale = int(min(sx, sy))

	scale = max(1, scale)
	Scale = min(c.Int(scale), MaxAutoScale)
}

const MinLogicalW, MinLogicalH = 480, 270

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
	KeyMap[sdl.SDLK_TAB&0xff] = mu.KeyTab
	KeyMap[sdl.SDLK_SPACE&0xff] = mu.KeySpace
	KeyMap[sdl.SDLK_UP&0xff] = mu.KeyUp
	KeyMap[sdl.SDLK_DOWN&0xff] = mu.KeyDown
	KeyMap[sdl.SDLK_LEFT&0xff] = mu.KeyLeft
	KeyMap[sdl.SDLK_RIGHT&0xff] = mu.KeyRight
}

var textInputStarted bool

func startTextInput(windowID c.UInt) {
	if textInputStarted || windowID == 0 {
		return
	}
	if win := sdl.GetWindowFromID(windowID); win != nil {
		sdl.StartTextInput(win)
		textInputStarted = true
	}
}

var imageUVs = [maxImages]gfx.Rectangle{}

func init_image_uvs() {
	imageUVs[ImageButtonDisabled] = gfx.Rectangle{X: 0, Y: 46, W: 200, H: 20}
	imageUVs[ImageButton] = gfx.Rectangle{X: 0, Y: 46 + 20, W: 200, H: 20}
	imageUVs[ImageButtonFocused] = gfx.Rectangle{X: 0, Y: 46 + 40, W: 200, H: 20}

}

func init() {
	Ctx = mem.Alloc[mu.Context](mem.System)

	init_image_uvs()
	init_button_map()
	init_key_map()

	mu.Init(Ctx)
	Ctx.TextWidth = text_width
	Ctx.TextHeight = text_height
	Ctx.Style.Font = gfx.DefaultFont
}
func Iterate() {
	calculateGuiScale(gfx.Screen)
}

func HandleEvents(ev *sdl.Event) {
	switch ev.Type {
	case sdl.EVENT_MOUSE_MOTION:
		e := ev.Motion
		mu.InputMousemove(Ctx,
			c.Int(e.X)/Scale,
			c.Int(e.Y)/Scale)
	case sdl.EVENT_MOUSE_BUTTON_DOWN, sdl.EVENT_MOUSE_BUTTON_UP:
		e := ev.Button
		b := ButtonMap[e.Button&0xff]
		x, y := c.Int(e.X)/Scale, c.Int(e.Y)/Scale
		if b != 0 {
			if e.Type == sdl.EVENT_MOUSE_BUTTON_UP {
				mu.InputMouseup(Ctx, x, y, b)
			}
			if e.Type == sdl.EVENT_MOUSE_BUTTON_DOWN {
				mu.InputMousedown(Ctx, x, y, b)
			}
		}
	case sdl.EVENT_KEY_UP, sdl.EVENT_KEY_DOWN:
		e := ev.Key
		startTextInput(e.WindowID)
		k := KeyMap[e.Key&0xff]
		if k != 0 {
			if e.Type == sdl.EVENT_KEY_UP {
				mu.InputKeyup(Ctx, k)
			}
			if e.Type == sdl.EVENT_KEY_DOWN {
				mu.InputKeydown(Ctx, k)
			}
		}
	case sdl.EVENT_TEXT_INPUT:
		text := c.String(ev.Text.Text)
		if len(text) < len(Ctx.InputText) { /* mu_input_text has a fixed-size buffer */
			mu.InputText(Ctx, text)
		}
	}
}
func Begin() c.Int {
	mu.Begin(Ctx)

	rootFlags := mu.OptNotitle | mu.OptNoclose | mu.OptNoresize | mu.OptNointeract
	container := mu.GetContainer(Ctx, "RootWindow")
	if container != nil {
		container.Rect = mu.NewRect(0, 0, c.Int(gfx.Screen.W), c.Int(gfx.Screen.H))
	}

	prev := *Ctx.Style
	Ctx.Style.Colors[mu.ColorWindowbg] = mu.NewColor(0, 0, 0, 0)
	res := mu.BeginWindowEx(Ctx, "RootWindow", mu.NewRect(0, 0, c.Int(gfx.Screen.W), c.Int(gfx.Screen.H)), c.Int(rootFlags))
	*Ctx.Style = prev

	return res
}
func EndWindow() { mu.EndWindow(Ctx) }

// End renders the GUI onto the screen using gfx library.
func End() {
	mu.EndWindow(Ctx) // close root window
	mu.End(Ctx)
	render()
}

func render() {
	c.Raw(`TracyCZoneN(ctx,"gui.render",1);`)
	defer c.Raw(`TracyCZoneEnd(ctx);`)
	var cmd *mu.Command
	for mu.NextCommand(Ctx, &cmd) != 0 {
		switch cmd.Base.Type {
		case mu.CommandRect:
			gfx.DrawRectangle(
				c.Bitcast[gfx.Rectangle](cmd.Rect.Rect.Scale(Scale)),
				c.Bitcast[gfx.Color](cmd.Rect.Color))
		case mu.CommandClip:
			// MicroUI sends a big ass rectangle to indicate you should close the
			// scissor.
			//
			// this code below is safe because SetScissor is designed with this kind of usage
			// in mind.
			gfx.Device.SetScissor(c.Bitcast[gfx.Rectangle](cmd.Clip.Rect.Scale(Scale)))
		case mu.CommandText:
			txt := &cmd.Text
			var str string
			char := &txt.Str[0]
			str = c.String(char)

			gfx.DrawText(gfx.DefaultFont, str,
				gfx.Vector2D{
					X: float32(txt.Pos.X * Scale),
					Y: float32(txt.Pos.Y * Scale)},
				float32(Scale),
				0, // rotation
				c.Bitcast[gfx.Color](txt.Color))
		case mu.CommandIcon:
			// ...
		case mu.CommandImageTiled:
			rect := cmd.Tiles.Rect
			dest := gfx.NewRectangle(rect.X, rect.Y, rect.W, rect.H)
			gfx.DrawTextureTiled(
				asset.GetTexture(asset.Gui_background),
				dest,
				int32(cmd.Tiles.TileScale*Scale),
				c.Bitcast[gfx.Color](cmd.Tiles.Tint),
			)
			var buf [1024]byte
			txt := fmt.Sprintf(buf[:], "%d,%d,%d,%d", dest.X, dest.Y, dest.W, dest.H)
			gfx.DrawText(gfx.DefaultFont, txt, gfx.Vector2D{}, 2, 0, gfx.Yellow)
		}
	}
}

const (
	imageInvalid = iota
	ImageButton
	ImageButtonFocused
	ImageButtonDisabled

	// DirtBackground
	ImageGuiDirtBackground
	maxImages
)

// wrap gfx.Font.TextWidth
func text_width(font any, str *c.ConstChar, len c.Int) c.Int {
	c.Raw(`TracyCZoneN(ctx,"gui.text_width",1);`)
	defer c.Raw(`TracyCZoneEnd(ctx);`)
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
