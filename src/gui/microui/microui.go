//go:generate sobind -o extern.go -pkg mu -I ../../../c-src/microui/ -scope ../../../c-src/microui/   -style=go -rename=rename.txt -strip mu_ ../../../c-src/microui/microui.h
package mu

import "solod.dev/so/c"

//so:include  <microui/microui.h>

func (r Rect) Scale(Scale c.Int) Rect {
	return Rect{
		X: r.X * Scale, Y: r.Y * Scale,
		W: r.W * Scale, H: r.H * Scale,
	}
}
