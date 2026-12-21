package main

import (
	"bufio"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

func TestOLEDState(t *testing.T) {
	t0 := time.Now()
	ds := oledState()
	b, _ := json.Marshal(ds)
	t.Logf("%v: %s", time.Since(t0).Round(time.Millisecond), b)
	for _, d := range ds {
		if d.Bright.OK && (d.Bright.Now < 0 || d.Bright.Now > 100) || d.OLED != "" && d.OLED != "yes" && d.OLED != "likely" && d.OLED != "no" {
			t.Errorf("%+v", d)
		}
		if !d.HDR.Can {
			if r := oledSetHDR(d.Name, true); r.OK || r.Error == "" {
				t.Errorf("HDR switched on for a screen without it: %+v", r)
			}
		}
		if !d.Bright.OK {
			if r := oledSetBrightness(d.Name, 50); r.OK || r.Error == "" {
				t.Errorf("the brightness of a screen that does not answer: %+v", r)
			}
		}
	}
	if r := oledSetHDR(`\\.\NOPE`, true); r.OK || r.Error == "" {
		t.Errorf("a screen that is not there: %+v", r)
	}
}

// The new tweaks on a real Windows: on, seen as on, and back exactly.
func TestOLEDTweaks(t *testing.T) {
	changesThisPC(t)
	withTempLocalAppData(t)
	buildTweaks()
	p := newProbe()
	for _, id := range []string{"auto-hdr", "vrr-windowed", "windowed-opt", "taskbar-autohide", "desktop-icons-off", "font-grayscale", "wallpaper-black", "screen-off-5", "hdr-video"} {
		t.Run(id, func(t *testing.T) {
			tw := findTweak(id)
			if tw.avail != nil {
				if why := tw.avail(p); why != "" {
					t.Skip(why)
				}
			}
			before, err := takeSnap(tw)
			if err != nil {
				t.Fatal(err)
			}
			was := tw.state(p).State
			var res tweakResult
			if err := applyTweak(tw, nil, nil, &res); err != nil {
				t.Fatalf("on (was %s): %v", was, err)
			}
			if st := tw.state(p).State; st != "on" {
				t.Fatalf("after turning on: %s", st)
			}
			if err := revertTweak(tw, nil, false, nil, &res); err != nil {
				t.Fatalf("off: %v", err)
			}
			if d := diffSnap(tw, before); len(d) > 0 || tw.state(p).State != was {
				t.Fatalf("not as before: %v, %s (was %s)", d, tw.state(p).State, was)
			}
			t.Logf("was %s, on, and back; saved %v", was, before.Extra)
		})
	}
}

// Turning one DirectX setting off leaves the others, also with a state that
// was saved before 4.29 (the whole string).
func TestDirectXTweaksApart(t *testing.T) {
	changesThisPC(t)
	withTempLocalAppData(t)
	const path, name = `Software\Microsoft\DirectX\UserGpuPreferences`, "DirectXUserGlobalSettings"
	orig, had := regStr(hkcu, path, name)
	defer func() {
		if had {
			_ = setRegStr(hkcu, path, name, orig)
		} else {
			delRegValue(hkcu, path, name)
		}
	}()
	buildTweaks()
	_ = setRegStr(hkcu, path, name, "SwapEffectUpgradeEnable=1;AutoHDREnable=1;VRROptimizeEnable=1;")
	putBackup("windowed-opt", &tweakBackup{Extra: map[string]string{"dx": "SwapEffectUpgradeEnable=0;VRROptimizeEnable=0;"}})
	var res tweakResult
	if err := revertTweak(findTweak("windowed-opt"), nil, false, nil, &res); err != nil {
		t.Fatal(err)
	}
	if s, _ := regStr(hkcu, path, name); dxGet(s, "SwapEffectUpgradeEnable") != "0" || dxGet(s, "AutoHDREnable") != "1" || dxGet(s, "VRROptimizeEnable") != "1" {
		t.Fatalf("an old saved state: %q", s)
	}
	_ = setRegStr(hkcu, path, name, "VRROptimizeEnable=1;")
	ah := findTweak("auto-hdr")
	if err := applyTweak(ah, nil, nil, &res); err != nil {
		t.Fatal(err)
	}
	if err := revertTweak(ah, nil, false, nil, &res); err != nil {
		t.Fatal(err)
	}
	if s, _ := regStr(hkcu, path, name); s != "VRROptimizeEnable=1;" {
		t.Fatalf("after Auto HDR on and off: %q", s)
	}
}

// devTools talks to the page over WebView2's debugging port (a small
// WebSocket client: text frames only, enough for Runtime.evaluate).
type devTools struct {
	c  net.Conn
	r  *bufio.Reader
	id int
}

func dialDevTools(t *testing.T, port int) *devTools {
	t.Helper()
	var pages []struct {
		Type string `json:"type"`
		WS   string `json:"webSocketDebuggerUrl"`
	}
	for i := 0; i < 60; i++ {
		if resp, err := http.Get(fmt.Sprintf("http://127.0.0.1:%d/json", port)); err == nil {
			_ = json.NewDecoder(resp.Body).Decode(&pages)
			resp.Body.Close()
		}
		for _, p := range pages {
			u, err := url.Parse(p.WS)
			if p.Type != "page" || err != nil || p.WS == "" {
				continue
			}
			c, err := net.Dial("tcp", u.Host)
			if err != nil {
				t.Fatal(err)
			}
			key := make([]byte, 16)
			_, _ = rand.Read(key)
			fmt.Fprintf(c, "GET %s HTTP/1.1\r\nHost: %s\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Version: 13\r\nSec-WebSocket-Key: %s\r\n\r\n", u.Path, u.Host, base64.StdEncoding.EncodeToString(key))
			r := bufio.NewReader(c)
			resp, err := http.ReadResponse(r, nil)
			if err != nil || resp.StatusCode != 101 {
				t.Fatalf("devtools: %v %v", err, resp)
			}
			return &devTools{c: c, r: r}
		}
		time.Sleep(time.Second)
	}
	t.Fatal("the page's debugging port did not answer")
	return nil
}

func (d *devTools) eval(t *testing.T, js string) any {
	t.Helper()
	d.id++
	msg, _ := json.Marshal(map[string]any{"id": d.id, "method": "Runtime.evaluate", "params": map[string]any{"expression": js, "awaitPromise": true, "returnByValue": true}})
	f := []byte{0x81, 0x80 | 127, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0} // a masked text frame, the mask all zero
	binary.BigEndian.PutUint64(f[2:], uint64(len(msg)))
	_ = d.c.SetDeadline(time.Now().Add(60 * time.Second))
	if _, err := d.c.Write(append(f, msg...)); err != nil {
		t.Fatal(err)
	}
	for {
		var body []byte
		for fin := false; !fin; {
			h := make([]byte, 2)
			if _, err := io.ReadFull(d.r, h); err != nil {
				t.Fatal(err)
			}
			fin = h[0]&0x80 != 0
			n := uint64(h[1] & 0x7F)
			if ext := map[uint64]int{126: 2, 127: 8}[n]; ext > 0 {
				b := make([]byte, 8)
				if _, err := io.ReadFull(d.r, b[8-ext:]); err != nil {
					t.Fatal(err)
				}
				n = binary.BigEndian.Uint64(b)
			}
			part := make([]byte, n)
			if _, err := io.ReadFull(d.r, part); err != nil {
				t.Fatal(err)
			}
			body = append(body, part...)
		}
		var m struct {
			ID     int `json:"id"`
			Result struct {
				Result struct {
					Value any `json:"value"`
				} `json:"result"`
				Ex any `json:"exceptionDetails"`
			} `json:"result"`
		}
		if json.Unmarshal(body, &m) != nil || m.ID != d.id {
			continue
		}
		if m.Result.Ex != nil {
			t.Fatalf("%s: %v", js, m.Result.Ex)
		}
		return m.Result.Result.Value
	}
}

func (d *devTools) wait(t *testing.T, js string) bool {
	t.Helper()
	for i := 0; i < 120; i++ {
		if d.eval(t, "!!("+js+")") == true {
			return true
		}
		time.Sleep(250 * time.Millisecond)
	}
	return false
}

// The panel test in the real app: the window covers the whole screen (over
// the taskbar, to the last pixel of every corner, in the pure colour) and
// goes back to where it was, as a normal and as a maximized window.
func TestOLEDFullScreen(t *testing.T) {
	if os.Getenv("XKI4O_APP_TESTS") != "1" {
		t.Skip("starts the whole app: only with XKI4O_APP_TESTS=1")
	}
	exe := filepath.Join(t.TempDir(), "xKi4oCleaner.exe")
	build := exec.Command("go", "build", "-o", exe, ".")
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	data := t.TempDir()
	_ = os.MkdirAll(filepath.Join(data, "xKi4oCleaner"), 0o755)
	_ = os.WriteFile(filepath.Join(data, "xKi4oCleaner", "settings.json"), []byte(`{"lang":"en","askPurpose":false,"updates":false}`), 0o644)
	cmd := exec.Command(exe)
	cmd.Env = append(os.Environ(), "LOCALAPPDATA="+data, "WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS=--remote-debugging-port=9333 --remote-allow-origins=* "+os.Getenv("XKI4O_WV2_ARGS"))
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait(); time.Sleep(time.Second) }()
	d := dialDevTools(t, 9333)
	defer d.c.Close()
	if !d.wait(t, "typeof S !== 'undefined' && S.booted && S.info") {
		t.Fatal("the page did not load")
	}
	cls, _ := windows.UTF16PtrFromString("webview")
	title, _ := windows.UTF16PtrFromString(appName)
	h, _, _ := procFindWindowW.Call(uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(title)))
	if h == 0 {
		t.Fatal("no window")
	}
	place := func() (r rect) {
		_, _, _ = procGetWindowRect.Call(h, uintptr(unsafe.Pointer(&r)))
		return
	}
	getPixel := windows.NewLazySystemDLL("gdi32.dll").NewProc("GetPixel")
	pixel := func(x, y int32) uint32 {
		dc, _, _ := procGetDC2.Call(0)
		defer procReleaseDC.Call(0, dc)
		c, _, _ := getPixel.Call(dc, uintptr(x), uintptr(y))
		return uint32(c)
	}
	d.eval(t, "go('oled')")
	if !d.wait(t, "OL.ds && OL.ds.length && document.getElementById('olTest')") {
		t.Fatalf("the OLED page: %v", d.eval(t, "OL.err + ' ' + JSON.stringify(OL.ds)"))
	}
	t.Logf("the screens: %v", d.eval(t, "JSON.stringify(OL.ds)"))
	t.Logf("daily: %v", d.eval(t, "olItems(olD(), 'daily').map(x => x.id + (x.set ? ' set' : x.na ? ' n/a: ' + x.na : '')).join('; ')"))
	dev := d.eval(t, "olD().name").(string)
	scr, _ := displayRect(dev)
	for _, how := range []string{"normal", "maximized"} {
		if how == "maximized" {
			d.eval(t, "api.winMaximize()")
			time.Sleep(1500 * time.Millisecond)
		}
		was, max := place(), zoomed(h)
		if max != (how == "maximized") {
			t.Fatalf("%s: maximized is %v", how, max)
		}
		d.eval(t, "otStart(olD())")
		if !d.wait(t, "OT.on && document.getElementById('ot')") {
			t.Fatalf("%s: the test did not start (window %+v, screen %+v)", how, place(), scr)
		}
		time.Sleep(1200 * time.Millisecond)
		if got := place(); got != scr {
			t.Errorf("%s: the window is %+v, the screen %+v", how, got, scr)
		}
		if w := d.eval(t, "Math.round(innerWidth * devicePixelRatio) + 'x' + Math.round(innerHeight * devicePixelRatio)"); w != fmt.Sprintf("%dx%d", scr.Right-scr.Left, scr.Bottom-scr.Top) {
			t.Errorf("%s: the page is %v", how, w)
		}
		for i, want := range []uint32{0x000000, 0xFFFFFF, 0x0000FF, 0x00FF00, 0xFF0000, 0x808080, 0x0D0D0D} { // BGR
			d.eval(t, fmt.Sprintf("OT.i = %d; otPaint(); document.getElementById('ot').classList.add('quiet')", i))
			time.Sleep(700 * time.Millisecond)
			for _, p := range [][2]int32{{scr.Left, scr.Top}, {scr.Right - 1, scr.Top}, {scr.Left, scr.Bottom - 1}, {scr.Right - 1, scr.Bottom - 1}, {(scr.Left + scr.Right) / 2, (scr.Top + scr.Bottom) / 2}, {(scr.Left + scr.Right) / 2, scr.Bottom - 90}} {
				if c := pixel(p[0], p[1]); c != want {
					t.Errorf("%s: step %d at %v is %06X, want %06X", how, i, p, c, want)
				}
			}
		}
		d.eval(t, "otEnd(false)")
		time.Sleep(1200 * time.Millisecond)
		if got := place(); got != was || zoomed(h) != max {
			t.Errorf("%s: back at %+v (maximized %v), was %+v (%v)", how, got, zoomed(h), was, max)
		}
		if d.eval(t, "!!document.getElementById('ot')") == true {
			t.Errorf("%s: the test is still on the page", how)
		}
	}
	// the buttons work after it: the window can be made normal again
	d.eval(t, "api.winMaximize()")
	time.Sleep(time.Second)
	if zoomed(h) {
		t.Error("the window stayed maximized")
	}
	if e := d.eval(t, "document.querySelectorAll('.toast.warn').length"); e != 0.0 {
		t.Errorf("warnings on the page: %v", strings.TrimSpace(fmt.Sprint(d.eval(t, "[...document.querySelectorAll('.toast.warn')].map(x => x.textContent).join(' | ')"))))
	}
}
