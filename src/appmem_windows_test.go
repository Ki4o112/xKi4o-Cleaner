package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// How much memory the app takes, process by process (the app and the
// WebView2 processes it starts): open, and started in the tray. For the log.
func TestAppMemory(t *testing.T) {
	if os.Getenv("XKI4O_APP_TESTS") != "1" {
		t.Skip("starts the whole app: only with XKI4O_APP_TESTS=1")
	}
	exe := filepath.Join(t.TempDir(), "xKi4oCleaner.exe")
	build := exec.Command("go", "build", "-trimpath", "-ldflags", "-s -w -H windowsgui", "-o", exe, ".")
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	data := t.TempDir()
	_ = os.MkdirAll(filepath.Join(data, "xKi4oCleaner"), 0o755)
	_ = os.WriteFile(filepath.Join(data, "xKi4oCleaner", "settings.json"), []byte(`{"lang":"en","askPurpose":false}`), 0o644)
	cls, _ := windows.UTF16PtrFromString("webview")
	title, _ := windows.UTF16PtrFromString(appName)
	measure := func(label string, settle time.Duration, minimize bool, args ...string) {
		cmd := exec.Command(exe, args...)
		cmd.Env = append(os.Environ(), "LOCALAPPDATA="+data, "WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS="+os.Getenv("XKI4O_WV2_ARGS"))
		diag := &syncBuf{}
		cmd.Stderr = diag
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait(); time.Sleep(2 * time.Second) }()
		var h uintptr
		for i := 0; i < 60 && h == 0; i++ {
			time.Sleep(500 * time.Millisecond)
			h, _, _ = procFindWindowW.Call(uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(title)))
		}
		for i := 0; i < 90 && !strings.Contains(diag.String(), `"why":"boot"`); i++ {
			time.Sleep(500 * time.Millisecond)
		}
		snap := func(what string, wait time.Duration) {
			// the peak while it settles (the start page's reads come and go), then the end
			var raw []rawProc
			var tree map[uint32]bool
			var peak uint64
			peakPS := 0
			for end := time.Now().Add(wait); time.Now().Before(end); time.Sleep(500 * time.Millisecond) {
				var err error
				if raw, err = queryProcesses(); err != nil {
					t.Fatal(err)
				}
				tree = descendants(raw, uint32(cmd.Process.Pid))
				tree[uint32(cmd.Process.Pid)] = true
				var sum uint64
				ps := 0
				for _, p := range raw {
					if tree[p.pid] {
						sum += p.privateBytes
						if strings.EqualFold(p.name, "powershell.exe") {
							ps++
						}
					}
				}
				peak, peakPS = max(peak, sum), max(peakPS, ps)
			}
			type row struct {
				name     string
				n        int
				priv, ws uint64
			}
			by := map[string]*row{}
			var priv, ws uint64
			for _, p := range raw {
				if !tree[p.pid] {
					continue
				}
				k := strings.ToLower(p.name)
				if by[k] == nil {
					by[k] = &row{name: k}
				}
				by[k].n++
				by[k].priv += p.privateBytes
				by[k].ws += p.workingSet
				priv += p.privateBytes
				ws += p.workingSet
			}
			rows := make([]*row, 0, len(by))
			for _, r := range by {
				rows = append(rows, r)
			}
			sort.Slice(rows, func(i, j int) bool { return rows[i].priv > rows[j].priv })
			var b strings.Builder
			fmt.Fprintf(&b, "memory %s: peak private %d MB (at most %d PowerShells at once); at the end %d processes, private %d MB, working set %d MB", what, peak>>20, peakPS, len(tree), priv>>20, ws>>20)
			for _, r := range rows {
				fmt.Fprintf(&b, "\n    %-28s x%d  private %4d MB  working set %4d MB", r.name, r.n, r.priv>>20, r.ws>>20)
			}
			for _, p := range raw {
				if tree[p.pid] && strings.EqualFold(p.name, "powershell.exe") {
					c := processCommandLine(p.pid)
					if i := strings.Index(c, "SilentlyContinue'; "); i > 0 {
						c = c[i+19:]
					}
					fmt.Fprintf(&b, "\n    a PowerShell still running: %.140s", c)
				}
			}
			t.Log(b.String())
		}
		snap(label, settle)
		if minimize {
			const wmSysCommand, scMinimize = 0x0112, 0xF020
			_, _, _ = procPostMessageW.Call(h, wmSysCommand, scMinimize, 0)
			snap(label+", then minimized 20 s", 20*time.Second)
		}
	}
	measure("open", 10*time.Second, true)
	measure("in the tray", 20*time.Second, false, "--tray")
}
