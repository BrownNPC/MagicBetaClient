package main

import (
	"bytes"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	transpileDir = "transpiled"
	tmpDir       = "transpiled.tmp"
)

var (
	Target      = flag.String("target", "native", "psp | psp-vendored | native | native-vendored")
	Release     = flag.Bool("release", false, "release build")
	Ninja       = flag.Bool("ninja", false, "use ninja")
	Sanitize    = flag.Bool("sanitize", false, "ASAN + UBSAN")
	Ccache      = flag.Bool("ccache", false, "use ccache")
	LTO         = flag.Bool("lto", false, "enable LTO (release only, slow link)")
	Tracy       = flag.Bool("tracy", false, "enable Tracy profiler")
	Reconfigure = flag.Bool("reconfigure", false, "force a CMake configure")
	Run         = flag.Bool("run", false, "Also run the built binary.")
)

type targetCfg struct{ cmake, sdl, mixer string }

var targets = map[string]targetCfg{
	"psp":             {"psp-cmake", "OFF", "ON"},
	"psp-vendored":    {"psp-cmake", "ON", "ON"},
	"native":          {"cmake", "OFF", "OFF"},
	"native-vendored": {"cmake", "ON", "ON"},
}

func main() {
	flag.Parse()
	cfg, ok := targets[*Target]
	if !ok {
		fmt.Println("unknown target:", *Target)
		os.Exit(1)
	}
	buildType := "Debug"
	if *Release {
		buildType = "Release"
	}

	// 1. Translate to a temp dir, then copy only files whose content changed.
	os.RemoveAll(tmpDir)
	if !Command("so", "translate", "-o", tmpDir, "src") {
		os.Exit(1)
	}
	if err := syncDir(tmpDir, transpileDir); err != nil {
		fmt.Println("sync failed:", err)
		os.Exit(1)
	}
	os.RemoveAll(tmpDir)

	// 2. One build dir per configuration.
	buildDir := "./_build-" + *Target + "-" + strings.ToLower(buildType)
	if *Sanitize {
		buildDir += "-san"
	}
	if *LTO {
		buildDir += "-lto"
	}
	if *Tracy {
		buildDir += "-tracy"
	}

	// 3. Configure only when needed.
	if _, err := os.Stat(filepath.Join(buildDir, "CMakeCache.txt")); err != nil || *Reconfigure {
		args := []string{
			"-B", buildDir,
			"-DUSE_VENDORED_SDL3=" + cfg.sdl,
			"-DUSE_VENDORED_MIXER=" + cfg.mixer,
			"-DCMAKE_BUILD_TYPE=" + buildType,
		}
		if *Ninja {
			args = append(args, "-G", "Ninja")
		}
		if *Ccache {
			args = append(args, "-DCMAKE_C_COMPILER_LAUNCHER=ccache")
		}
		if *Sanitize {
			args = append(args, "-DSANITIZE=ON")
		}
		if *LTO {
			args = append(args, "-DENABLE_LTO=ON")
		}
		if *Tracy {
			args = append(args, "-DTRACY_ENABLE=ON")
		}
		if !Command(cfg.cmake, args...) {
			os.Exit(1)
		}
	}

	if !Command("cmake", "--build", buildDir, "--parallel") {
		os.Exit(1)
	}
	if *Run {
		Command(filepath.Join(buildDir, "MagicBetaClient"))
	}
}

// syncDir makes dst identical to src, touching only files whose bytes differ.
func syncDir(src, dst string) error {
	seen := map[string]bool{}
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		out := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(out, 0o755)
		}
		seen[out] = true
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if old, err := os.ReadFile(out); err == nil && bytes.Equal(old, data) {
			return nil
		}
		return os.WriteFile(out, data, 0o644)
	})
	if err != nil {
		return err
	}
	return filepath.WalkDir(dst, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && !seen[p] {
			return os.Remove(p)
		}
		return err
	})
}

func Command(e string, args ...string) bool {
	cmd := exec.Command(e, args...)
	fmt.Println("RUNNING:", cmd.String())
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run() == nil
}
