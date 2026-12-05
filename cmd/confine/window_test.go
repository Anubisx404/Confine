package main

import (
	"slices"
	"strings"
	"testing"
)

func TestBuildChromiumAppArgsDisablesExtensionsAndAddons(t *testing.T) {
	chromeArgs := buildChromiumAppArgs(`C:\Program Files\Google\Chrome\Application\chrome.exe`, "http://127.0.0.1:8080", `C:\tmp\profile`)
	required := []string{
		"--app=http://127.0.0.1:8080",
		"--user-data-dir=C:\\tmp\\profile",
		"--no-first-run",
		"--no-default-browser-check",
		"--disable-extensions",
		"--disable-component-extensions-with-background-pages",
		"--disable-default-apps",
		"--disable-sync",
		"--disable-background-networking",
		"--disable-component-update",
	}
	for _, flag := range required {
		if !slices.Contains(chromeArgs, flag) {
			t.Fatalf("missing required flag %q in %v", flag, chromeArgs)
		}
	}
	for _, arg := range chromeArgs {
		if strings.Contains(arg, "msEdge") {
			t.Fatalf("unexpected Edge-specific feature flag for Chrome: %q", arg)
		}
	}

	edgeArgs := buildChromiumAppArgs(`C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe`, "http://127.0.0.1:8080", `C:\tmp\profile`)
	hasEdgeDisable := false
	for _, arg := range edgeArgs {
		if strings.HasPrefix(arg, "--disable-features=") && strings.Contains(arg, "msEdgeFirstRunExperience") && strings.Contains(arg, "msEdgeSidebarV2") {
			hasEdgeDisable = true
			break
		}
	}
	if !hasEdgeDisable {
		t.Fatalf("expected Edge-specific addon/sidebar feature disables in %v", edgeArgs)
	}
}
