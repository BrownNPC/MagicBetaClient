package gfx

import (
	"mbc/sdl"
	"solod.dev/so/mem"
)

type Color struct{ R, G, B, A uint8 }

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

type Vecor2D struct {
	X, Y float32
}

type Rectangle struct{ X, Y, W, H float32 }

// TextureProperties describe the format of the texture resource.
// it should be immutable.
type Texture struct {
	Width, Height int
	ID            int
}

// PixelFormat is the pixel format used by everything.
const PixelFormat = sdl.PIXELFORMAT_ABGR4444

type Device interface {
	BeginDrawing()
	Clear(c Color)
	EndDrawing()

	// Called every time the window pixel size changes.
	SetupViewport(w, h int32)

	// NewTexture should upload the image data to the GPU in ABGR_4444 format.
	NewTexture(s *sdl.Surface) (Texture, bool)
}

// LoadSurface loads a PNG into an SDL surface into the correct pixel format.
func LoadSurface(storage *sdl.Storage, path string) *sdl.Surface {
	size, ok := storage.GetFileSize(path)
	if !ok {
		sdl.Log("gfx: Asset not found (%s), %s", path, sdl.GetErrorMsg())
		return nil
	}
	// load the file into memory.
	buf := mem.AllocSlice[byte](mem.System, size, size)
	defer mem.FreeSlice(mem.System, buf)
	if !storage.ReadFile(buf, path) {
		sdl.Log("gfx: Unable to read file into memory (%s), %s", path, sdl.GetErrorMsg())
		return nil
	}
	// decide png
	file := sdl.IOFromByteSlice(buf)
	src := sdl.LoadPNG_IO(file, true)
	defer sdl.DestroySurface(src)
	if src == nil {
		sdl.Log("gfx: Failed to load PNG from memory: %s", sdl.GetErrorMsg())
		return nil
	}
	// convert to required pixel format
	converted := sdl.ConvertSurface(src, PixelFormat)
	if converted == nil {
		sdl.Log("gfx: Failed to convert PNG into correct pixel format: %s", sdl.GetErrorMsg())
		return nil
	}
	return converted
}

// LoadTexture loads a texture file from title storage and uploads it to the device.
func LoadTexture(d Device, storage *sdl.Storage, path string) Texture {
	// load the surface in the required format
	surface := LoadSurface(storage, path)
	if surface == nil {
		sdl.Log("gfx: LoadTexture: Failed load surface")
		return Texture{}
	}
	// upload it to the gpu
	t, ok := d.NewTexture(surface)
	if !ok {
		sdl.Log("gfx: LoadTexture: failed to create texture on device")
	}
	return t
}
