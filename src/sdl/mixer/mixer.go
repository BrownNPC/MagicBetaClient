//go:generate sobind -o extern.go -pkg mixer -I ../../../vendored/SDL_mixer/include -scope ../../../vendored/SDL_mixer/include/SDL3_mixer -D SDL_DISABLE_OLD_NAMES   -style=cap -rename=rename.txt -strip MIX_ ../../../vendored/SDL_mixer/include/SDL3_mixer/SDL_mixer.h
package mixer


