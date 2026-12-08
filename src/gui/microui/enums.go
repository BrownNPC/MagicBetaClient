package mu

const (
	CommandJump = iota + 1
	CommandClip
	CommandRect
	CommandText
	CommandIcon
	CommandImage
	CommandMax
)
const (
	MouseLeft   = (1 << 0)
	MouseRight  = (1 << 1)
	MouseMiddle = (1 << 2)
)
const(
  KeySHIFT        = (1 << 0)
  KeyCTRL         = (1 << 1)
  KeyALT          = (1 << 2)
  KeyBACKSPACE    = (1 << 3)
  KeyRETURN       = (1 << 4)
)
const (
	ResActive = (1 << 0)
	ResSubmit = (1 << 1)
	ResChange = (1 << 2)
)
const (
	OptAligncenter = (1 << 0)
	OptAlignright  = (1 << 1)
	OptNointeract  = (1 << 2)
	OptNoframe     = (1 << 3)
	OptNoresize    = (1 << 4)
	OptNoscroll    = (1 << 5)
	OptNoclose     = (1 << 6)
	OptNotitle     = (1 << 7)
	OptHoldfocus   = (1 << 8)
	OptAutosize    = (1 << 9)
	OptPopup       = (1 << 10)
	OptClosed      = (1 << 11)
	OptExpanded    = (1 << 12)
)
