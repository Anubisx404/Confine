package main

import (
	"os"
	"os/exec"
	"strings"
)

func maybeDetachOwnConsole() {
}

func darwinBrowserCandidates(pref string) []string {
	chromium := "/Applications/Chromium.app/Contents/MacOS/Chromium"
	chrome := "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
	brave := "/Applications/Brave Browser.app/Contents/MacOS/Brave Browser"
	edge := "/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge"

	trimmed := strings.TrimSpace(pref)
	switch strings.ToLower(trimmed) {
	case "", "auto":
		return []string{chromium, chrome, brave, edge}
	case "chromium":
		return []string{chromium, chrome}
	case "chrome":
		return []string{chrome, chromium}
	case "brave":
		return []string{brave, chrome}
	case "edge", "msedge":
		return []string{edge}
	default:
		return []string{trimmed, chromium, chrome, brave, edge}
	}
}

func launchUI(url string, preferApp bool, browserPref string) (<-chan struct{}, func()) {
	if preferApp {
		for _, cand := range darwinBrowserCandidates(browserPref) {
			if info, err := os.Stat(cand); err == nil && !info.IsDir() {
				if doneCh, cleanup, ok := launchChromiumApp(cand, url); ok {
					return doneCh, cleanup
				}
			}
		}
	}
	_ = exec.Command("open", url).Start()
	return nil, func() {}
}
