package gfx

import (
	_ "mbc/dbg"
	"mbc/sdl"

	"solod.dev/so/c"
)

//so:embed gfx_extern.h
var _ string

type Color struct{ R, G, B, A uint8 }

var MaxScissor = Rectangle{0, 0, 0x1000000, 0x1000000}

type GraphicsAPI struct {
	// Called every time the window pixel size changes.
	SetupViewport func(w, h int32)
	// GetWindow should return the SDL window.
	GetWindow func() *sdl.Window

	// NewTexture should upload the image data to the GPU in the most optimized
	// format usable for the device.
	NewTexture func(s *sdl.Surface) Texture
	// DestroyTexture will free texture resources.
	// It is safe to call this with an uninitialized texture.
	DestroyTexture func(Texture)
	// UpdateTexture takes in target texture,
	// a subsection of the texture, and pixels for that subsection.
	// length of the pixels slice MUST be Rectangle.W * Rectangle*H
	UpdateTexture func(Texture, Rectangle, []Color)

	BeginDrawing func()
	Clear        func(c Color)

	// SetScissor sets the scissor size.
	// MaxScissor is passed to "disable" the scissor
	SetScissor func(Rectangle)

	// DrawTexture will blit the texture onto the screen.
	// rotation is specified in turns.
	DrawTexture func(t Texture, src, dst Rectangle, origin Vector2D, rot float32, tint Color)
	// DrawRectangle will draw an axis-aligned rectangle.
	DrawRectangle func(Rectangle, Color)

	EndDrawing func()
}

const Tau = 2 * 3.14159265358979323846264338327950288419716939937510582097494459 // https://oeis.org/A000796

// Java edition chat colors
var (
	// heading color used on modals.
	Heading = Color{64, 64, 96, 255}

	Black       = Color{0, 0, 0, 255}       // §0
	DarkBlue    = Color{0, 0, 170, 255}     // §1
	DarkGreen   = Color{0, 170, 0, 255}     // §2
	DarkAqua    = Color{0, 170, 170, 255}   // §3
	DarkRed     = Color{170, 0, 0, 255}     // §4
	DarkPurple  = Color{170, 0, 170, 255}   // §5
	Gold        = Color{255, 170, 0, 255}   // §6
	Gray        = Color{170, 170, 170, 255} // §7
	DarkGray    = Color{85, 85, 85, 255}    // §8
	Blue        = Color{85, 85, 255, 255}   // §9
	Green       = Color{85, 255, 85, 255}   // §a
	Aqua        = Color{85, 255, 255, 255}  // §b
	BrightRed   = Color{170, 0, 0, 255}     // §c
	Red         = Color{255, 85, 85, 255}   // §c
	LightPurple = Color{255, 85, 255, 255}  // §d
	Yellow      = Color{255, 255, 0, 255}   //
	White       = Color{255, 255, 255, 255} // §f
)

func (c Color) Darken() Color {
	return Color{
		c.R / 4,
		c.G / 4,
		c.B / 4,
		c.A,
	}
}

type Vector2D struct {
	X, Y float32
}

func V2(x, y float32) Vector2D { return Vector2D{X: x, Y: y} }

//so:inline
func NewRectangle[T ~int | ~int8 | ~int16 | ~int32 | ~int64 | ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr | ~float32 | ~float64](x, y, w, h T) Rectangle {
	return Rectangle{X: int32(x), Y: int32(y), W: int32(w), H: int32(h)}
}

type Rectangle struct{ X, Y, W, H int32 }

func (r Rectangle) Scale(s int32) Rectangle { return NewRectangle(r.X*s, r.Y*s, r.W*s, r.H*s) }

// Anchor takes in a parent rectangle and two percentages
// and returns the anchored rectangle.
func (r Rectangle) Anchor(parent Rectangle, anchorX, anchorY int32) Rectangle {
	r.X = parent.X + ((parent.W-r.W)*anchorX)/100
	r.Y = parent.Y + ((parent.H-r.H)*anchorY)/100
	return r
}
func (r Rectangle) Move(x, y int32) Rectangle {
	r.X += x
	r.Y += y
	return r
}

type Texture struct {
	Width, Height int32
	ID            int
}

func (t Texture) Rect() Rectangle { return Rectangle{W: t.Width, H: t.Height} }

// Device is the initialized Graphics API.
var Device GraphicsAPI

var Window *sdl.Window = nil

var Screen Rectangle

// HandleEvents reads SDL events.
// Must be called in main SDL_Event callback.
func HandleEvents(e *sdl.Event) {
	switch e.Type {
	case sdl.EVENT_WINDOW_PIXEL_SIZE_CHANGED:
		SetupViewport(int32(e.Window.Data1), int32(e.Window.Data2))
		Screen = NewRectangle(0, 0, e.Window.Data1, e.Window.Data2)
	}
}

// Init will create a window, initiailize the graphics api,
// and load the default font.
func Init(windowTitle string) {
	c.Raw(`TracyCZoneN(ctx,"gfx.Init",1);`)
	defer c.Raw(`TracyCZoneEnd(ctx);`)
	initWindow(windowTitle)
	loadDefaultFont(Device)
}

// InitWindow will initialize the window and graphics api.
//
// InitWindow must be implemented by backend implementations.
// see c-src/gfx_backend
//
//so:extern gfx_InitWindow
func initWindow(title string)

// CloseWindow will release the graphics api
// and close the window
func CloseWindow() {
	gfx_DestroyWindow()
}

func gfx_DestroyWindow()

// SetupViewport is called every time the window pixel size changes.
func SetupViewport(w, h int32) { Device.SetupViewport(w, h) }

func BeginScissor(r Rectangle) { Device.SetScissor(r) }
func EndScissor()              { Device.SetScissor(MaxScissor) }

// NewTexture uploads the image data to the GPU in the most optimized
// format usable for the device.
func NewTexture(s *sdl.Surface) Texture { return Device.NewTexture(s) }

// DestroyTexture frees texture resources.
// It is safe to call this with an uninitialized texture.
func DestroyTexture(t Texture) { Device.DestroyTexture(t) }

// UpdateTexture updates a subsection of the texture with the given pixels.
// The length of pixels MUST be r.W * r.H.
func UpdateTexture(t Texture, r Rectangle, pixels []Color) {
	c.Raw(`TracyCZoneN(ctx,"gfx.UpdateTexture",1);`)
	defer c.Raw(`TracyCZoneEnd(ctx);`)
	Device.UpdateTexture(t, r, pixels)
}

// BeginDrawing starts a new frame.
func BeginDrawing() { Device.BeginDrawing() }

// Clear fills the screen with the given color.
func Clear(c Color) { Device.Clear(c) }

// DrawTextureTiled draws the texture tiled over dst.
func DrawTextureTiled(texture Texture, src, dest Rectangle, scale int32, tint Color) {
	c.Raw(`TracyCZoneN(ctx,"gfx.DrawTextureTiled",1);`)
	defer c.Raw(`TracyCZoneEnd(ctx);`)

	source := src

	if texture.ID <= 0 || scale <= 0 || source.W == 0 || source.H == 0 {
		return
	}

	tileW := source.W * scale
	tileH := source.H * scale

	for dy := int32(0); dy < dest.H; dy += tileH {
		h := min(tileH, dest.H-dy) // clip last row

		for dx := int32(0); dx < dest.W; dx += tileW {
			w := min(tileW, dest.W-dx) // clip last column

			// Multiply first, then divide, so we don't truncate to 0.
			src := Rectangle{
				X: source.X,
				Y: source.Y,
				W: w * source.W / tileW,
				H: h * source.H / tileH,
			}
			if src.W == 0 || src.H == 0 {
				continue // less than one source texel left
			}

			dst := Rectangle{X: dest.X + dx, Y: dest.Y + dy, W: w, H: h}
			DrawTexturePro(texture, src, dst, Vector2D{}, 0, tint)
		}
	}
}

// DrawRectangle draws an axis-aligned rectangle.
func DrawRectangle(r Rectangle, c Color) { Device.DrawRectangle(r, c) }

// EndDrawing finishes the current frame.
func EndDrawing() { Device.EndDrawing() }

func DrawTexture(t Texture, dst Rectangle, tint Color) {
	Device.DrawTexture(t, t.Rect(), dst, Vector2D{}, 0, tint)
}
func DrawTextureEx(t Texture, src, dst Rectangle, rotation float32, tint Color) {
	Device.DrawTexture(t, src, dst, Vector2D{}, rotation, tint)
}
func DrawTexturePro(t Texture, src, dst Rectangle, origin Vector2D, rot float32, tint Color) {
	Device.DrawTexture(t, src, dst, origin, rot, tint)
}

// LoadTexture loads a texture file from title storage and uploads it to the device.
func LoadTexture(storage *sdl.Storage, path string) Texture {
	c.Raw(`TracyCZoneN(ctx,"gfx.LoadTexture",1);`)
	defer c.Raw(`TracyCZoneEnd(ctx);`)
	// load the surface in the required format
	surface := sdl.LoadSurfaceFromStorage(storage, path)
	defer sdl.DestroySurface(surface)
	if surface == nil {
		sdl.Log("gfx: LoadTexture: Failed load surface: %s", sdl.GetErrorMsg())
		return Texture{}
	}
	// upload it to the gpu
	t := Device.NewTexture(surface)
	sdl.Log("gfx: LoadedTexture: W=%d,H=%d,ID=%d", t.Width, t.Height, c.Int(t.ID))
	return t
}

// set fallback for Device.
func _setupViewport(int32, int32)      { panic("SetupViewport not implemented.") }
func _getWindow() *sdl.Window          { panic("GetWindow not implemented.") }
func _newTexture(*sdl.Surface) Texture { panic("NewTexture not implemented.") }
func _destroyTexture(Texture)          { panic("DestroyTexture not implemented.") }
func _updateTexture(Texture, Rectangle, []Color) {
	panic("UpdateTexture not implemented.")
}
func _beginDrawing() { panic("BeginDrawing not implemented.") }
func _clear(Color)   { panic("Clear not implemented.") }
func _drawTexture(Texture, Rectangle, Rectangle, Vector2D, float32, Color) {
	panic("DrawTexture not implemented.")
}
func _drawRectangle(Rectangle, Color) { panic("DrawRectangle not implemented.") }
func _endDrawing()                    { panic("EndDrawing not implemented.") }
func _setScissor(Rectangle)           { panic("SetScissor not implemented.") }

func init() {
	Device.SetupViewport = _setupViewport
	Device.GetWindow = _getWindow
	Device.NewTexture = _newTexture
	Device.DestroyTexture = _destroyTexture
	Device.UpdateTexture = _updateTexture
	Device.BeginDrawing = _beginDrawing
	Device.Clear = _clear
	Device.DrawTexture = _drawTexture
	Device.DrawRectangle = _drawRectangle
	Device.EndDrawing = _endDrawing
	Device.SetScissor = _setScissor
}
