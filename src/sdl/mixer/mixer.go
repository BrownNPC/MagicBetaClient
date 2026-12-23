//go:generate sobind -o extern.go -pkg mix -I ../../../vendored/SDL_mixer/include -scope ../../../vendored/SDL_mixer/include/SDL3_mixer -D SDL_DISABLE_OLD_NAMES   -style=cap -rename=rename.txt -strip MIX_ -strip SDL_ ../../../vendored/SDL_mixer/include/SDL3_mixer/SDL_mixer.h
package mix

//so:include <SDL3_mixer/SDL_mixer.h>
