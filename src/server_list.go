package SDL

import (
	"mbc/sdl"
	"solod.dev/so/bytes"
	"solod.dev/so/mem"
	"solod.dev/so/slices"
	"solod.dev/so/strings"
)

// Read and Write server list

const SERVERLIST_FILEPATH = "serverlist.txt"
const MAX_SERVERS_IN_LIST = 25

type ServerListData struct {
	// storage where the serverlist.txt file is stored
	storage *sdl.Storage
	// backing data, the strings below point into this
	file []byte

	ServerName [MAX_SERVERS_IN_LIST]string
	ServerIP   [MAX_SERVERS_IN_LIST]string
	// runs /login <password> on join
	ServerPassword [MAX_SERVERS_IN_LIST]string
}

// init loads serverlist.txt from storage, creating it first if it doesn't exist.
func (d *ServerListData) init(storage *sdl.Storage) {
	d.storage = storage

	size, ok := storage.GetFileSize(SERVERLIST_FILEPATH)
	if !ok {
		// Sync creates the file, then calls init again to load it.
		d.Sync()
		return
	}

	file := slices.Make[byte](mem.System, int(size))
	if !storage.ReadFile(file, SERVERLIST_FILEPATH) {
		msg := "could not read serverlist.txt: " + sdl.GetErrorMsg()
		panic(msg)
	}

	// Every string is reassigned below, so the old buffer can go.
	slices.Free(mem.System, d.file)
	d.file = file

	rest := file
	for serverIdx := range MAX_SERVERS_IN_LIST {
		for field := range 3 {
			lineBytes := rest
			if idx := bytes.IndexByte(rest, '\n'); idx > -1 {
				lineBytes = rest[:idx]
				rest = rest[idx+1:] // slide window
			} else {
				rest = rest[len(rest):]
			}

			// Missing lines become empty strings.
			line := strings.TrimSpace(string(lineBytes))

			switch field {
			case 0:
				d.ServerName[serverIdx] = line
			case 1:
				d.ServerIP[serverIdx] = line
			case 2:
				d.ServerPassword[serverIdx] = line
			}
		}
	}
}

// Sync writes every entry to serverlist.txt, then reloads the file.
func (d *ServerListData) Sync() {
	fileSize := 0
	for i := range MAX_SERVERS_IN_LIST {
		fileSize += len(d.ServerName[i]) +
			len(d.ServerIP[i]) +
			len(d.ServerPassword[i]) +
			3 // 3 newlines
	}

	// A separate buffer, because the strings may still point into d.file.
	out := slices.Make[byte](mem.System, fileSize)
	sb := strings.FixedBuilder(out)
	for i := range MAX_SERVERS_IN_LIST {
		sb.WriteString(d.ServerName[i])
		sb.WriteByte('\n')
		sb.WriteString(d.ServerIP[i])
		sb.WriteByte('\n')
		sb.WriteString(d.ServerPassword[i])
		sb.WriteByte('\n')
	}

	if !d.storage.WriteFile(out, SERVERLIST_FILEPATH) {
		msg := "could not save serverlist.txt: " + sdl.GetErrorMsg()
		panic(msg)
	}
	slices.Free(mem.System, out)

	d.init(d.storage)
}
