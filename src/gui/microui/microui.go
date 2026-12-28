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
func (r Rect) Add(x, y, w, h c.Int) Rect {
	r.X += x
	r.Y += y
	r.W += w
	r.H += h
	return r
}
func (r Rect) Expand(w, h c.Int) Rect {
	r.X -= w
	r.Y -= h
	r.W += w*2
	r.H += h*2
	return r
}

// Anchor takes in a parent gfx.Rectangle and two percentages
// and returns the anchored rectangle.
func (r Rect) Anchor2(gfx_parent gfx.Rectangle, anchorX, anchorY c.Int) Rect {
	parent := NewRectGfx(gfx_parent)
	return r.Anchor(parent, anchorX, anchorY)
}

// Anchor takes in a parent rectangle and two percentages
// and returns the anchored rectangle.
func (r Rect) Anchor(parent Rect, anchorX, anchorY c.Int) Rect {
	r.X = parent.X + ((parent.W-r.W)*anchorX)/100
	r.Y = parent.Y + ((parent.H-r.H)*anchorY)/100
	return r
}
func (v Vec2) Add(V c.Int) Vec2 { return Vec2{X: v.X + V, Y: v.Y + V} }
func (r Rect) Position() Vec2   { return Vec2{r.X, r.Y} }

func (col Rect) Gfx() gfx.Rectangle      { return c.Bitcast[gfx.Rectangle](col) }
func (col Color) Gfx() gfx.Color         { return c.Bitcast[gfx.Color](col) }
func NewRectGfx(rect gfx.Rectangle) Rect { return c.Bitcast[Rect](rect) }
func NewColorGfx(color gfx.Color) Color  { return c.Bitcast[Color](color) }
