#include <SDL3/SDL_platform_defines.h>
#if defined(SDL_PLATFORM_WINDOWS) || (SDL_PLATFORM_LINUX)
#include "gfx/gfx.h"

gfx_GraphicsAPI initGraphicsAPI() {
  return (gfx_GraphicsAPI){
  };
};
#endif
