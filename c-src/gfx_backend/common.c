#include "SDL3/SDL_video.h"
#include "so/builtin/builtin.h"
#include <SDL3/SDL.h>

static SDL_WindowFlags FLAGS = (SDL_WINDOW_RESIZABLE | SDL_WINDOW_HIGH_PIXEL_DENSITY);
static void LogError(bool cond) {
  if (!cond) {
    SDL_Log("InitWindow: failed: %s", SDL_GetError());
    so_panic("gfx: InitWindow failed.");
  }
};

static SDL_Window *window = NULL;
