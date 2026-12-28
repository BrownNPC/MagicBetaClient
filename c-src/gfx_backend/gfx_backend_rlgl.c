#include "SDL3/SDL_pixels.h"
#include "SDL3/SDL_stdinc.h"
#include "SDL3/SDL_video.h"
#include "gfx/gfx.h"
#include <SDL3/SDL.h>
#include <X11/X.h>
#if defined(SDL_PLATFORM_WINDOWS) || (SDL_PLATFORM_LINUX)
#include "common.c"

#define RLGL_IMPLEMENTATION
#include "rlgl.h"

void SetupViewport(int32_t w, int32_t h) {
  rlViewport(0, 0, w, h);
  rlMatrixMode(RL_PROJECTION);
  rlLoadIdentity();
  rlOrtho(0, w, h, 0, 0, 1);

  rlMatrixMode(RL_MODELVIEW);
  rlLoadIdentity();
};
/* Textures */
gfx_Texture NewTexture(SDL_Surface *s) {
  if (s->format != SDL_PIXELFORMAT_RGBA32) {
    s = SDL_ConvertSurface(s, SDL_PIXELFORMAT_RGBA32);
  }
  int id = rlLoadTexture(s->pixels, s->w, s->h,
                         RL_PIXELFORMAT_UNCOMPRESSED_R8G8B8A8, 1);
  gfx_Texture t = {s->w, s->h, id};
  SDL_DestroySurface(s);
  return t;
};
void DestroyTexture(gfx_Texture t) { rlUnloadTexture(t.ID); }
void UpdateTexture(gfx_Texture t, gfx_Rectangle rec, so_Slice pixels) {
  rlUpdateTexture(t.ID, rec.X, rec.Y, rec.W, rec.H,
                  RL_PIXELFORMAT_UNCOMPRESSED_R8G8B8A8, pixels.ptr);
}
/* State */
void BeginDrawing(void) { rlLoadIdentity(); }
void EndDrawing(void) {
  rlDrawRenderBatchActive();
  SDL_GL_SwapWindow(gfx_Window);
}
/* 2D Drawing*/
void Clear(gfx_Color c) {
  rlClearColor(c.R, c.G, c.B, c.A);
  rlClearScreenBuffers();
}

void SetScissor(gfx_Rectangle r) {
  rlDrawRenderBatchActive(); // flush draws queued under the old scissor

  int fbW, fbH;
  SDL_GetWindowSizeInPixels(gfx_Window, &fbW, &fbH);

  int x0 = SDL_clamp(r.X, 0, fbW);
  int y0 = SDL_clamp(r.Y, 0, fbH);
  int x1 = SDL_clamp(r.X + r.W, 0, fbW);
  int y1 = SDL_clamp(r.Y + r.H, 0, fbH);

  // Covers the whole target: no scissor needed.
  if (x0 == 0 && y0 == 0 && x1 >= fbW && y1 >= fbH) {
    rlDisableScissorTest();
    return;
  }

  rlEnableScissorTest();
  rlScissor(x0, fbH - y1, x1 - x0,
            y1 - y0); // flip Y to GL's bottom-left origin
}

void DrawTexture(gfx_Texture texture, gfx_Rectangle source, gfx_Rectangle dest,
                 gfx_Vector2D origin, float rotation, gfx_Color tint) {
  // Check if texture is valid
  if (texture.ID > 0) {
    float width = (float)texture.Width;
    float height = (float)texture.Height;

    bool flipX = false;

    if (source.W < 0) {
      flipX = true;
      source.W *= -1;
    }
    if (source.H < 0)
      source.Y -= source.H;

    if (dest.W < 0)
      dest.W *= -1;
    if (dest.H < 0)
      dest.H *= -1;

    gfx_Vector2D topLeft = {0};
    gfx_Vector2D topRight = {0};
    gfx_Vector2D bottomLeft = {0};
    gfx_Vector2D bottomRight = {0};

    // Only calculate rotation if needed
    if (rotation == 0.0f) {
      float x = dest.X - origin.X;
      float y = dest.Y - origin.Y;
      topLeft = (gfx_Vector2D){x, y};
      topRight = (gfx_Vector2D){x + dest.W, y};
      bottomLeft = (gfx_Vector2D){x, y + dest.H};
      bottomRight = (gfx_Vector2D){x + dest.W, y + dest.H};
    } else {
      float sinRotation = sinf(rotation * gfx_Tau);
      float cosRotation = cosf(rotation * gfx_Tau);
      float x = dest.X;
      float y = dest.Y;
      float dx = -origin.X;
      float dy = -origin.Y;

      topLeft.X = x + dx * cosRotation - dy * sinRotation;
      topLeft.Y = y + dx * sinRotation + dy * cosRotation;

      topRight.X = x + (dx + dest.W) * cosRotation - dy * sinRotation;
      topRight.Y = y + (dx + dest.W) * sinRotation + dy * cosRotation;

      bottomLeft.X = x + dx * cosRotation - (dy + dest.H) * sinRotation;
      bottomLeft.Y = y + dx * sinRotation + (dy + dest.H) * cosRotation;

      bottomRight.X =
          x + (dx + dest.W) * cosRotation - (dy + dest.H) * sinRotation;
      bottomRight.Y =
          y + (dx + dest.W) * sinRotation + (dy + dest.H) * cosRotation;
    }

    rlSetTexture(texture.ID);
    rlBegin(RL_QUADS);

    rlColor4ub(tint.R, tint.G, tint.B, tint.A);
    rlNormal3f(0.0f, 0.0f, 1.0f); // Normal vector pointing towards viewer

    // Top-left corner for texture and quad
    if (flipX)
      rlTexCoord2f((source.X + source.W) / width, source.Y / height);
    else
      rlTexCoord2f(source.X / width, source.Y / height);
    rlVertex2f(topLeft.X, topLeft.Y);

    // Bottom-left corner for texture and quad
    if (flipX)
      rlTexCoord2f((source.X + source.W) / width,
                   (source.Y + source.H) / height);
    else
      rlTexCoord2f(source.X / width, (source.Y + source.H) / height);
    rlVertex2f(bottomLeft.X, bottomLeft.Y);

    // Bottom-right corner for texture and quad
    if (flipX)
      rlTexCoord2f(source.X / width, (source.Y + source.H) / height);
    else
      rlTexCoord2f((source.X + source.W) / width,
                   (source.Y + source.H) / height);
    rlVertex2f(bottomRight.X, bottomRight.Y);

    // Top-right corner for texture and quad
    if (flipX)
      rlTexCoord2f(source.X / width, source.Y / height);
    else
      rlTexCoord2f((source.X + source.W) / width, source.Y / height);
    rlVertex2f(topRight.X, topRight.Y);

    rlEnd();
    rlSetTexture(0);
  }
}
void DrawRectangle(gfx_Rectangle rec, gfx_Color c) {

  float x = rec.X;
  float y = rec.Y;
  gfx_Vector2D topLeft = {x, y};
  gfx_Vector2D topRight = {x + rec.W, y};
  gfx_Vector2D bottomLeft = {x, y + rec.H};
  gfx_Vector2D bottomRight = {x + rec.W, y + rec.H};

  rlBegin(RL_TRIANGLES);
  {
    rlColor4ub(c.R, c.G, c.B, c.A);

    rlVertex2f(topLeft.X, topLeft.Y);
    rlVertex2f(bottomLeft.X, bottomLeft.Y);
    rlVertex2f(topRight.X, topRight.Y);

    rlVertex2f(topRight.X, topRight.Y);
    rlVertex2f(bottomLeft.X, bottomLeft.Y);
    rlVertex2f(bottomRight.X, bottomRight.Y);
  }
  rlEnd();
}

void gfx_InitWindow(const char *title) {
  gfx_Window = SDL_CreateWindow(title, 1280, 720, FLAGS | SDL_WINDOW_OPENGL);
  LogError(gfx_Window);

  SDL_GL_CreateContext(gfx_Window);

  rlLoadExtensions(SDL_GL_GetProcAddress);

  int w, h;
  LogError(SDL_GetWindowSizeInPixels(gfx_Window, &w, &h));
  rlglInit(w, h);
  SetupViewport(w, h);

  gfx_Device.SetupViewport = SetupViewport;
  gfx_Device.NewTexture = NewTexture;
  gfx_Device.DestroyTexture = DestroyTexture;
  gfx_Device.UpdateTexture = UpdateTexture;
  gfx_Device.BeginDrawing = BeginDrawing;
  gfx_Device.Clear = Clear;
  gfx_Device.DrawTexture = DrawTexture;
  // gfx_Device.DrawTextureTiled = ... TODO
  gfx_Device.DrawRectangle = DrawRectangle;
  gfx_Device.EndDrawing = EndDrawing;
  gfx_Device.SetScissor = SetScissor;
};

void gfx_DestroyWindow() {
  rlglClose();
  SDL_GLContext ctx = SDL_GL_GetCurrentContext();
  SDL_GL_DestroyContext(ctx);
  SDL_DestroyWindow(gfx_Window);
}

#endif
