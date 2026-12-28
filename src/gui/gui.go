package gui

import (
	"mbc/asset"
	_ "mbc/dbg"
	"mbc/gfx"
	mu "mbc/gui/microui"
	"mbc/sdl"
	"mbc/sound"

	"solod.dev/so/c"
)

var (
	Ctx   *mu.Context = new(mu.Context)
	Scale int32       = 1
	// Base virtual resolution
	Base               = gfx.Rectangle{W: 320, H: 240}
	UI   gfx.Rectangle // actual canvas in UI units
)

func calculateGuiScale(screen gfx.Rectangle) {
	if screen.W <= 0 || screen.H <= 0 {
		return
	}
	Scale = max(1, min(screen.W/Base.W, screen.H/Base.H))
	// round up so the canvas always covers the whole screen
	UI = gfx.Rectangle{
		W: (screen.W + Scale - 1) / Scale,
		H: (screen.H + Scale - 1) / Scale,
	}
}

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
	KeyMap[sdl.SDLK_ESCAPE&0xff] = mu.KeyEscape
}

// UI units scrolled per mouse wheel notch
const wheelStep = 24

var scrollRemainder float32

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

func init() {

	init_button_map()
	init_key_map()

	mu.Init(Ctx)
	Ctx.TextWidth = text_width
	Ctx.TextHeight = text_height
	Ctx.Style.Font = gfx.DefaultFont
	Ctx.Style.Colors[mu.ColorFocusring] = mu.NewColor(128, 128, 255, 255)
}
func Iterate() {
	calculateGuiScale(gfx.Screen)
}

func HandleEvents(ev *sdl.Event) {
	switch ev.Type {
	case sdl.EVENT_MOUSE_MOTION:
		e := ev.Motion
		mu.InputMousemove(Ctx,
			c.Int(e.X)/c.Int(Scale),
			c.Int(e.Y)/c.Int(Scale))
	case sdl.EVENT_MOUSE_BUTTON_DOWN, sdl.EVENT_MOUSE_BUTTON_UP:
		e := ev.Button
		startTextInput(e.WindowID)
		b := ButtonMap[e.Button&0xff]
		x, y := c.Int(e.X)/c.Int(Scale), c.Int(e.Y)/c.Int(Scale)
		if b != 0 {
			if e.Type == sdl.EVENT_MOUSE_BUTTON_UP {
				mu.InputMouseup(Ctx, x, y, b)
			}
			if e.Type == sdl.EVENT_MOUSE_BUTTON_DOWN {
				mu.InputMousedown(Ctx, x, y, b)
			}
		}
	case sdl.EVENT_MOUSE_WHEEL:
		// keep the fraction, touchpads send steps smaller than one notch
		scrollRemainder -= ev.Wheel.Y * wheelStep
		pixels := c.Int(scrollRemainder)
		scrollRemainder -= float32(pixels)
		mu.InputScroll(Ctx, 0, pixels)
	case sdl.EVENT_KEY_UP, sdl.EVENT_KEY_DOWN:
		e := ev.Key
		startTextInput(e.WindowID)
		// holding Escape must not back out of several screens
		if e.Repeat && (e.Key == sdl.SDLK_ESCAPE || e.Key == sdl.SDLK_RETURN) {
			return
		}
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
	modal := Ctx.Popup // drawn last frame, mu.Begin clears it
	modalOpen = modal != nil && modal.Open != 0
	mu.Begin(Ctx)
	if modalOpen {
		blockBehindModal(modal)
	}

	var res c.Int
	{ // draw transparent window covering whole screen
		rootFlags := mu.OptNotitle | mu.OptNoclose | mu.OptNoresize | mu.OptNointeract
		container := mu.GetContainer(Ctx, "RootWindow")
		if container != nil {
			container.Rect = mu.NewRect(0, 0, c.Int(UI.W), c.Int(UI.H))
		}
		prev := *Ctx.Style
		Ctx.Style.Colors[mu.ColorWindowbg] = mu.NewColor(0, 0, 0, 0)

		res = mu.BeginWindowEx(Ctx, "RootWindow", mu.NewRect(0, 0, c.Int(gfx.Screen.W), c.Int(gfx.Screen.H)), c.Int(rootFlags))
		*Ctx.Style = prev
	}

	return res
}
func EndWindow() { mu.EndWindow(Ctx) }

// used to check if a control was navigated onto,
// so that we can play the navigate sound.
var lastKbFocus c.UInt

// was a modal on screen in the last frame
var modalOpen bool

// EscapePressed reports whether Escape was pressed for the caller.
// A textbox being edited takes it first. While a modal is open,
// only calls between BeginModal and EndModal see it.
func EscapePressed() bool {
	if Ctx.KeyPressed&mu.KeyEscape == 0 || Ctx.Focus != 0 {
		return false
	}
	if Ctx.Popup != nil && Ctx.Popup == mu.GetCurrentContainer(Ctx) {
		return true
	}
	return !modalOpen
}

func End() {
	mu.EndWindow(Ctx) // close root window

	// focus also moves by itself when a screen or modal changes, so the
	// navigate sound needs an arrow press. mu.End clears KeyPressed.
	arrowKeyPressed := Ctx.KeyPressed&(mu.KeyUp|mu.KeyDown|mu.KeyLeft|mu.KeyRight) != 0
	mu.End(Ctx)
	render()

	if arrowKeyPressed && Ctx.KbFocus != 0 && Ctx.KbFocus != lastKbFocus {
		sound.PlaySound(sound.WoodClick)
	}
	lastKbFocus = Ctx.KbFocus
}

func render() {
	c.Raw(`TracyCZoneN(ctx,"gui.render",1);`)
	defer c.Raw(`TracyCZoneEnd(ctx);`)
	var cmd *mu.Command
	for mu.NextCommand(Ctx, &cmd) != 0 {
		switch cmd.Base.Type {
		case mu.CommandRect:
			gfx.DrawRectangle(
				cmd.Rect.Rect.Gfx().Scale(Scale),
				cmd.Rect.Color.Gfx())
		case mu.CommandImage:
			id := cmd.Image.Id

			gfx.DrawTextureEx(
				asset.GetTexture(id),
				cmd.Image.Src.Gfx(),
				cmd.Image.Dest.Gfx().Scale(Scale),
				0,
				cmd.Image.Tint.Gfx(),
			)
		case mu.CommandClip:
			// MicroUI sends a big ass rectangle to indicate you should close the
			// scissor.
			//
			// this code below is safe because SetScissor is designed with this kind of usage
			// in mind.
			gfx.Device.SetScissor(cmd.Clip.Rect.Gfx().Scale(Scale))
		case mu.CommandText:
			txt := &cmd.Text
			var str string
			char := &txt.Str[0]
			str = c.String(char)

			gfx.DrawText(gfx.DefaultFont, str,
				gfx.Vector2D{
					X: float32(txt.Pos.X * c.Int(Scale)),
					Y: float32(txt.Pos.Y * c.Int(Scale))},
				gfx.Vector2D{},
				float32(Scale),
				0, // rotation
				c.Bitcast[gfx.Color](txt.Color))
		case mu.CommandIcon:
			// ...
		case mu.CommandImageTiled:
			id := cmd.Tiles.Id
			gfx.DrawTextureTiled(
				asset.GetTexture(id),
				cmd.Tiles.Src.Gfx(),
				cmd.Tiles.Dest.Gfx().Scale(Scale),
				int32(cmd.Tiles.TileScale)*Scale,
				cmd.Tiles.Tint.Gfx(),
			)
		case mu.CommandTextOverlay:
			txtOv := &cmd.TextOverlay
			str := c.String(&txtOv.Str[0])
			s := txtOv.Scale * float32(Scale) // the size the text is actually drawn at
			gfx.DrawText(*txtOv.Font.(*gfx.MinecraftFont),
				str,
				gfx.Vector2D{
					X: float32(txtOv.Pos.X * c.Int(Scale)),
					Y: float32(txtOv.Pos.Y * c.Int(Scale))},
				gfx.Vector2D{
					X: float32(txtOv.Origin.X) * s, // was * Scale only
					Y: float32(txtOv.Origin.Y) * s},
				s,
				txtOv.Rotation,
				txtOv.Tint.Gfx(),
			)
		default:
			println("gui: render: ignored command id=", cmd.Base.Type)
			panic("microui command ignored")
		}
	}
}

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

// place puts the next control at x, y inside box.
func PlaceNext(box mu.Rect, x, y, w, h c.Int) {
	mu.LayoutSetNext(Ctx, mu.NewRect(box.X+x, box.Y+y, w, h), 0)
}

func AnchorText(text string, container gfx.Rectangle, anchorX, anchorY int32) gfx.Rectangle {
	return gfx.GetTextSize(*Ctx.Style.Font.(*gfx.MinecraftFont), []rune(text)).
		Anchor(container, anchorX, anchorY)

}
func LayoutSetNext(r gfx.Rectangle) {
	mu.LayoutSetNext(Ctx, mu.NewRectGfx(r), 0)
}

// Text with shadow
// Text draws text with a shadow inside the next layout slot, supporting
// microui alignment flags (0 for left, mu.OPT_ALIGNCENTER, mu.OPT_ALIGNRIGHT).
// optNoFrame renders without shadow
func Text(text string, col gfx.Color, opt int) {
	align := opt

	r := mu.LayoutNext(Ctx)
	pos := r.Position()

	fnt := Ctx.Style.Font.(*gfx.MinecraftFont)

	textW := c.Int(gfx.GetTextWidth(*fnt, []rune(text)))
	textH := c.Int(gfx.GetTextHeight(*fnt))
	// Horizontal alignment (matches mu_draw_control_text behavior)
	if align&mu.OptAligncenter != 0 {
		pos.X += ((r.W) - textW) / 2
	} else if align&mu.OptAlignright != 0 {
		pos.X += (r.W) - textW - (Ctx.Style.Padding)
	} else {
		// Default left alignment with standard control padding
		pos.X += (Ctx.Style.Padding)
	}

	// Vertical centering within the layout rect height
	if (r.H) > textH {
		pos.Y += ((r.H) - textH) / 2
	}
	if len(text) == 0 {
		return
	}
	mu.DrawText(Ctx, fnt, text, c.Int(len(text)), pos.Add(-1), mu.NewColorGfx(col))
	if opt&mu.OptNoframe == 0 {
		mu.DrawText(Ctx, fnt, text, c.Int(len(text)), pos.Add(0), mu.NewColorGfx(col.Darken()))
	}
}

// BeginCenteredContainer puts the following controls in the middle of the screen.
// It sizes itself to its content, so give rows a fixed width, not -1.
func BeginCenteredContainer(name string) {
	size := mu.GetContainer(Ctx, name).ContentSize
	pad := Ctx.Style.Padding * 2
	r := mu.Rect{W: size.X + pad, H: size.Y + pad}.Anchor2(UI, 50, 50)
	mu.LayoutSetNext(Ctx, r, 0)
	mu.BeginPanelEx(Ctx, name, mu.OptNoframe|mu.OptNoscroll)
}

func EndCenteredContainer() { mu.EndPanel(Ctx) }
