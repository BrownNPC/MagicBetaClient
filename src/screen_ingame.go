package SDL

import (
	"mbc/gfx"
	"mbc/gui"
	mu "mbc/gui/microui"
	"mbc/net/mc"
	"mbc/sdl"

	"solod.dev/so/bufio"
	"solod.dev/so/c"
	"solod.dev/so/mem"
	"solod.dev/so/net"
)

type Game struct {
	conn *net.TCPConn

	ConnectionState int

	// for packet decoder
	__decoder_memory [100 * 1024]byte
	DecoderArena     mem.Arena
	Decoder          mc.Decoder

	Clientbound mc.BufferedReader
	Serverbound bufio.Writer
}

func (g *Game) init(conn *net.TCPConn) {
	g.conn = conn
	g.Serverbound = bufio.NewWriter(mem.System, conn)
	g.Clientbound = mc.NewBufferedReader(mem.System, conn)
	g.DecoderArena = mem.NewArena(g.__decoder_memory[:])
}
func (g *Game) exit() {
	g.Serverbound.Free()
	g.Clientbound.Free()
	var errMsg = "nil"
	if err := g.conn.Close(); err != nil {
		errMsg = err.Error()
	}
	sdl.Log("closing socket, err=%s", errMsg)
}

const (
	ConnectionStateDisconnected = iota
	ConnectionStatePreLoginSend
	ConnectionStatePreLoginRecv
	ConnectionStateConnected
)

func (g *Game) UpdateAndRender() {
	if state.ConnectionError == nil && g.ConnectionState != ConnectionStateConnected {
		state.ConnectionError = g.DoHandshake()
	}
	gui.Begin()
	if g.ConnectionState != ConnectionStateConnected {
		if gui.BeginDirtWindow() != 0 {
			// draw handshake progress if no error
			if state.ConnectionError == nil {
				mu.DrawControlText(gui.Ctx, "Connecting", mu.NewRectGfx(gui.UI), mu.ColorText, mu.OptAligncenter)
				bar := mu.Rect{W: 100, H: 2}.
					Anchor2(gui.UI, 50, 52)
				mu.DrawRect(gui.Ctx, bar, mu.NewColorGfx(gfx.White))
				bar.W = c.Int(g.ConnectionState*100) / ConnectionStateConnected
				mu.DrawRect(gui.Ctx, bar, mu.NewColorGfx(gfx.Green))
			} else {
				// show error message
				mu.DrawControlText(gui.Ctx, state.ConnectionError.Error(), mu.NewRectGfx(gui.UI), mu.ColorText, mu.OptAligncenter)
			}
			gui.EndWindow()
		}
	}
	if gui.EscapePressed() {
		state.Screen = SCREEN_SERVERLIST
		g.exit()
	}
	gui.End()
}
func (g *Game) DoHandshake() error {
	switch g.ConnectionState {
	case ConnectionStateDisconnected:
		g.DecoderArena.Reset()
		err := mc.ServerboundPreLogin{
			Username: mc.String16(state.config.Username)}.
			Write(&g.Serverbound)
		if err != nil {
			return err
		}
		err = g.Serverbound.Flush()
		if err != nil {
			return err
		}
		g.ConnectionState++
	case ConnectionStatePreLoginSend:
		g.DecoderArena.Reset()
		g.Decoder = mc.NewDecoder(&g.DecoderArena, mc.PKT_PreLogin)

	}
	return nil
}
