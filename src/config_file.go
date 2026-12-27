package SDL

import (
	"mbc/sdl"
	"solod.dev/so/bytes"
	"solod.dev/so/mem"
	"solod.dev/so/slices"
	"solod.dev/so/strconv"
	"solod.dev/so/strings"
)

// Read and Write the config file, one "key=value" per line.
// Missing keys get their defaults and unknown keys are ignored.

const CONFIG_FILEPATH = "config.txt"

type ConfigData struct {
	// storage where the config.txt file is stored
	storage *sdl.Storage
	// backing data, the string settings point into this
	file []byte
	// output buffer and its size, only used by Sync
	out  []byte
	size int
	// true: settings() reads from file. false: it writes to out.
	loading bool

	Fullscreen bool
	Username   string
}

// settings lists every setting once: key, field, default.
// To add one: declare the field above and add one line here.
func (c *ConfigData) settings() {
	c.flag("fullscreen", &c.Fullscreen, false)
	c.str("username", &c.Username, "MagicBetaClient")
}

func (c *ConfigData) str(key string, field *string, def string) {
	if !c.loading {
		c.put(key, *field)
		return
	}
	*field = def
	if value, ok := c.find(key); ok {
		*field = value
	}
}

func (c *ConfigData) num(key string, field *int, def int) {
	if !c.loading {
		var digits [20]byte // fits any int
		c.put(key, strconv.Itoa(digits[:], *field))
		return
	}
	*field = def
	if value, ok := c.find(key); ok {
		// a bad number keeps the default
		if n, err := strconv.Atoi(value); err == nil {
			*field = n
		}
	}
}

func (c *ConfigData) flag(key string, field *bool, def bool) {
	if !c.loading {
		value := "false"
		if *field {
			value = "true"
		}
		c.put(key, value)
		return
	}
	*field = def
	if value, ok := c.find(key); ok {
		*field = value == "true"
	}
}

// find returns the value stored for key. It points into c.file.
func (c *ConfigData) find(key string) (string, bool) {
	rest := c.file
	for len(rest) > 0 {
		line := rest
		if idx := bytes.IndexByte(rest, '\n'); idx > -1 {
			line = rest[:idx]
			rest = rest[idx+1:] // slide window
		} else {
			rest = rest[len(rest):]
		}

		eq := bytes.IndexByte(line, '=')
		if eq > -1 && strings.TrimSpace(string(line[:eq])) == key {
			return strings.TrimSpace(string(line[eq+1:])), true
		}
	}
	return "", false
}

// put adds one line to c.out. With no buffer yet, it only counts the size.
func (c *ConfigData) put(key string, value string) {
	if cap(c.out) == 0 {
		c.size += len(key) + len(value) + 2 // '=' and '\n'
		return
	}
	c.out = append(c.out, key...)
	c.out = append(c.out, '=')
	c.out = append(c.out, value...)
	c.out = append(c.out, '\n')
}

// init loads config.txt from storage, creating it first if it doesn't exist.
func (c *ConfigData) init(storage *sdl.Storage) {
	c.storage = storage

	size, ok := storage.GetFileSize(CONFIG_FILEPATH)
	if ok {
		file := slices.Make[byte](mem.System, int(size))
		if !storage.ReadFile(file, CONFIG_FILEPATH) {
			msg := "could not read config.txt: " + sdl.GetErrorMsg()
			panic(msg)
		}
		slices.Free(mem.System, c.file)
		c.file = file
	}

	c.loading = true
	c.settings()

	if !ok {
		// Sync creates the file, then calls init again to load it.
		c.Sync()
	}
}

// Sync writes every setting to config.txt, then reloads the file.
func (c *ConfigData) Sync() {
	c.loading = false

	// first pass: count the bytes
	c.out = nil
	c.size = 0
	c.settings()

	// second pass: write them
	buf := slices.MakeCap[byte](mem.System, 0, c.size)
	c.out = buf
	c.settings()

	if !c.storage.WriteFile(c.out, CONFIG_FILEPATH) {
		msg := "could not save config.txt: " + sdl.GetErrorMsg()
		panic(msg)
	}
	slices.Free(mem.System, buf)
	c.out = nil

	c.init(c.storage)
}
