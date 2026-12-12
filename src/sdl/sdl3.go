//go:generate sobind -o extern.go -pkg sdl -I ../../vendored/SDL/include -scope ../../vendored/SDL/include/SDL3   -D SDL_DISABLE_OLD_NAMES   -style=cap -rename=rename.txt -strip SDL_ ../../vendored/SDL/include/SDL3/SDL.h
package sdl

//so:include <SDL3/SDL.h>

import (
	"unsafe"

	"solod.dev/so/c"
)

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
