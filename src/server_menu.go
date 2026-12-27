package SDL

import (
	"mbc/gui"
	mu "mbc/gui/microui"

	"solod.dev/so/c"
	"solod.dev/so/strconv"
	"solod.dev/so/strings"
)

const serversPerPage = 5

// ServerEditor holds the page, the selected server and its unsaved edits.
type ServerEditor struct {
	page     int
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

			gui.PlaceNext(box, 0, 0, 300, 12)
			mu.DrawControlText(gui.Ctx, "Select Server", mu.LayoutNext(gui.Ctx), mu.ColorText, mu.OptAligncenter)

			// left side: the servers on this page
			for i := range serversPerPage {
				idx := ed.page*serversPerPage + i
				y := c.Int(16 + i*24)

				label := list.ServerName[idx]
				if label == "" {
					label = list.ServerIP[idx]
				}
				if label == "" {
					label = "[EMPTY]"
				}
				if idx == ed.selected {
					outline := mu.NewRect(box.X-1, box.Y+y-1, 132, 22)
					mu.DrawBox(gui.Ctx, outline, mu.NewColor(255, 255, 255, 255))
				}

				// labels repeat, so the index keeps each button distinct
				key := c.Int(idx)
				mu.PushId(gui.Ctx, &key, 4)
				gui.PlaceNext(box, 0, y, 130, 20)
				if gui.Button(label, 0) {
					ed.load(list, idx)
				}
				mu.PopId(gui.Ctx)
			}

			// pager
			pageCount := (MAX_SERVERS_IN_LIST + serversPerPage - 1) / serversPerPage

			var prevOpt, nextOpt c.Int
			if ed.page == 0 {
				prevOpt = mu.OptNointeract
			}
			if ed.page == pageCount-1 {
				nextOpt = mu.OptNointeract
			}

			gui.PlaceNext(box, 0, 136, 40, 20)
			if gui.Button("Prev", prevOpt) {
				ed.page--
			}

			var text [32]byte // zeroed, so the string stays null terminated
			var num [strconv.MaxIntBase10Len]byte
			sb := strings.FixedBuilder(text[:])
			sb.WriteString("Page ")
			sb.WriteString(strconv.Itoa(num[:], ed.page+1))
			sb.WriteByte('/')
			sb.WriteString(strconv.Itoa(num[:], pageCount))
			gui.PlaceNext(box, 40, 136, 50, 20)
			mu.DrawControlText(gui.Ctx, sb.String(), mu.LayoutNext(gui.Ctx), mu.ColorText, mu.OptAligncenter)

			gui.PlaceNext(box, 90, 136, 40, 20)
			if gui.Button("Next", nextOpt) {
				ed.page++
			}

			// right side: edit the selected server
			gui.PlaceNext(box, 145, 16, 155, 10)
			mu.Label(gui.Ctx, "Name")
			textbox(box, 26, ed.name[:], &ed.nameCursor)

			gui.PlaceNext(box, 145, 46, 155, 10)
			mu.Label(gui.Ctx, "Address")
			textbox(box, 56, ed.address[:], &ed.addressCursor)

			gui.PlaceNext(box, 145, 76, 155, 10)
			mu.Label(gui.Ctx, "Password")
			textbox(box, 86, ed.password[:], &ed.passwordCursor)

			gui.PlaceNext(box, 145, 112, 75, 20)
			if gui.Button("Save", 0) {
				ed.save(list)
			}

			var joinOpt c.Int
			if ed.address[0] == 0 {
				joinOpt = mu.OptNointeract
			}
			gui.PlaceNext(box, 225, 112, 75, 20)
			if gui.Button("Join", joinOpt) {
				println("join", c.String(cstr(ed.address[:])))
			}

			gui.PlaceNext(box, 50, 172, 200, 20)
			if gui.Button("Back", 0) || gui.EscapePressed() {
				state.Screen = SCREEN_MAINMENU
			}

			gui.EndWindow()
		}
		gui.End()
	}
}

func textbox(box mu.Rect, y c.Int, buf []byte, cursor *c.Int) {
	gui.PlaceNext(box, 145, y, 155, 16)
	mu.TextboxEx(gui.Ctx, cstr(buf), c.Int(len(buf)), cursor, 0)
}

func cstr(buf []byte) *c.Char { return c.Bitcast[*c.Char](&buf[0]) }

// setText fills a textbox buffer, cutting text that does not fit.
func setText(dst []byte, s string) {
	n := copy(dst[:len(dst)-1], s)
	dst[n] = 0
}
