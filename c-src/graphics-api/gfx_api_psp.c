#include <SDL3/SDL_platform_defines.h>
#ifdef SDL_PLATFORM_PSP
#include "gfx/gfx.h"

gfx_GraphicsAPI initGraphicsAPI() { return (gfx_GraphicsAPI){}; };
#endif
