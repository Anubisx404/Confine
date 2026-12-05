package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestResolveWindowsBrowserOrder(t *testing.T) {
	env := map[string]string{
		"ProgramFiles":      `C:\Program Files`,
		"ProgramFiles(x86)": `C:\Program Files (x86)`,
		"LocalAppData":      `C:\Users\Test\AppData\Local`,
	}
	chromiumExe := filepath.Join(env["LocalAppData"], "Chromium", "Application", "chrome.exe")
	chromeExe := filepath.Join(env["ProgramFiles"], "Google", "Chrome", "Application", "chrome.exe")
	braveExe := filepath.Join(env["ProgramFiles"], "BraveSoftware", "Brave-Browser", "Application", "brave.exe")
	pwExe := filepath.Join(env["LocalAppData"], "ms-playwright", "chromium-1255", "chrome-win64", "chrome.exe")
	edgeExe := filepath.Join(env["ProgramFiles(x86)"], "Microsoft", "Edge", "Application", "msedge.exe")

	noPath := func(string) (string, error) { return "", errors.New("not found") }
	withFiles := func(existing ...string) func(string) bool {
		set := make(map[string]bool, len(existing))
		for _, p := range existing {
			set[strings.ToLower(p)] = true
		}
		return func(p string) bool { return set[strings.ToLower(p)] }
	}
	pwFinder := func(string) []string { return []string{pwExe} }

	if got := resolveWindowsBrowser("", env, withFiles(chromiumExe, chromeExe, braveExe, pwExe, edgeExe), noPath, pwFinder); got != chromiumExe {
		t.Fatalf("auto with all installed = %q, want standalone Chromium %q", got, chromiumExe)
	}
	if got := resolveWindowsBrowser("", env, withFiles(chromeExe, pwExe, edgeExe), noPath, pwFinder); got != chromeExe {
		t.Fatalf("auto with Chrome+Playwright+Edge = %q, want Chrome %q", got, chromeExe)
	}
	if got := resolveWindowsBrowser("chromium", env, withFiles(chromeExe, pwExe, edgeExe), noPath, pwFinder); got != pwExe {
		t.Fatalf("pref=chromium with Playwright+Chrome = %q, want Playwright Chromium %q", got, pwExe)
	}
	if got := resolveWindowsBrowser("", env, withFiles(pwExe, edgeExe), noPath, pwFinder); got != pwExe {
		t.Fatalf("auto with Playwright+Edge = %q, want Playwright Chromium %q", got, pwExe)
	}
	if got := resolveWindowsBrowser("", env, withFiles(edgeExe), noPath, nil); got != edgeExe {
		t.Fatalf("auto with Edge only = %q, want Edge %q", got, edgeExe)
	}
	if got := resolveWindowsBrowser("edge", env, withFiles(chromeExe, edgeExe), noPath, pwFinder); got != edgeExe {
		t.Fatalf("pref=edge = %q, want Edge %q", got, edgeExe)
	}

	customExe := `D:\Apps\Chromium\chrome.exe`
	if got := resolveWindowsBrowser(customExe, env, withFiles(customExe, edgeExe), noPath, nil); got != customExe {
		t.Fatalf("pref=custom path = %q, want %q", got, customExe)
	}
}

func TestFindPlaywrightChromiumExecutablesOrder(t *testing.T) {
	root := t.TempDir()
	oldExe := filepath.Join(root, "ms-playwright", "chromium-1200", "chrome-win64", "chrome.exe")
	newExe := filepath.Join(root, "ms-playwright", "chromium-1255", "chrome-win64", "chrome.exe")
	for _, p := range []string{oldExe, newExe} {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", p, err)
		}
		if err := os.WriteFile(p, []byte("exe"), 0o644); err != nil {
			t.Fatalf("write %s: %v", p, err)
		}
	}
	found := findPlaywrightChromiumExecutables(root)
	if len(found) != 2 || found[0] != newExe || found[1] != oldExe {
		t.Fatalf("findPlaywrightChromiumExecutables = %v, want [%q %q]", found, newExe, oldExe)
	}
}
