package browser

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
)

const (
	pathVariable = "AGORA_BROWSER"
)

var namedBrowsers = []string{
	"google-chrome",
	"google-chrome-stable",
	"chromium",
	"chromium-browser",
}

var installedBrowsers = []string{
	"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
	"/Applications/Chromium.app/Contents/MacOS/Chromium",
}

func locate() string {
	if stated := os.Getenv(pathVariable); stated != "" {
		return stated
	}
	for _, named := range namedBrowsers {
		if found, err := exec.LookPath(named); err == nil {
			return found
		}
	}
	for _, path := range installedBrowsers {
		if executable(path) {
			return path
		}
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	for _, pattern := range []string{
		filepath.Join(home, ".cache", "ms-playwright", "chromium-*", "chrome-linux64", "chrome"),
		filepath.Join(home, ".cache", "ms-playwright", "chromium-*", "chrome-linux", "chrome"),
		filepath.Join(home, "Library", "Caches", "ms-playwright", "chromium-*", "chrome-mac*", "Google Chrome for Testing.app", "Contents", "MacOS", "Google Chrome for Testing"),
		filepath.Join(home, "Library", "Caches", "ms-playwright", "chromium-*", "chrome-mac*", "Chromium.app", "Contents", "MacOS", "Chromium"),
		filepath.Join(home, "Applications", "Google Chrome.app", "Contents", "MacOS", "Google Chrome"),
		filepath.Join(home, "Applications", "Chromium.app", "Contents", "MacOS", "Chromium"),
	} {
		matched, _ := filepath.Glob(pattern)
		for _, path := range slices.Backward(matched) {
			if executable(path) {
				return path
			}
		}
	}
	return ""
}

func executable(path string) bool {
	stated, err := os.Stat(path)
	return err == nil && !stated.IsDir() && stated.Mode().Perm()&0o111 != 0
}
