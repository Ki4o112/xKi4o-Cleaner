package edge

import "unsafe"

// SetMemoryLow sets WebView2's memory target (ICoreWebView2_19, patched in
// for xKi4o Cleaner): low while the window is hidden in the tray, so WebView2
// gives memory back (also while minimized); normal when it shows again. An older WebView2 runtime
// without it: nothing happens.
func (e *Chromium) SetMemoryLow(low bool) {
	if e.webview == nil {
		return
	}
	var p unsafe.Pointer
	iid := NewGUID("{6921F954-79B0-437F-A997-C85811897C68}") // IID_ICoreWebView2_19
	if r, _, _ := e.webview.vtbl.QueryInterface.Call(uintptr(unsafe.Pointer(e.webview)), uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&p))); r != 0 || p == nil {
		return
	}
	// slot 120 is put_MemoryUsageTargetLevel, slot 2 Release (counted from WebView2.h of SDK 1.0.2210.55)
	vt := *(**[121]ComProc)(p)
	level := uintptr(0) // COREWEBVIEW2_MEMORY_USAGE_TARGET_LEVEL_NORMAL
	if low {
		level = 1 // _LOW
	}
	_, _, _ = vt[120].Call(uintptr(p), level)
	_, _, _ = vt[2].Call(uintptr(p))
}
