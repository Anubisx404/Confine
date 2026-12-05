package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

func maybeDetachOwnConsole() {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	getConsoleProcessList := kernel32.NewProc("GetConsoleProcessList")
	freeConsole := kernel32.NewProc("FreeConsole")
	if getConsoleProcessList.Find() != nil || freeConsole.Find() != nil {
		return
	}
	var pids [2]uint32
	count, _, _ := getConsoleProcessList.Call(uintptr(unsafe.Pointer(&pids[0])), 2)
	if count == 1 {
		_, _, _ = freeConsole.Call()
	}
}

func isExecutableFile(p string) bool {
	if strings.TrimSpace(p) == "" {
		return false
	}
	info, err := os.Stat(p)
	return err == nil && !info.IsDir()
}

func findPlaywrightChromiumExecutables(localAppData string) []string {
	if strings.TrimSpace(localAppData) == "" {
		return nil
	}
	root := filepath.Join(localAppData, "ms-playwright")
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil
	}
	type revEntry struct {
		rev  int
		name string
		path string
	}
	found := make([]revEntry, 0, 4)
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasPrefix(name, "chromium-") {
			continue
		}
		revStr := strings.TrimPrefix(name, "chromium-")
		rev, _ := strconv.Atoi(revStr)
		for _, sub := range []string{
			filepath.Join(root, name, "chrome-win64", "chrome.exe"),
			filepath.Join(root, name, "chrome-win", "chrome.exe"),
		} {
			if isExecutableFile(sub) {
				found = append(found, revEntry{rev: rev, name: name, path: sub})
				break
			}
		}
	}
	sort.Slice(found, func(i, j int) bool {
		if found[i].rev != found[j].rev {
			return found[i].rev > found[j].rev
		}
		return found[i].name > found[j].name
	})
	out := make([]string, len(found))
	for i, item := range found {
		out[i] = item.path
	}
	return out
}

func resolveWindowsBrowser(
	pref string,
	env map[string]string,
	fileExists func(string) bool,
	lookPath func(string) (string, error),
	playwrightFinder func(string) []string,
) string {
	joinIfSet := func(envKey string, parts ...string) string {
		base := strings.TrimSpace(env[envKey])
		if base == "" {
			return ""
		}
		all := append([]string{base}, parts...)
		return filepath.Join(all...)
	}

	firstExisting := func(paths ...string) string {
		for _, p := range paths {
			if p != "" && fileExists(p) {
				return p
			}
		}
		return ""
	}

	firstOnPath := func(names ...string) string {
		for _, name := range names {
			if p, err := lookPath(name); err == nil && p != "" {
				return p
			}
		}
		return ""
	}

	findStandaloneChromium := func() string {
		if p := firstExisting(
			joinIfSet("LocalAppData", "Chromium", "Application", "chrome.exe"),
			joinIfSet("ProgramFiles", "Chromium", "Application", "chrome.exe"),
			joinIfSet("ProgramFiles(x86)", "Chromium", "Application", "chrome.exe"),
		); p != "" {
			return p
		}
		return firstOnPath("chromium", "chromium-browser")
	}

	findPlaywrightChromium := func() string {
		if playwrightFinder == nil {
			return ""
		}
		for _, p := range playwrightFinder(env["LocalAppData"]) {
			if p != "" && fileExists(p) {
				return p
			}
		}
		return ""
	}

	findChrome := func() string {
		if p := firstExisting(
			joinIfSet("ProgramFiles", "Google", "Chrome", "Application", "chrome.exe"),
			joinIfSet("ProgramFiles(x86)", "Google", "Chrome", "Application", "chrome.exe"),
			joinIfSet("LocalAppData", "Google", "Chrome", "Application", "chrome.exe"),
		); p != "" {
			return p
		}
		return firstOnPath("chrome")
	}

	findBrave := func() string {
		if p := firstExisting(
			joinIfSet("ProgramFiles", "BraveSoftware", "Brave-Browser", "Application", "brave.exe"),
			joinIfSet("ProgramFiles(x86)", "BraveSoftware", "Brave-Browser", "Application", "brave.exe"),
			joinIfSet("LocalAppData", "BraveSoftware", "Brave-Browser", "Application", "brave.exe"),
		); p != "" {
			return p
		}
		return firstOnPath("brave")
	}

	findEdge := func() string {
		if p := firstExisting(
			joinIfSet("ProgramFiles(x86)", "Microsoft", "Edge", "Application", "msedge.exe"),
			joinIfSet("ProgramFiles", "Microsoft", "Edge", "Application", "msedge.exe"),
		); p != "" {
			return p
		}
		return firstOnPath("msedge")
	}

	trimmed := strings.TrimSpace(pref)
	switch strings.ToLower(trimmed) {
	case "", "auto":
		for _, fn := range []func() string{
			findStandaloneChromium,
			findChrome,
			findBrave,
			findPlaywrightChromium,
			findEdge,
		} {
			if p := fn(); p != "" {
				return p
			}
		}
		return ""
	case "chromium":
		if p := findStandaloneChromium(); p != "" {
			return p
		}
		if p := findPlaywrightChromium(); p != "" {
			return p
		}
		return findChrome()
	case "chrome":
		if p := findChrome(); p != "" {
			return p
		}
		return findStandaloneChromium()
	case "brave":
		if p := findBrave(); p != "" {
			return p
		}
		return findChrome()
	case "edge", "msedge":
		return findEdge()
	default:
		if fileExists(trimmed) {
			return trimmed
		}
		if p, err := lookPath(trimmed); err == nil && p != "" {
			return p
		}
		return resolveWindowsBrowser("auto", env, fileExists, lookPath, playwrightFinder)
	}
}

func findAppBrowserExecutable(pref string) string {
	env := map[string]string{
		"ProgramFiles":      os.Getenv("ProgramFiles"),
		"ProgramFiles(x86)": os.Getenv("ProgramFiles(x86)"),
		"LocalAppData":      os.Getenv("LocalAppData"),
	}
	return resolveWindowsBrowser(pref, env, isExecutableFile, exec.LookPath, findPlaywrightChromiumExecutables)
}

func launchUI(url string, preferApp bool, browserPref string) (<-chan struct{}, func()) {
	if preferApp {
		if appExe := findAppBrowserExecutable(browserPref); appExe != "" {
			if doneCh, cleanup, ok := launchChromiumApp(appExe, url); ok {
				return doneCh, cleanup
			}
		}
	}

	_ = exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	return nil, func() {}
}
