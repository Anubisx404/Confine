package main

import (
	"os/exec"
	"strings"
)

func maybeDetachOwnConsole() {
}

func linuxBrowserCandidates(pref string) []string {
	trimmed := strings.TrimSpace(pref)
	switch strings.ToLower(trimmed) {
	case "", "auto":
		return []string{"chromium", "chromium-browser", "google-chrome", "brave-browser", "microsoft-edge"}
	case "chromium":
		return []string{"chromium", "chromium-browser", "google-chrome"}
	case "chrome":
		return []string{"google-chrome", "chromium", "chromium-browser"}
	case "brave":
		return []string{"brave-browser", "chromium", "google-chrome"}
	case "edge", "msedge":
		return []string{"microsoft-edge"}
	default:
		return []string{trimmed, "chromium", "chromium-browser", "google-chrome", "brave-browser", "microsoft-edge"}
	}
}

func launchUI(url string, preferApp bool, browserPref string) (<-chan struct{}, func()) {
	if preferApp {
		for _, bin := range linuxBrowserCandidates(browserPref) {
			if appExe, err := exec.LookPath(bin); err == nil {
				if doneCh, cleanup, ok := launchChromiumApp(appExe, url); ok {
					return doneCh, cleanup
				}
			}
		}
	}

	_ = exec.Command("xdg-open", url).Start()
	return nil, func() {}
}
