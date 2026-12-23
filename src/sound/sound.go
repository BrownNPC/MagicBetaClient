package sound

import (
	"mbc/asset"
	"mbc/sdl"
	mix "mbc/sdl/mixer"
)

type SoundID int

const (
	RandomClick SoundID = iota
	MAX_SOUNDS
)

var sound_paths [MAX_SOUNDS]asset.ID

var mixer *mix.Mixer

func init() {
	init_sound_paths_table()
	if !mix.Init() {
		panic(sdl.GetErrorMsg())
	}
	spec := sdl.AudioSpec{Format: sdl.AUDIO_S16, Channels: 2, Freq: 11025}
	mixer = mix.CreateMixerDevice(sdl.AUDIO_DEVICE_DEFAULT_PLAYBACK, any(spec).(*mix.AudioSpec))

}

func PlaySound(s SoundID) {

}

func init_sound_paths_table() {
	sound_paths[RandomClick] = asset.Newsound_random_click
}
