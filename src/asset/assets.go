//go:generate go run ../../cmd/assetIdGen/main.go -assets=../../assets/ -out=id.go -pkg asset
package asset

import (
	"mbc/gfx"
	"mbc/sdl"

	"solod.dev/so/bytes"
	"solod.dev/so/maps"
	"solod.dev/so/mem"
	"solod.dev/so/slices"
	"solod.dev/so/strings"
	"solod.dev/so/time"
)

var textures maps.Map[ID, gfx.Texture]

var Storage *sdl.Storage

func init() {
	textures = maps.New[ID, gfx.Texture](mem.System, 100)
	Storage = sdl.OpenTitleStorage(string(rune(0)), 0)
	if Storage == nil {
		panic(sdl.GetErrorMsg())
	}
}

// ExpectTextureSize will return a scale factor of the texture.
//
// This is used because some textures might be larger than 16x16: they may be 32x32, in which case
// this will return the number 2 for a 2x scale.
//
// You are supposed to scale your rectangles using this.
func ScaleForTexture(texture ID, baseline gfx.Rectangle) int32 {
	actual := GetTexture(texture).Rect()
	return actual.W / baseline.W
}

// MeasureSrcRect will return the scaled src rectangle based on expected texture dimensions.
//
// It allows you to write code that for eg. expects a 16x16 texture to work with 32x32 textures aswell
// by scaling the src rectangle 2x and so on.
func MeasureSrcRect(texture ID, src, baseLine gfx.Rectangle) gfx.Rectangle {
	scale := ScaleForTexture(texture, baseLine)
	return src.Scale(scale)
}
func GetFile(id ID, mode string) *sdl.IOStream { return sdl.IOFromFile("assets"+IDToString(id), mode) }

func GetTexture(id ID) gfx.Texture {
	if t := textures.Get(id); t.ID != 0 {
		return t
	}
	for range 5 {
		if sdl.StorageReady(Storage) {
			break
		}
		time.Sleep(time.Millisecond)
	}
	if !sdl.StorageReady(Storage) {
		panic("Storage not ready in time")
	}

	t := gfx.LoadTexture(Storage, "assets"+IDToString(id))
	textures.Set(id, t)
	return t
}
func LoadRandomSplashText(a mem.Allocator) string {
	size, ok := Storage.GetFileSize("assets/title/splashes.txt")
	if !ok {
		panic("LoadRandomSplashText: failed to get filesize: " + sdl.GetErrorMsg())
	}
	buf := slices.Make[byte](a, size)
	defer slices.Free(a, buf)

	if !Storage.ReadFile(buf, "assets/title/splashes.txt") {
		panic("LoadRandomSplashText: failed to read file: " + sdl.GetErrorMsg())
	}

	const TotalSplashes = 226
	n := sdl.Rand(TotalSplashes)

	rd := buf
	// Skip n lines
	for range n {
		nl := bytes.IndexByte(rd, '\n')
		if nl == -1 {
			rd = nil
			break
		}
		rd = rd[nl+1:]
	}

	// grab the line
	line := rd
	if nl := bytes.IndexByte(line, '\n'); nl != -1 {
		line = line[:nl]
	}
	line = bytes.TrimSpace(line)

	return strings.Clone(a, string(line))
}
