package gfx

import (
	"mbc/sdl"
	"solod.dev/so/errors"
)

//so:embed gfx_extern.h
var _ string

type Color struct{ R, G, B, A uint8 }

const Tau = 2 * 3.14159265358979323846264338327950288419716939937510582097494459 // https://oeis.org/A000796

// Java edition chat colors
var (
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
	Red         = Color{255, 85, 85, 255}   // §c
	LightPurple = Color{255, 85, 255, 255}  // §d
	Yellow      = Color{255, 255, 0, 255}   //
	White       = Color{255, 255, 255, 255} // §f
)

var (
	GraphicsDeviceError = errors.New("Device error occurred")
)

type Vector2D struct {
	X, Y float32
}

type Rectangle struct{ X, Y, W, H int32 }

type Texture struct {
	Width, Height int32
	ID            int
}

func (t Texture) Rect() Rectangle { return Rectangle{W: t.Width, H: t.Height} }

// Device is the initialized Graphics API.
var Device GraphicsAPI

// GraphicsAPICreateWindow should initialize everything needed for the API to function.
func initGraphicsAPI() GraphicsAPI
func init() {
	initGraphicsAPI()
}

type GraphicsAPI interface {
	// Called every time the window pixel size changes.
	SetupViewport(w, h int32)
	// GetWindow should return the SDL window.
	GetWindow() *sdl.Window

	// NewTexture should upload the image data to the GPU in the most optimized
	// format usable for the device.
	NewTexture(s *sdl.Surface) (Texture, error)
	// DestroyTexture will free texture resources.
	// It is safe to call this with an uninitialized texture.
	DestroyTexture(Texture)
	// UpdateTexture takes in target texture,
	// a subsection of the texture, and pixels for that subsection.
	// length of the pixels slice MUST be Rectangle.W * Rectangle*H
	UpdateTexture(Texture, Rectangle, []Color)

	BeginDrawing()
	Clear(c Color)
	BeginMode2D()

	// DrawTexture will blit the texture onto the screen.
	// rotation is specified in turns.
	DrawTexture(t Texture, src, dst Rectangle, rot float32, tint Color)
	// DrawTextureTiled will draw the texture tiled.
	DrawTextureTiled(t Texture, dst Rectangle, tileScale float32, tint Color)
	// DrawRectangle will draw an axis-aligned rectangle.
	DrawRectangle(Rectangle, Color)

	EndMode2D()
	EndDrawing()
}

// LoadTexture loads a texture file from title storage and uploads it to the device.
func LoadTexture(storage *sdl.Storage, path string) (Texture, error) {
	// load the surface in the required format
	surface := sdl.LoadSurfaceFromStorage(storage, path)
	defer sdl.DestroySurface(surface)
	if surface == nil {
		sdl.Log("gfx: LoadTexture: Failed load surface: %s", sdl.GetErrorMsg())
		return Texture{}, sdl.Error
	}
	// upload it to the gpu
	t, err := Device.NewTexture(surface)
	if err != nil {
		sdl.Log("gfx: LoadTexture: failed to create texture on device: %s", err.Error())
	}
	return t, err
}
