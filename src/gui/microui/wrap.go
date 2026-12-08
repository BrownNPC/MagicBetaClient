package mu

import (
	"solod.dev/so/c"
)

type Result c.Int

func (r Result) Active() bool { return r&ResActive != 0 }
func (r Result) Submit() bool { return r&ResSubmit != 0 }
func (r Result) Change() bool { return r&ResChange != 0 }

func (ctx *Context) GetID(data []byte) c.UInt {
	d := c.SliceData[byte](data)
	return GetId(ctx, d, c.Int(len(data)))
}
