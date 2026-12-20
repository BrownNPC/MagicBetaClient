package main

import (
	"archive/zip"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	manifestURL  = "https://piston-meta.mojang.com/mc/game/version_manifest_v2.json"
	resourcesURL = "https://resources.download.minecraft.net"
)

// Same selection as the shell script's `unzip` call.
var jarFiles = map[string]bool{
	"font.txt": true, "particles.png": true, "pack.png": true, "terrain.png": true,
}
var jarDirs = []string{
	"art/", "armor/", "environment/", "gui/", "item/", "misc/",
	"mob/", "terrain/", "font/", "title/", "lang/",
}

// Legacy sound folders to skip; only newsound/ is kept.
var skipAssetPrefixes = []string{"sound/", "sound3/"}

func wantedAsset(name string) bool {
	for _, p := range skipAssetPrefixes {
		if strings.HasPrefix(name, p) {
			return false
		}
	}
	return true
}

type versionManifest struct {
	Versions []struct {
		ID  string `json:"id"`
		URL string `json:"url"`
	} `json:"versions"`
}

type versionMeta struct {
	AssetIndex struct {
		URL string `json:"url"`
	} `json:"assetIndex"`
	Downloads struct {
		Client struct {
			URL  string `json:"url"`
			SHA1 string `json:"sha1"`
		} `json:"client"`
	} `json:"downloads"`
}

type assetIndex struct {
	Objects map[string]struct {
		Hash string `json:"hash"`
	} `json:"objects"`
}

var client = &http.Client{Timeout: 5 * time.Minute}

func fetch(url string) ([]byte, error) {
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	return io.ReadAll(resp.Body)
}

func fetchJSON(url string, v any) ([]byte, error) {
	data, err := fetch(url)
	if err != nil {
		return nil, err
	}
	return data, json.Unmarshal(data, v)
}

func sha1Hex(b []byte) string {
	s := sha1.Sum(b)
	return hex.EncodeToString(s[:])
}

func fileHasHash(p, want string) bool {
	f, err := os.Open(p)
	if err != nil {
		return false
	}
	defer f.Close()
	h := sha1.New()
	if _, err := io.Copy(h, f); err != nil {
		return false
	}
	return hex.EncodeToString(h.Sum(nil)) == want
}

func wanted(name string) bool {
	if jarFiles[name] {
		return true
	}
	for _, d := range jarDirs {
		if strings.HasPrefix(name, d) {
			return true
		}
	}
	return false
}

// safeJoin joins root and a relative name, refusing paths that escape root.
func safeJoin(root, name string) (string, bool) {
	dest := filepath.Join(root, filepath.FromSlash(path.Clean("/"+name)))
	return dest, strings.HasPrefix(dest, root+string(os.PathSeparator))
}

func extractJar(jarData []byte, root string) (int, error) {
	tmp, err := os.CreateTemp("", "client-*.jar")
	if err != nil {
		return 0, err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(jarData); err != nil {
		tmp.Close()
		return 0, err
	}
	tmp.Close()

	zr, err := zip.OpenReader(tmp.Name())
	if err != nil {
		return 0, err
	}
	defer zr.Close()

	count := 0
	for _, f := range zr.File {
		if f.FileInfo().IsDir() || !wanted(f.Name) {
			continue
		}
		dest, ok := safeJoin(root, f.Name)
		if !ok {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return count, err
		}
		rc, err := f.Open()
		if err != nil {
			return count, err
		}
		out, err := os.Create(dest)
		if err != nil {
			rc.Close()
			return count, err
		}
		_, err = io.Copy(out, rc)
		rc.Close()
		out.Close()
		if err != nil {
			return count, err
		}
		count++
	}
	return count, nil
}

func downloadAsset(url, dest, wantHash string) error {
	data, err := fetch(url)
	if err != nil {
		return err
	}
	if got := sha1Hex(data); got != wantHash {
		return fmt.Errorf("hash mismatch: got %s, want %s", got, wantHash)
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	tmp := dest + ".part"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, dest)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}

func main() {
	version := flag.String("version", "b1.7.3", "Minecraft version id")
	outDir := flag.String("out", "assets", "output directory")
	workers := flag.Int("workers", 8, "parallel asset downloads")
	flag.Parse()

	root, err := filepath.Abs(*outDir)
	if err != nil {
		fatal(err)
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		fatal(err)
	}

	// 1. version_manifest_v2.json
	fmt.Println("FETCH version_manifest_v2.json")
	var vm versionManifest
	if _, err := fetchJSON(manifestURL, &vm); err != nil {
		fatal(err)
	}
	var versionURL string
	for _, v := range vm.Versions {
		if v.ID == *version {
			versionURL = v.URL
			break
		}
	}
	if versionURL == "" {
		fatal(fmt.Errorf("version %q not found in manifest", *version))
	}

	// 2. <version>.json
	fmt.Printf("FETCH %s.json\n", *version)
	var meta versionMeta
	raw, err := fetchJSON(versionURL, &meta)
	if err != nil {
		fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, *version+".json"), raw, 0o644); err != nil {
		fatal(err)
	}

	// 3. assets.json
	fmt.Println("FETCH assets.json")
	var idx assetIndex
	raw, err = fetchJSON(meta.AssetIndex.URL, &idx)
	if err != nil {
		fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "assets.json"), raw, 0o644); err != nil {
		fatal(err)
	}

	// 4. client.jar -> extract textures etc., jar is not kept
	fmt.Println("FETCH client.jar")
	jar, err := fetch(meta.Downloads.Client.URL)
	if err != nil {
		fatal(err)
	}
	if want := meta.Downloads.Client.SHA1; want != "" && sha1Hex(jar) != want {
		fatal(fmt.Errorf("client.jar SHA-1 mismatch"))
	}
	n, err := extractJar(jar, root)
	if err != nil {
		fatal(err)
	}
	fmt.Printf("EXTRACTED %d files from client.jar\n", n)

	// 5. sound/music assets under their original paths (sound/ and sound3/ skipped)
	type job struct{ name, hash string }
	jobs := make(chan job)
	var done, failed atomic.Int64
	var wg sync.WaitGroup

	total := 0
	for name := range idx.Objects {
		if wantedAsset(name) {
			total++
		}
	}

	for i := 0; i < *workers; i++ {
		wg.Go(func() {
			for j := range jobs {
				dest, ok := safeJoin(root, j.name)
				if !ok {
					fmt.Fprintf(os.Stderr, "skipping unsafe path %q\n", j.name)
					failed.Add(1)
					continue
				}
				if !fileHasHash(dest, j.hash) {
					url := fmt.Sprintf("%s/%s/%s", resourcesURL, j.hash[:2], j.hash)
					var err error
					for attempt := 1; attempt <= 3; attempt++ {
						if err = downloadAsset(url, dest, j.hash); err == nil {
							break
						}
						time.Sleep(time.Duration(attempt) * time.Second)
					}
					if err != nil {
						fmt.Fprintf(os.Stderr, "FAILED %s: %v\n", j.name, err)
						failed.Add(1)
						continue
					}
				}
				fmt.Printf("[%d/%d] %s\n", done.Add(1), total, j.name)
			}
		})
	}
	for name, obj := range idx.Objects {
		if !wantedAsset(name) {
			continue
		}
		jobs <- job{name, obj.Hash}
	}
	close(jobs)
	wg.Wait()

	fmt.Printf("Done: %d assets ok, %d failed. Output: %s\n", done.Load(), failed.Load(), root)
	if failed.Load() > 0 {
		os.Exit(1)
	}
}
