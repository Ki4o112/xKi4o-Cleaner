//go:build windows

package main

// The OLED page's Windows side: each screen with its EDID, HDR and
// brightness; switching HDR; the brightness through the screen's own controls
// (DDC/CI); and the window over a whole screen for the panel test.

import (
	"errors"
	"strings"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

var (
	dxva2                       = windows.NewLazySystemDLL("dxva2.dll")
	procGetNumPhysicalMonitors  = dxva2.NewProc("GetNumberOfPhysicalMonitorsFromHMONITOR")
	procGetPhysicalMonitors     = dxva2.NewProc("GetPhysicalMonitorsFromHMONITOR")
	procDestroyPhysicalMonitors = dxva2.NewProc("DestroyPhysicalMonitors")
	procGetMonitorBrightness    = dxva2.NewProc("GetMonitorBrightness")
	procSetMonitorBrightness    = dxva2.NewProc("SetMonitorBrightness")
	procDisplayConfigSetInfo    = user32.NewProc("DisplayConfigSetDeviceInfo")
	procMonitorFromPoint        = user32.NewProc("MonitorFromPoint")
	procGetWindowLongPtrW       = user32.NewProc("GetWindowLongPtrW")
	procSetWindowLongPtrW       = user32.NewProc("SetWindowLongPtrW")
	procGetWindowPlacement      = user32.NewProc("GetWindowPlacement")
	procSetWindowPlacement      = user32.NewProc("SetWindowPlacement")
	oledMu                      sync.Mutex // one change of a screen at a time
	errNoDisplay                = func() error { return errors.New(T("gpu.err.noDisplay")) }
)

type oledDisplay struct {
	gpuDisplay
	OLED    string  `json:"oled"` // yes, likely, no, "" (not said)
	Year    int     `json:"year,omitempty"`
	Inches  float64 `json:"inches,omitempty"`
	MaxNits float64 `json:"maxNits,omitempty"`
	HDR     hdrInfo `json:"hdr"`
	Bright  bright  `json:"bright"`
}

type hdrInfo struct {
	Can  bool `json:"can"`
	On   bool `json:"on"`
	Bits int  `json:"bits,omitempty"` // per colour, on the cable
}

// bright: the screen's own brightness, in percent. OK is false when the
// screen does not answer (DDC/CI off in its menu, a laptop's panel, a dock).
type bright struct {
	OK  bool `json:"ok"`
	Now int  `json:"now"`
}

// oledState: every screen that is on. The brightness is asked over the cable,
// which some screens answer slowly or never, so all are asked at once.
func oledState() []oledDisplay {
	ds, names := gpuDisplays(), displayConfigNames()
	out := make([]oledDisplay, len(ds))
	var wg sync.WaitGroup
	for i, d := range ds {
		o := &out[i]
		o.gpuDisplay = d
		n, ok := names[strings.ToUpper(d.Name)]
		if ok {
			e := parseEDID(readEDID(n.path))
			o.OLED, o.Year, o.Inches, o.MaxNits = oledGuess(d.Monitor, e), e.Year, e.inches(), e.MaxNits
			if e.Year < 2000 {
				o.Year = 0
			}
			o.HDR, _ = readHDR(n)
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer recoverLog("oled brightness")
			o.Bright = readBrightness(d.Name)
		}()
	}
	wg.Wait()
	return out
}

func readEDID(path string) []byte {
	p := edidKey(path)
	if p == "" {
		return nil
	}
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, p, registry.QUERY_VALUE)
	if err != nil {
		return nil
	}
	defer k.Close()
	b, _, _ := k.GetBinaryValue("EDID")
	return b
}

// ---------------------------------------------------------------- HDR

// dcColorInfo is DISPLAYCONFIG_GET_ADVANCED_COLOR_INFO and, with mode, its
// second version (Windows 11 24H2: HDR apart from the wide colours).
type dcColorInfo struct {
	hdr                         dcHeader
	flags, encoding, bits, mode uint32
}

// readHDR also says whether this Windows has the newer calls.
func readHDR(n dcName) (h hdrInfo, newer bool) {
	c := dcColorInfo{hdr: dcHeader{typ: 15, size: uint32(unsafe.Sizeof(dcColorInfo{})), adapter: n.adapter, id: n.id}}
	if r, _, _ := procDisplayConfigGetInfo.Call(uintptr(unsafe.Pointer(&c))); r == 0 {
		return hdrInfo{Can: c.flags&0x10 != 0, On: c.mode == 2, Bits: int(c.bits)}, true
	}
	c = dcColorInfo{hdr: dcHeader{typ: 9, size: uint32(unsafe.Offsetof(c.mode)), adapter: n.adapter, id: n.id}}
	if r, _, _ := procDisplayConfigGetInfo.Call(uintptr(unsafe.Pointer(&c))); r != 0 {
		return hdrInfo{}, false
	}
	return hdrInfo{Can: c.flags&1 != 0 && c.flags&8 == 0, On: c.flags&2 != 0, Bits: int(c.bits)}, false
}

func oledSetHDR(dev string, on bool) gpuResult {
	oledMu.Lock()
	defer oledMu.Unlock()
	n, ok := displayConfigNames()[strings.ToUpper(dev)]
	if !ok {
		return gpuResult{Error: errNoDisplay().Error()}
	}
	h, newer := readHDR(n)
	if h.On == on {
		return gpuResult{OK: true}
	}
	if !h.Can {
		return gpuResult{Error: T("oled.err.noHDR")}
	}
	op := beginOp("gpu", n.friendly, T(map[bool]string{true: "log.hdrOn", false: "log.hdrOff"}[on], n.friendly), map[string]any{"display": dev})
	defer func() { op.end("", nil) }()
	set := struct {
		hdr dcHeader
		on  uint32
	}{hdr: dcHeader{typ: 10, adapter: n.adapter, id: n.id}}
	if newer {
		set.hdr.typ = 16
	}
	set.hdr.size = uint32(unsafe.Sizeof(set))
	if on {
		set.on = 1
	}
	if r, _, _ := procDisplayConfigSetInfo.Call(uintptr(unsafe.Pointer(&set))); r != 0 {
		err := T("oled.err.hdr", windows.Errno(r).Error())
		op.fail("", err, nil)
		return gpuResult{Error: err}
	}
	for i := 0; i < 20; i++ { // the screen goes black for a moment while it changes
		if now, _ := readHDR(n); now.On == on {
			time.Sleep(2 * time.Second) // it does not answer about its brightness until the picture is back
			return gpuResult{OK: true}
		}
		time.Sleep(200 * time.Millisecond)
	}
	op.fail("", T("oled.err.hdrStays"), nil)
	return gpuResult{Error: T("oled.err.hdrStays")}
}

// ---------------------------------------------------------------- brightness

type physicalMonitor struct {
	h    windows.Handle
	desc [128]uint16
}

// withMonitor runs f with the screen's DDC/CI handle; false when there is
// none, or the screen has not answered in 4 seconds.
func withMonitor(dev string, f func(h uintptr) bool) bool {
	done := make(chan bool, 1)
	go func() {
		defer recoverLog("oled monitor")
		ok := false
		defer func() { done <- ok }()
		if procGetPhysicalMonitors.Find() != nil {
			return
		}
		r, found := displayRect(dev)
		if !found {
			return
		}
		mon := monitorAt(r)
		var n uint32
		if g, _, _ := procGetNumPhysicalMonitors.Call(mon, uintptr(unsafe.Pointer(&n))); g == 0 || n == 0 {
			return
		}
		ms := make([]physicalMonitor, n)
		if g, _, _ := procGetPhysicalMonitors.Call(mon, uintptr(n), uintptr(unsafe.Pointer(&ms[0]))); g == 0 {
			return
		}
		defer procDestroyPhysicalMonitors.Call(uintptr(n), uintptr(unsafe.Pointer(&ms[0]))) //nolint:errcheck // nothing to do about it
		ok = f(uintptr(ms[0].h))
	}()
	select {
	case ok := <-done:
		return ok
	case <-time.After(4 * time.Second):
		return false
	}
}

func brightRange(h uintptr) (lo, now, hi uint32, ok bool) {
	for i := 0; i < 3; i++ { // DDC/CI loses an answer now and then
		if r, _, _ := procGetMonitorBrightness.Call(h, uintptr(unsafe.Pointer(&lo)), uintptr(unsafe.Pointer(&now)), uintptr(unsafe.Pointer(&hi))); r != 0 && hi > lo {
			return lo, now, hi, true
		}
		time.Sleep(60 * time.Millisecond)
	}
	return 0, 0, 0, false
}

func readBrightness(dev string) bright {
	res := make(chan int, 1)
	if withMonitor(dev, func(h uintptr) bool {
		lo, now, hi, ok := brightRange(h)
		if ok {
			res <- brightPct(lo, now, hi)
		}
		return ok
	}) {
		return bright{OK: true, Now: <-res}
	}
	return bright{}
}

func oledSetBrightness(dev string, pct int) gpuResult {
	oledMu.Lock()
	defer oledMu.Unlock()
	pct = min(max(pct, 0), 100)
	op := beginOp("gpu", dev, T("log.bright", pct), map[string]any{"display": dev, "to": pct})
	defer func() { op.end("", nil) }()
	if withMonitor(dev, func(h uintptr) bool {
		lo, _, hi, ok := brightRange(h)
		if !ok {
			return false
		}
		for i := 0; i < 3; i++ {
			_, _, _ = procSetMonitorBrightness.Call(h, uintptr(brightVal(lo, hi, pct)))
			time.Sleep(120 * time.Millisecond)
			if _, now, _, ok := brightRange(h); ok && max(brightPct(lo, now, hi)-pct, pct-brightPct(lo, now, hi)) <= 2 {
				return true
			}
		}
		return false
	}) {
		return gpuResult{OK: true}
	}
	op.fail("", T("oled.err.bright"), nil)
	return gpuResult{Error: T("oled.err.bright")}
}

// ---------------------------------------------------------------- the window over a whole screen

func displayRect(dev string) (rect, bool) {
	np, err := windows.UTF16PtrFromString(dev)
	if err != nil {
		return rect{}, false
	}
	dm, ok := enumMode(np, enumCurrent)
	return rect{dm.PosX, dm.PosY, dm.PosX + int32(dm.PelsWidth), dm.PosY + int32(dm.PelsHeight)}, ok && dm.PelsWidth > 0
}

func monitorAt(r rect) uintptr {
	x, y := (r.Left+r.Right)/2, (r.Top+r.Bottom)/2
	m, _, _ := procMonitorFromPoint.Call(uintptr(uint32(x))|uintptr(uint32(y))<<32, 0) // a POINT by value; MONITOR_DEFAULTTONULL
	return m
}

type windowPlacement struct {
	length, flags, show uint32
	min, max            point
	normal              rect
}

var fullBefore struct {
	place windowPlacement
	style uintptr
}

// oledFull puts the window over the whole of a screen, with no border, round
// corner or taskbar left on it; off: back to where it was, as it was.
func oledFull(dev string, on bool) bool {
	if app.w == nil || app.hwnd == 0 {
		return false
	}
	r, ok := displayRect(dev)
	if on && !ok {
		return false
	}
	done := make(chan bool, 1)
	app.w.Dispatch(func() { done <- setFull(app.hwnd, r, on) })
	return <-done
}

func setFull(h uintptr, r rect, on bool) bool {
	if !on && !win.full.Load() {
		return true
	}
	const (
		gwlStyle     = ^uintptr(15) // GWL_STYLE (-16)
		overlapped   = 0x00CF0000   // WS_OVERLAPPEDWINDOW: title, borders, buttons
		frameChanged = 0x0020 | 0x0200
		noMoveSize   = 0x0002 | 0x0001 | 0x0004
	)
	look := func(attr, v uint32) { // Windows 11: round corners (33) and the border's colour (34)
		_, _, _ = procDwmSetWindowAttribute.Call(h, uintptr(attr), uintptr(unsafe.Pointer(&v)), 4)
	}
	if !on {
		win.full.Store(false)
		_, _, _ = procSetWindowLongPtrW.Call(h, gwlStyle, fullBefore.style)
		look(33, 0)
		look(34, 0xFFFFFFFF)
		_, _, _ = procSetWindowPlacement.Call(h, uintptr(unsafe.Pointer(&fullBefore.place)))
		_, _, _ = procSetWindowPos.Call(h, 0, 0, 0, 0, 0, frameChanged|noMoveSize)
		app.w.SetTopInset(topStrip(h))
		return true
	}
	if !win.full.Load() {
		p := windowPlacement{length: uint32(unsafe.Sizeof(windowPlacement{}))}
		if ok, _, _ := procGetWindowPlacement.Call(h, uintptr(unsafe.Pointer(&p))); ok == 0 {
			return false
		}
		if zoomed(h) { // its place is saved as maximized: it goes back to that
			_, _, _ = procShowWindow.Call(h, swRestore)
		}
		style, _, _ := procGetWindowLongPtrW.Call(h, gwlStyle)
		fullBefore.place, fullBefore.style = p, style
		win.full.Store(true)
		_, _, _ = procSetWindowLongPtrW.Call(h, gwlStyle, style&^overlapped)
		look(33, 1)
		look(34, 0xFFFFFFFE)
	}
	app.w.SetTopInset(0)
	for i := 0; i < 2; i++ { // twice: on a screen with another scaling the first move may also resize
		_, _, _ = procSetWindowPos.Call(h, 0, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right-r.Left), uintptr(r.Bottom-r.Top), frameChanged)
	}
	bringToFront(h)
	var got rect
	_, _, _ = procGetWindowRect.Call(h, uintptr(unsafe.Pointer(&got)))
	return got == r
}
