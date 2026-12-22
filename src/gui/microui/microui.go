//go:generate sobind -o extern.go -pkg mu -I ../../../c-src/microui/ -scope ../../../c-src/microui/   -style=go -rename=rename.txt -strip mu_ ../../../c-src/microui/microui.h
package mu

import (
	"mbc/gfx"

	"solod.dev/so/c"
)

//so:include  <microui/microui.h>

func (col Rect) Scale(Scale c.Int) Rect {
	return Rect{
		X: col.X * c.Int(Scale), Y: col.Y * c.Int(Scale),
		W: col.W * c.Int(Scale), H: col.H * c.Int(Scale),
	}
}
func (col Rect) Gfx() gfx.Rectangle      { return c.Bitcast[gfx.Rectangle](col) }
func (col Color) Gfx() gfx.Color         { return c.Bitcast[gfx.Color](col) }
func NewRectGfx(rect gfx.Rectangle) Rect { return c.Bitcast[Rect](rect) }
func NewColorGfx(color gfx.Color) Color  { return c.Bitcast[Color](color) }
