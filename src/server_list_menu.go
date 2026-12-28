package SDL

import (
	"mbc/gfx"
	"mbc/gui"
	mu "mbc/gui/microui"
	"mbc/sdl"

	"solod.dev/so/c"
	"solod.dev/so/net"
	"solod.dev/so/strings"
)

// ServerEditor holds the selected server and its unsaved edits.
type ServerEditor struct {
	selected int

	name     [64]byte
	address  [128]byte
	password [64]byte

	// textbox cursors
	nameCursor     c.Int
	addressCursor  c.Int
	passwordCursor c.Int
}

// load copies a server into the textboxes, dropping unsaved edits.
func (ed *ServerEditor) load(list *ServerListData, idx int) {
	ed.selected = idx
	setText(ed.name[:], list.ServerName[idx])
	setText(ed.address[:], list.ServerIP[idx])
	setText(ed.password[:], list.ServerPassword[idx])
}

// save writes the textboxes into the server list and syncs it to disk.
func (ed *ServerEditor) save(list *ServerListData) {
	i := ed.selected
	list.ServerName[i] = c.String(cstr(ed.name[:]))
	list.ServerIP[i] = c.String(cstr(ed.address[:]))
	list.ServerPassword[i] = c.String(cstr(ed.password[:]))
	list.Sync()
	ed.load(list, i) // show what was actually stored
}

func (state *AppState) ServerListMenu() {
	if gui.Begin() != 0 {
		if gui.BeginDirtWindow() != 0 {
			list := &state.serverlist
			ed := &state.editor
			box := mu.Rect{W: 300, H: 192}.Anchor2(gui.UI, 50, 50)
			paddedBox := box.Expand(c.Int(gui.UI.W), 0).Add(-32, 0, 0, -32)
			mu.DrawRect(gui.Ctx, paddedBox, mu.NewColor(0, 0, 0, 128))
			for i := range c.Int(8) {
				dst := mu.NewRect(paddedBox.X, paddedBox.Y+8-i, paddedBox.W, 1)
				mu.DrawRect(gui.Ctx, dst, mu.NewColor(0, 0, 0, 20*i))
			}
			mu.DrawRect(gui.Ctx, mu.NewRect(paddedBox.X, paddedBox.Y+paddedBox.H-1, paddedBox.W, 1), mu.NewColor(0, 0, 0, 128))
			mu.DrawRect(gui.Ctx, mu.NewRect(paddedBox.X, paddedBox.Y+paddedBox.H, paddedBox.W, 1), mu.NewColor(0, 0, 0, 128))

			gui.PlaceNext(box, 0, -24, 300, 12)
			gui.Text("Select Server", gfx.White, mu.OptAligncenter|mu.OptNoframe)

			// left side: every server, in a scrolling list
			gui.BeginScrollList("servers", mu.NewRect(box.X+145+12, box.Y+16, 140, 30*4))
			// show only one empty server to
			// not clog up list
			lastOneWasEmpty := false
			for idx := range MAX_SERVERS_IN_LIST {
				title, detail := list.ServerName[idx], list.ServerIP[idx]
				if lastOneWasEmpty {
					break
				}
				if title == "" {
					lastOneWasEmpty = true
					title, detail = detail, ""
				}
				if gui.ScrollListEntry(c.Int(idx), title, detail, idx == ed.selected) {
					ed.save(list)
					ed.load(list, idx)
				}
			}
			gui.EndScrollList()

			// right side: edit the selected server
			gui.PlaceNext(box, 0, 16, 155, 10)
			gui.Label("Name")
			textbox(box, 26, ed.name[:], &ed.nameCursor)

			gui.PlaceNext(box, 0, 46, 155, 10)
			gui.Label("Address")
			textbox(box, 56, ed.address[:], &ed.addressCursor)

			gui.PlaceNext(box, 0, 76, 155, 10)
			gui.Label("Password")
			textbox(box, 86, ed.password[:], &ed.passwordCursor)

			var joinOpt c.Int
			if ed.address[0] == 0 {
				joinOpt = mu.OptNointeract
			}
			gui.PlaceNext(box, 0, 112, 150, 20)
			if gui.Button("Join", joinOpt) {
				ed.save(list)
				if state.ConnectionError = state.establishSocket(ed); state.ConnectionError != nil {
					gui.ShowModal("Connection Error")
				} else {
					state.Game.init(&state.conn)
					state.Screen = SCREEN_INGAME
				}
			}

			gui.PlaceNext(box, 50, 172, 200, 20)
			if gui.Button("Back", 0) || gui.EscapePressed() {
				state.Screen = SCREEN_MAINMENU
				ed.save(list)
			}
			if gui.BeginModal("Connection Error") {
				width := c.Int(180)
				mu.LayoutRow(gui.Ctx, 1, &width, 20)
				gui.Text("Connection failed", gfx.Heading, mu.OptAligncenter|mu.OptNoframe)
				gui.Text(state.ConnectionError.Error(), gfx.White, mu.OptAligncenter)
				if gui.Button("OK", 0) {
					gui.Ctx.Popup.Open = 0
				}
				gui.EndModal()
			}
			gui.EndWindow()
		}
		gui.End()
	}
}

func (state *AppState) establishSocket(ed *ServerEditor) error {
	hostname := c.String(cstr(ed.address[:]))
	// check if hostname has port.
	// If i does not then append ":25565"
	if strings.LastIndexByte(hostname, ':') == -1 {
		hostname += ":25565"
	}

	raddr, err := net.ResolveTCPAddr("tcp4", hostname)
	if err != nil {
		return err
	}
	state.conn, err = net.DialTCP("tcp4", nil, &raddr)
	if err != nil {
		return err
	}
	sdl.Log("dialed: %s", hostname)
	return nil
}

func textbox(box mu.Rect, y c.Int, buf []byte, cursor *c.Int) {
	gui.PlaceNext(box, 0, y, 150, 16)
	gui.TextBox(buf, cursor)
}

func cstr(buf []byte) *c.Char { return c.Bitcast[*c.Char](&buf[0]) }

// setText fills a textbox buffer, cutting text that does not fit.
func setText(dst []byte, s string) {
	n := copy(dst[:len(dst)-1], s)
	dst[n] = 0
}
