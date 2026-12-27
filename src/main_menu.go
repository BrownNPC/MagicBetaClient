package SDL

import (
	"mbc/gui"
	mu "mbc/gui/microui"

	"solod.dev/so/c"
)

var (
	showConfirmQuitModal bool
)

func (state *AppState) MainMenu() {
	if gui.Begin() != 0 {
		if gui.BeginDirtWindow() != 0 {
			gui.MinecraftLogo(state.SplashText)

			menu := mu.Rect{W: 200,
				// H: 3 buttons * 20px + 2 gaps of 4px
				H: (3*20 + 2*4)}.
				Anchor2(gui.UI, 50, 55)

			mu.LayoutSetNext(gui.Ctx, menu, 0)
			mu.LayoutBeginColumn(gui.Ctx)
			var width c.Int = -1
			mu.LayoutRow(gui.Ctx, 1, &width, 20)

			if gui.Button("Join Server", 0) {
				state.editor.load(&state.serverlist, state.editor.selected)
				state.Screen = SCREEN_SERVERLIST
			}
			if gui.Button("Options", mu.OptNointeract) {
				state.Screen = SCREEN_OPTIONS
			}
			if gui.Button("Quit", 0) {
				showConfirmQuitModal = true
			}
			mu.LayoutEndColumn(gui.Ctx)

			gui.EndWindow()
		}
		if showConfirmQuitModal && gui.BeginModal("Quit game?", 200, 60) {
			var cols [2]c.Int = [2]c.Int{90, -1}
			mu.LayoutRow(gui.Ctx, 2, &cols[0], 20)

			if gui.Button("No", 0) || gui.EscapePressed() {
				showConfirmQuitModal = false
			}
			if gui.Button("Yes", 0) {
				state.ShouldQuit = true
			}
			gui.EndModal()
		}
		gui.End()
	}
}
