//go:generate sobind -o extern.go -pkg sdl -I ../../vendored/SDL/include -scope ../../vendored/SDL/include/SDL3   -D SDL_DISABLE_OLD_NAMES   -style=cap -rename=rename.txt -strip SDL_ ../../vendored/SDL/include/SDL3/SDL.h
package sdl

//so:include <SDL3/SDL.h>

import (
	"solod.dev/so/c"
)

func ErrorMsg() string {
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
