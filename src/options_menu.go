package SDL

import "mbc/gui"

func (state *AppState) OptionsMenu() {
	if gui.Begin() != 0 {
		if gui.EscapePressed() {
			state.Screen = SCREEN_MAINMENU
		}
		if gui.BeginDirtWindow() != 0 {
			
			gui.EndWindow()
		}
		gui.End()
	}

}
