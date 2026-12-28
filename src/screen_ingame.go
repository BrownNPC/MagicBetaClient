package SDL

import (
	"mbc/gfx"
	"mbc/gui"
	mu "mbc/gui/microui"
	"mbc/net/mc"
	"mbc/sdl"

	"solod.dev/so/bufio"
	"solod.dev/so/c"
	"solod.dev/so/errors"
	"solod.dev/so/mem"
	"solod.dev/so/net"
	"solod.dev/so/time"
)

type Game struct {
	conn *net.TCPConn

	ConnectionState int

	// for packet decoder
	__decoder_memory [100 * 1024]byte
	DecoderArena     mem.Arena
	Decoder          mc.Decoder
	packetID         mc.PacketID // of the packet being decoded

	Clientbound mc.BufferedReader
	Serverbound bufio.Writer

	// sent by the server on login
	EntityID  int32
	WorldSeed int64
	Dimension uint8

	// set along with ErrKicked, lives in DecoderArena
	KickReason mc.String16
}

func (g *Game) init(conn *net.TCPConn) {
	g.conn = conn
	g.Serverbound = bufio.NewWriter(mem.System, conn)
	g.Clientbound = mc.NewBufferedReader(mem.System, conn)
	g.DecoderArena = mem.NewArena(g.__decoder_memory[:])
	g.Decoder = nil
	g.ConnectionState = ConnectionStateDisconnected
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

// DoHandshake goes through these in order.
const (
	ConnectionStateDisconnected = iota
	ConnectionStatePreLoginSend
	ConnectionStatePreLoginRecv
	ConnectionStateLoginSend
	ConnectionStateLoginRecv
	ConnectionStateConnected
)

var ErrOnlineModeUnsupported error = errors.New("Only offline mode servers are supported as of now")
var ErrUnexpectedPacket error = errors.New("Unexpected packet from server")
var ErrKicked error = errors.New("Kicked by server")

func (g *Game) UpdateAndRender() {
	if state.ConnectionError == nil && g.ConnectionState != ConnectionStateConnected {
		state.ConnectionError = g.DoHandshake()
	}
	gui.Begin()
	if g.ConnectionState != ConnectionStateConnected {
		if gui.BeginDirtWindow() != 0 {
			// draw handshake progress if no error
			if state.ConnectionError == nil {
				gui.BeginCenteredContainer("Message")
				width := c.Int(gui.UI.W)
				mu.LayoutRow(gui.Ctx, 1, &width, 20)
				gui.Text("Connecting", gfx.White, mu.OptAligncenter)
				Progressbar := mu.Rect{W: 100, H: 2}.Anchor(
					mu.GetCurrentContainer(gui.Ctx).Rect, 50, 100,
				)
				mu.DrawRect(gui.Ctx, Progressbar, mu.NewColorGfx(gfx.White))
				Progressbar.W = c.Int(g.ConnectionState*100) / ConnectionStateConnected
				mu.DrawRect(gui.Ctx, Progressbar, mu.NewColorGfx(gfx.Green))
				gui.EndCenteredContainer()
			} else {
				// show error message, or the server's reason for a kick
				message := state.ConnectionError.Error()
				if state.ConnectionError == ErrKicked {
					message = string(g.KickReason)
				}
				gui.BeginCenteredContainer("Message")
				width := c.Int(gui.UI.W)
				mu.LayoutRow(gui.Ctx, 1, &width, 20)
				gui.Text("Disconnected", gfx.White, mu.OptAligncenter|mu.OptNoframe)
				gui.Text(message, gfx.Gray, mu.OptAligncenter|mu.OptNoframe)
				gui.EndCenteredContainer()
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

// DoHandshake does at most one step of logging in, without blocking.
func (g *Game) DoHandshake() error {
	switch g.ConnectionState {
	case ConnectionStateDisconnected:
		// nothing to do, the socket is already open
	case ConnectionStatePreLoginSend:
		g.DecoderArena.Reset()
		pkt := mc.ServerboundPreLogin{Username: mc.String16(state.config.Username)}
		if err := pkt.Write(&g.Serverbound); err != nil {
			return err
		}
		g.Decoder = nil
	case ConnectionStatePreLoginRecv:
		ok, err := g.receive(mc.PKT_PreLogin)
		if !ok {
			return err
		}
		// an offline mode server sends "-" instead of a hash
		resp := g.Decoder.(*mc.ClientboundPreLogin)
		if len(resp.ConnectionHash) == 0 || resp.ConnectionHash[0] != '-' {
			return ErrOnlineModeUnsupported
		}
	case ConnectionStateLoginSend:
		pkt := mc.ServerboundLogin{
			ProtocolVersion: 14,
			Username:        mc.String16(state.config.Username),
		}
		if err := pkt.Write(&g.Serverbound); err != nil {
			return err
		}
		g.Decoder = nil
	case ConnectionStateLoginRecv:
		ok, err := g.receive(mc.PKT_Login)
		if !ok {
			return err
		}
		resp := g.Decoder.(*mc.ClientboundLogin)
		g.EntityID = resp.EntityID
		g.WorldSeed = resp.WorldSeed
		g.Dimension = resp.Dimension
		sdl.Log("logged in")
	}
	g.ConnectionState++
	return g.Serverbound.Flush()
}

// receive reads the next packet into g.Decoder. It must be a want packet.
// It returns (false, nil) while the packet is still arriving, so call it again
// on the next frame.
func (g *Game) receive(want mc.PacketID) (bool, error) {
	// only reads get a deadline, so that they return at once
	g.conn.SetReadDeadline(time.Now().Add(time.Millisecond))

	if g.Decoder == nil {
		// decoders read the body only: take the packet id first
		var id byte
		if !g.Clientbound.ReadUint8(&id) {
			return false, ignoreTimeout(g.Clientbound.Err())
		}
		if id == mc.PKT_KeepAlive { // has no body
			return false, nil
		}
		// the server can kick us at any point
		if id != want && id != mc.PKT_Disconnect {
			return false, ErrUnexpectedPacket
		}
		g.packetID = id
		g.Decoder = mc.NewDecoder(&g.DecoderArena, id)
	}

	ok, err := g.Decoder.Step(&g.DecoderArena, &g.Clientbound)
	if !ok {
		return false, ignoreTimeout(err)
	}
	if g.packetID == mc.PKT_Disconnect {
		kick := g.Decoder.(*mc.PacketDisconnect)
		g.KickReason = kick.Reason
		return false, ErrKicked
	}
	return true, nil
}

// a read timing out only means the data is not here yet
func ignoreTimeout(err error) error {
	if err == net.ErrTimeout {
		return nil
	}
	return err
}
