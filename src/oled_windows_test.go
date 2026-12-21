package main

import (
	"encoding/json"
	"fmt"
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

// oledDrive is added to the page of the app this test builds: it goes through
// the panel test by itself and says where it is on the app's error output.
const oledDrive = `<script>(async () => {
  const nap = ms => new Promise(r => setTimeout(r, ms)), until = async (what, f) => { for (let i = 0; i < 240; i++) { if (f()) return; await nap(250); } say("stuck", { what }); throw what; };
  const say = (why, o) => api.winDiag(Object.assign({ why: "drive-" + why }, o || {}));
  await until("boot", () => S.booted && S.info);
  go("oled");
  await until("page", () => OL.ds && OL.ds.length && document.getElementById("olTest"));
  say("page", { dev: olD().name, ds: OL.ds, daily: olItems(olD(), "daily").map(x => x.id + (x.set ? " set" : x.na ? " n/a" : "")) });
  for (const how of ["normal", "maximized"]) {
    if (how === "maximized") { await api.winMaximize(); await nap(1500); }
    say("before-" + how); await nap(2500);
    otStart(olD()); await until(how, () => OT.on && document.getElementById("ot")); await nap(800);
    for (let i = 0; i < 7; i++) {
      OT.i = i; otPaint(); document.getElementById("ot").classList.add("quiet"); await nap(600);
      say(how + "-" + i, { w: Math.round(innerWidth * devicePixelRatio), h: Math.round(innerHeight * devicePixelRatio) }); await nap(1500);
    }
    await otEnd(false); await nap(800); say("after-" + how, { left: !!document.getElementById("ot") }); await nap(2500);
  }
  await api.winMaximize(); await nap(1000);
  say("end", { warn: [...document.querySelectorAll(".toast.warn")].map(x => x.textContent) });
})();</script>`

// The panel test in the real app: the window covers the whole screen (over
// the taskbar, to the last pixel of every corner, in the pure colour) and
// goes back to where it was, as a normal and as a maximized window.
func TestOLEDFullScreen(t *testing.T) {
	if os.Getenv("XKI4O_APP_TESTS") != "1" {
		t.Skip("starts the whole app: only with XKI4O_APP_TESTS=1")
	}
	dir := t.TempDir()
	page, err := os.ReadFile(filepath.Join("ui", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	real, _ := filepath.Abs(filepath.Join("ui", "index.html"))
	driven, overlay, exe := filepath.Join(dir, "index.html"), filepath.Join(dir, "overlay.json"), filepath.Join(dir, "xKi4oCleaner.exe")
	_ = os.WriteFile(driven, append(page, oledDrive...), 0o644)
	ov, _ := json.Marshal(map[string]any{"Replace": map[string]string{real: driven}})
	_ = os.WriteFile(overlay, ov, 0o644)
	build := exec.Command("go", "build", "-overlay", overlay, "-o", exe, ".")
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	data := t.TempDir()
	_ = os.MkdirAll(filepath.Join(data, "xKi4oCleaner"), 0o755)
	_ = os.WriteFile(filepath.Join(data, "xKi4oCleaner", "settings.json"), []byte(`{"lang":"en","askPurpose":false,"updates":false}`), 0o644)
	cmd := exec.Command(exe)
	cmd.Env = append(os.Environ(), "LOCALAPPDATA="+data, "WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS="+os.Getenv("XKI4O_WV2_ARGS"))
	diag := &syncBuf{}
	cmd.Stderr = diag
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait(); time.Sleep(time.Second) }()
	// said waits for the page to say it is somewhere, and gives that line
	said := func(why string) map[string]any {
		t.Helper()
		for i := 0; i < 1200; i++ {
			for _, l := range strings.Split(diag.String(), "\n") {
				var m map[string]any
				if a := strings.Index(l, "{"); a >= 0 && json.Unmarshal([]byte(l[a:]), &m) == nil && m["why"] != nil {
					if m["why"] == "drive-stuck" {
						t.Fatalf("the page is stuck at %v", m["what"])
					}
					if m["why"] == "drive-"+why {
						return m
					}
				}
			}
			time.Sleep(100 * time.Millisecond)
		}
		t.Fatalf("the page never came to %q; it said:\n%s", why, diag.String())
		return nil
	}
	p := said("page")
	t.Logf("%v", p)
	cls, _ := windows.UTF16PtrFromString("webview")
	title, _ := windows.UTF16PtrFromString(appName)
	h, _, _ := procFindWindowW.Call(uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(title)))
	scr, ok := displayRect(fmt.Sprint(p["dev"]))
	if h == 0 || !ok {
		t.Fatalf("no window or screen (%v)", p["dev"])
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
	l, tp, r, b := scr.Left, scr.Top, scr.Right-1, scr.Bottom-1
	for _, how := range []string{"normal", "maximized"} {
		said("before-" + how)
		was := place()
		if zoomed(h) != (how == "maximized") {
			t.Fatalf("%s: maximized is %v", how, zoomed(h))
		}
		for i, want := range []uint32{0x000000, 0xFFFFFF, 0x0000FF, 0x00FF00, 0xFF0000, 0x808080, 0x0D0D0D} { // BGR
			m := said(fmt.Sprintf("%s-%d", how, i))
			if got := place(); got != scr || m["w"] != float64(r-l+1) || m["h"] != float64(b-tp+1) {
				t.Errorf("%s: the window is %+v, the page %vx%v, the screen %+v", how, got, m["w"], m["h"], scr)
			}
			for _, at := range [][2]int32{{l, tp}, {r, tp}, {l, b}, {r, b}, {(l + r) / 2, (tp + b) / 2}, {(l + r) / 2, b - 20}} {
				if c := pixel(at[0], at[1]); c != want {
					t.Errorf("%s: step %d at %v is %06X, want %06X", how, i, at, c, want)
				}
			}
		}
		if m := said("after-" + how); m["left"] == true {
			t.Errorf("%s: the test is still on the page", how)
		}
		if got := place(); got != was || zoomed(h) != (how == "maximized") {
			t.Errorf("%s: back at %+v (maximized %v), was %+v", how, got, zoomed(h), was)
		}
	}
	if m := said("end"); zoomed(h) || len(m["warn"].([]any)) > 0 {
		t.Errorf("at the end: maximized %v, warnings %v", zoomed(h), m["warn"])
	}
}
