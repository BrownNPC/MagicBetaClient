//go:generate go run ../../cmd/assetIdGen/main.go -assets=../../assets/ -out=id.go -pkg asset
package asset

import (
	"mbc/gfx"
	"mbc/sdl"

	"solod.dev/so/cmp"
	"solod.dev/so/maps"
	"solod.dev/so/mem"
	"solod.dev/so/time"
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

var (
	// How much to scale src rectangles.
	// In the future we may support textures larger than 16x16, this is a way
	// to account for it.
	AtlasScale int32 = 1
)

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

type GuiImage int

const (
	imageInvalid GuiImage = iota
	GuiButton
	GuiButtonFocused
	GuiButtonDisabled

	//DirtBackground
	GuiDirtBackground
	maxImages
)

var imageUVs = [maxImages]gfx.Rectangle{}

func init_image_uvs() {
	imageUVs[GuiButtonDisabled] = gfx.Rectangle{X: 0, Y: 46, W: 200, H: 20}
	imageUVs[GuiButton] = gfx.Rectangle{X: 0, Y: 46 + 20, W: 200, H: 20}
	imageUVs[GuiButtonFocused] = gfx.Rectangle{X: 0, Y: 46 + 40, W: 200, H: 20}
	imageUVs[GuiButtonFocused] = gfx.Rectangle{X: 0, Y: 46 + 40, W: 200, H: 20}
	imageUVs[GuiDirtBackground] = gfx.Rectangle{W: 16, H: 16}
}
func getImageUV(id GuiImage) gfx.Rectangle {
	uv := imageUVs[id].Scale(AtlasScale)
	if cmp.Equal(uv, gfx.Rectangle{}) {
		println("asset: getImageUV returnd zero value for id=", id)
		panic("asset: GetImageUV: uv not found")
	}
	return uv
}

// src is an output
func GetGuiTexture(src *gfx.Rectangle, id GuiImage) gfx.Texture {
	var t gfx.Texture
	switch id {
	case GuiButton, GuiButtonDisabled, GuiButtonFocused:
		t = GetTexture(Gui_gui)
	case GuiDirtBackground:
		*src = getImageUV(id)
		t = GetTexture(Gui_background)
	default:
		panic("Image id texture not set")
	}
	*src = getImageUV(id)
	return t
}
func init() { init_image_uvs() }
