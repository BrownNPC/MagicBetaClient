//go:generate sobind -o extern.go -pkg sdl -I ../../vendored/SDL/include -scope ../../vendored/SDL/include/SDL3   -D SDL_DISABLE_OLD_NAMES   -style=cap -rename=rename.txt -strip SDL_ ../../vendored/SDL/include/SDL3/SDL.h
package sdl

//so:include <SDL3/SDL.h>

import (
	"unsafe"

	"solod.dev/so/c"
	"solod.dev/so/mem"
)

var Error error = new(sdlError)

type sdlError struct{}

func (s *sdlError) Error() string { return GetErrorMsg() }

func GetErrorMsg() string {
	s := GetError()
	if s == nil {
		return ""
	}
	msg := c.String(s)
	if msg == "" {
		return ""
	}
	return msg
}
func (storage *Storage) GetFileSize(path string) (int, bool) {
	var l c.ULong
	if !GetStorageFileSize(storage, path, &l) {
		return 0, false
	}
	return int(l), true
}

// Length of buffer must be the exact size of the file. use GetFileSize.
func (storage *Storage) ReadFile(buf []byte, path string) bool {
	return ReadStorageFile(storage, path, unsafe.SliceData(buf), c.ULong(len(buf)))
}
func IOFromByteSlice(buf []byte) *IOStream {
	return IOFromMem(unsafe.SliceData(buf), c.Size(len(buf)))
}

// LoadSurface loads an image into an SDL surface.
// returned surface must still be destroyed with sdl.DestroySurface
func LoadSurfaceFromStorage(storage *Storage, path string) *Surface {
	size, ok := storage.GetFileSize(path)
	if !ok {
		return nil
	}
	// load the file into memory.
	buf := mem.AllocSlice[byte](mem.System, size, size)
	defer mem.FreeSlice(mem.System, buf)
	if !storage.ReadFile(buf, path) {
		return nil
	}
	// decode PNG
	file := IOFromByteSlice(buf)
	if file == nil {
		return nil
	}
	surface := LoadSurface_IO(file, true)
	if surface == nil {
		return nil
	}
	return surface
}

func (s *Surface) GetPixels() []uint8 {
	base := s.Pixels.(*uint8)
	size := int(4 * s.W * s.H)
	return c.Slice(base, size, size)
}

// Get a pixel from the image.
func (s *Surface) GetPixel(x, y int) Color {
	if x < 0 || y < 0 || x >= int(s.W) || y >= int(s.H) {
		panic("out of bounds")
	}
	base := s.Pixels.(*c.UChar)
	p := c.PtrAdd(base, y*int(s.Pitch)+x*4)

	return Color{
		R: *p,
		G: *(c.PtrAdd(p, 1)),
		B: *(c.PtrAdd(p, 2)),
		A: *(c.PtrAdd(p, 3)),
	}
}
