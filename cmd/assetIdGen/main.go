package main

import (
	"bytes"
	_ "embed"
	"flag"
	"fmt"
	"go/token"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"text/template"
	"unicode"
	"unicode/utf8"
)

//go:embed asset_id.go.tmpl
var assetTemplate string

var allowedExts = []string{".png", ".ogg"}

type Asset struct {
	Name, Path string
}

type templateData struct {
	Package string
	Total   int
	Assets []Asset
}

func main() {
	log.SetFlags(0)
	assetsDir := flag.String("assets", "assets", "path to the assets directory")
	outFile := flag.String("out", "asset_id.go", "path of the generated output file")
	pkgName := flag.String("pkg", "assets", "package name of the generated file")
	flag.Parse()

	if err := run(*assetsDir, *outFile, *pkgName); err != nil {
		log.Fatalf("assetIDgen: %v", err)
	}
}

func run(assetsDir, outFile, pkgName string) error {
	if !token.IsIdentifier(pkgName) || token.IsKeyword(pkgName) {
		return fmt.Errorf("invalid package name %q", pkgName)
	}

	assets, err := collectAssets(assetsDir)
	if err != nil {
		return fmt.Errorf("scanning %q: %w", assetsDir, err)
	}

	tmpl, err := template.New("asset_id").Parse(assetTemplate)
	if err != nil {
		return fmt.Errorf("parsing template: %w", err)
	}

	// Render to memory first so a template error never leaves a truncated file.
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, templateData{Package: pkgName, Total: len(assets), Assets: assets}); err != nil {
		return fmt.Errorf("executing template: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(outFile), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(outFile, buf.Bytes(), 0o644); err != nil {
		return err
	}

	fmt.Printf("wrote %d assets to %s\n", len(assets), outFile)
	return nil
}

// collectAssets walks root and returns every file with an allowed extension.
// Asset.Path is slash-separated and relative to root, with a leading "/".
func collectAssets(root string) ([]Asset, error) {
	var assets []Asset
	seen := map[string]string{} // asset name -> path, to catch collisions

	err := fs.WalkDir(os.DirFS(root), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		ext := filepath.Ext(p)
		if !slices.Contains(allowedExts, strings.ToLower(ext)) {
			return nil
		}

		name := toAssetID(strings.TrimSuffix(p, ext))
		path := "/" + p
		if other, dup := seen[name]; dup {
			return fmt.Errorf("asset ID %q is produced by both %q and %q", name, other, path)
		}
		seen[name] = path
		assets = append(assets, Asset{Name: name, Path: path})
		return nil
	})
	return assets, err
}

// toAssetID turns "sprites/player idle" into "Sprites_player_idle".
// The input is a slash-separated path without extension.
func toAssetID(path string) string {
	path = strings.ReplaceAll(path, " ", "_")
	parts := slices.DeleteFunc(strings.Split(path, "/"), func(s string) bool { return s == "" })
	if len(parts) > 0 {
		parts[0] = uppercaseFirst(parts[0])
	}
	return strings.Join(parts, "_")
}

func uppercaseFirst(s string) string {
	r, size := utf8.DecodeRuneInString(s)
	if size == 0 {
		return s
	}
	return string(unicode.ToUpper(r)) + s[size:]
}
