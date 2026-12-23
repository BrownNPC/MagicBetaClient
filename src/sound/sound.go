package sound

import (
	"mbc/asset"
	"mbc/sdl"
	mix "mbc/sdl/mixer"

	"solod.dev/so/c"
	"solod.dev/so/mem"
	"solod.dev/so/slices"
)

type SoundID int

const (
	RandomClick SoundID = iota
	WoodClick
	MAX_SOUNDS
)

type soundConfig struct {
	ID      asset.ID
	Preload bool // whether to load the sound into memory or to stream it.
}

func init_sound_paths_table() {
	sound_configs[RandomClick] = soundConfig{asset.Newsound_random_click, true}
	sound_configs[WoodClick] = soundConfig{asset.Newsound_random_wood_click, true}
}

var sound_configs [MAX_SOUNDS]soundConfig
var loaded_sound [MAX_SOUNDS]*mix.Audio

var mixer *mix.Mixer

func init() {
	init_sound_paths_table()
	if !mix.Init() {
		panic("failed to init SDL_mixer:" + sdl.GetErrorMsg())
	}
	spec := sdl.AudioSpec{Format: sdl.AUDIO_S16, Channels: 2, Freq: 22050}
	mixer = mix.CreateMixerDevice(sdl.AUDIO_DEVICE_DEFAULT_PLAYBACK, any(spec).(*mix.AudioSpec))
	if mixer == nil {
		panic("failed to init mixer device:" + sdl.GetErrorMsg())
	}

	// target format to convert the sounds into
	var target sdl.AudioSpec
	mix.GetMixerFormat(mixer, any(target).(*mix.AudioSpec))
	target.Channels = 1

	buf := slices.Make[byte](mem.System, 1024*128)
	defer slices.Free(mem.System, buf)
	// convert all the sounds
	convert_sounds(buf, target)
}

func convert_sounds(buf []byte, target sdl.AudioSpec) {
	for soundID := range SoundID(MAX_SOUNDS) {
		cfg := sound_configs[soundID]
		if !cfg.Preload {
			continue
		}
		// assetID := sound_asset_ids[soundCfg]
		io := asset.GetFile(cfg.ID, "rb")
		dec := mix.CreateAudioDecoder_IO(any(io).(*mix.IOStream), true, 0)
		if dec == nil {
			panic("failed to create audio decoder" + sdl.GetErrorMsg())
		}
		total := 0
		var n c.Int
		for total < len(buf) {
			n = mix.DecodeAudio(dec, &buf[0], c.Int(len(buf)), any(target).(*mix.AudioSpec))
			if n <= 0 {
				break
			}
			total += int(n)
		}
		mix.DestroyAudioDecoder(dec)
		if n < 0 || total == 0 || total == len(buf) {
			panic("sound cut off: the loaded sound was larger than what the buffer could hold.")
		}

		loaded_sound[soundID] =
			mix.LoadRawAudio(mixer, &buf[0], c.Size(total), any(target).(*mix.AudioSpec))
		if loaded_sound[soundID] == nil {
			c.Assert(loaded_sound[soundID] != nil, "loaded audio was nil")
		}
	}
}

// PlaySound: fire and forget
func PlaySound(s SoundID) {
	if sound_configs[s].Preload {
		mix.PlayAudio(mixer, loaded_sound[s])
	} else {
		// TODO: handle sounds that must be streamed from disk.
	}
}
