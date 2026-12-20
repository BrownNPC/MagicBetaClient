//go:generate go run ../../cmd/assetIdGen/main.go -assets=../../assets/ -out=id.go -pkg asset
package asset

import (
	"mbc/gfx"
	"mbc/sdl"

	"solod.dev/so/maps"
	"solod.dev/so/time"
	"solod.dev/so/mem"
)

var textures maps.Map[ID, gfx.Texture]

var storage *sdl.Storage

func init() {
	textures = maps.New[ID, gfx.Texture](mem.System, 100)
	storage = sdl.OpenTitleStorage(string(rune(0)), 0)
	if storage == nil {
		panic(sdl.GetErrorMsg())
	}
}

func GetTexture(id ID) gfx.Texture {
	if t := textures.Get(id); t.ID != 0 {
		return t
	}
	for range 5 {
		if sdl.StorageReady(storage) {
			break
		}
		time.Sleep(time.Millisecond)
	}
	if !sdl.StorageReady(storage) {
		panic("Storage not ready in time")
	}

	t := gfx.LoadTexture(storage, "assets"+id.String())
	textures.Set(id, t)
	return t
}
