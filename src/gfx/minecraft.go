//go:generate go run ../../cmd/fontEmbed/main.go -in ../../assets/font/default.png -out font_data.go -pkg gfx
package gfx

import (
	_ "mbc/dbg"
	"mbc/sdl"
	"solod.dev/so/c"
)

const (
	// How many glyphs in the minecraft font atlas
	McFontGlyphsPerRow = 16

	// https://minecraft.wiki/w/Formatting_codes
	//
	// NOTE: only color formatting codes are supported in beta 1.7.3
	McFormattingPrefix rune = '§'
)

var (
	DefaultFont MinecraftFont
)

// loadDefaultFont requires GraphicsAPI to be initialzied.
func loadDefaultFont(device GraphicsAPI) {
	c.Raw(`TracyCZoneN(ctx,"loadDefaultFont",1);`)
	defer c.Raw(`TracyCZoneEnd(ctx);`)
	_ = device // we take in a device to signal to the programmer that this requires the api to be initialized.

	surface := sdl.CreateSurfaceFrom(fontW, fontH, sdl.PIXELFORMAT_INDEX1MSB, &fontBits[0], fontPitch)
	defer sdl.DestroySurface(surface)
	if surface == nil {
		sdl.Log("Failed to load default font %s", sdl.GetErrorMsg())
		return
	}
	pal := []sdl.Color{{R: 0, G: 0, B: 0, A: 0}, {R: 255, G: 255, B: 255, A: 255}}
	surfacePalette := sdl.CreateSurfacePalette(surface)
	if surfacePalette == nil {
		panic("gfx: loadDefaultFont surface palette is nil.")
	}
	if !sdl.SetPaletteColors(surfacePalette, &pal[0], 0, 2) {
		sdl.Log("Failed to load default font: could not set palette colors: %s", sdl.GetErrorMsg())
		return
	}

	fnt, err := LoadFontFromSurface(surface)
	if err != nil {
		panic(err)
	}
	DefaultFont = fnt
	sdl.LogInfo(sdl.LOG_CATEGORY_APPLICATION, "gfx: Loaded Default font")
}

type MinecraftFont struct {
	Atlas      Texture
	CharWidths [256]uint8

	// read-only: height of text
	textHeight int
}

// Unload will free the texture memory of the font.
func (f MinecraftFont) Unload() {
	if f.Atlas.ID != 0 {
		Device.DestroyTexture(f.Atlas)
	}
}

func GetTextSize(fnt MinecraftFont, text []rune) Rectangle {
	return Rectangle{
		H: int32(fnt.textHeight),
		W: int32(GetTextWidth(fnt, text)),
	}
}
func GetTextHeight(fnt MinecraftFont) int { return fnt.textHeight }
func GetTextWidth(fnt MinecraftFont, text []rune) int {
	c.Raw(`TracyCZoneN(ctx,"GetTextWidth",1);`)
	defer c.Raw(`TracyCZoneEnd(ctx);`)
	if len(text) == 0 {
		return 0
	}
	var width int = 0.0
	for i := 0; i < len(text); i++ {
		r := text[i]
		if r == McFormattingPrefix {
			i++
			continue
		}
		if r >= 0 && r <= 255 {
			width += int(fnt.CharWidths[r])
		}
	}
	return width
}

// converts base 16 hex digit (A-F, 0-9) into number
func hexDigitToNumber(r rune) int {
	switch {
	case r >= '0' && r <= '9':
		return int(r - '0')
	case r >= 'a' && r <= 'f':
		return int(r-'a') + 10
	case r >= 'A' && r <= 'F':
		return int(r-'A') + 10
	}
	return -1
}

// this is the code minecraft uses to determine format colors.
func formatColor(index uint8, a uint8) Color {
	base := (index >> 3 & 1) * 85
	r := (index>>2&1)*170 + base
	g := (index>>1&1)*170 + base
	b := (index&1)*170 + base
	if index == 6 {
		r += 85 // gold
	}
	if index >= 16 { // darkened (shadow) variants
		r /= 4
		g /= 4
		b /= 4
	}
	return Color{r, g, b, a}
}
func (color Color) Darken() Color {
	color.R /= 4
	color.G /= 4
	color.B /= 4

	return color
}

// rotation is in turns, clockwise. Device.DrawTexture must rotate about dst's
// top-left corner.
func DrawText(fnt MinecraftFont, text string, position Vector2D, scale, rotation float32, tint Color) {
	c.Raw(`TracyCZoneN(ctx,"DrawText",1);`)
	defer c.Raw(`TracyCZoneEnd(ctx);`)
	if len(text) == 0 {
		return
	}
	runes := []rune(text)

	cs := int32(fnt.textHeight)
	lineH := float32(cs) * scale

	lines := 1
	for _, r := range runes {
		if r == '\n' {
			lines++
		}
	}
	hx := scale * float32(GetTextWidth(fnt, runes)) * 0.5 // block center, local space
	hy := lineH * float32(lines) * 0.5

	var sine, cos float32 = 0, 1 // unrotated fast path
	if rotation != 0 {
		sine = sdl.Sinf(rotation * Tau)
		cos = sdl.Cosf(rotation * Tau)
	}

	var lx, ly float32
	for i := 0; i < len(runes); i++ {
		for i+1 < len(runes) && runes[i] == McFormattingPrefix {
			code := hexDigitToNumber(runes[i+1])
			if code < 0 {
				code = 15
			}
			i += 2
			idx := uint8(code)
			// if darken {
			// 	idx += 16
			// }
			tint = formatColor(idx, tint.A)
		}
		if i >= len(runes) {
			break
		}

		ch := runes[i]
		if ch == '\n' {
			lx = 0
			ly += lineH
			continue
		}
		if ch < 0 || ch >= 256 {
			ch = '?'
		}

		src := Rectangle{
			X: (ch % McFontGlyphsPerRow) * cs,
			Y: (ch / McFontGlyphsPerRow) * cs,
			W: cs, H: cs,
		}
		dx, dy := lx-hx, ly-hy
		dst := Rectangle{
			X: int32(sdl.Roundf(position.X + hx + dx*cos - dy*sine)),
			Y: int32(sdl.Roundf(position.Y + hy + dx*sine + dy*cos)),
			W: int32(sdl.Roundf(lineH)),
			H: int32(sdl.Roundf(lineH)),
		}
		DrawTextureEx(fnt.Atlas, src, dst, rotation, tint)

		lx += float32(fnt.CharWidths[ch]) * scale
	}
}
func LoadFontFromSurface(surface *sdl.Surface) (MinecraftFont, error) {
	c.Raw(`TracyCZoneN(ctx,"LoadFontFromSurface",1);`)
	defer c.Raw(`TracyCZoneEnd(ctx);`)
	atlas := Device.NewTexture(surface)
	const glyphsPerRow = McFontGlyphsPerRow
	fnt := MinecraftFont{Atlas: atlas, textHeight: int(atlas.Width / glyphsPerRow)}

	atlasSize := int(surface.W)
	glyphSize := atlasSize / glyphsPerRow

	for charCode := range 256 {
		col := charCode % glyphsPerRow
		row := charCode / glyphsPerRow

		glyphWidth := glyphSize - 1

		for glyphWidth >= 0 {
			emptyColumn := true

			pixelX := col*glyphSize + glyphWidth

			for y := range glyphSize {
				pixelY := row*glyphSize + y

				if surface.GetPixel(pixelX, pixelY).A > 0 {
					emptyColumn = false
					break
				}
			}

			if !emptyColumn {
				break
			}

			glyphWidth--
		}

		if charCode == ' ' {
			glyphWidth = 2
		}

		fnt.CharWidths[charCode] = uint8(glyphWidth + 2)
	}
	DefaultFont = fnt
	return fnt, nil
}

// LoadFont will unload the currently loaded font and load a new one.
func LoadFont(storage *sdl.Storage, path string) (MinecraftFont, error) {
	c.Raw(`TracyCZoneN(ctx,"LoadFont",1);`)
	defer c.Raw(`TracyCZoneEnd(ctx);`)
	surface := sdl.LoadSurfaceFromStorage(storage, path)
	defer sdl.DestroySurface(surface)
	if surface == nil {
		sdl.Log("gfx: LoadFont: failed to load surface: %s", sdl.GetErrorMsg())
		return MinecraftFont{}, sdl.Error
	}
	return LoadFontFromSurface(surface)
}
