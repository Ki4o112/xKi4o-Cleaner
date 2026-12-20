package main

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

// The duplicate finder's heavy parts run in Rust (rust/xkhash): the
// whole-file hash (BLAKE3, about 5 times faster per core than SHA-256 on PCs
// without the SHA instructions, and as safe) and the similar-photo
// fingerprint of JPEGs (read at 1/8 size). If the DLL cannot be loaded, the
// Go code does both as before.
//
//go:embed rust/xkhash.dll
var xkhashDLL []byte

var b3 struct {
	once                sync.Once
	ok                  bool
	newP, update, final *windows.Proc
	dhash               *windows.Proc
}

func loadB3() {
	defer recoverLog("xkhash")
	sum := sha256.Sum256(xkhashDLL)
	path := dataDirPath("xkhash-" + hex.EncodeToString(sum[:4]) + ".dll")
	if cur, err := os.ReadFile(path); err != nil || !bytes.Equal(cur, xkhashDLL) {
		_ = os.MkdirAll(filepath.Dir(path), 0o755)
		tmp := path + ".tmp"
		if os.WriteFile(tmp, xkhashDLL, 0o644) != nil || os.Rename(tmp, path) != nil {
			_ = os.Remove(tmp)
			return
		}
	}
	// the app runs as admin and the folder is the user's: the file is held open
	// without write or delete sharing while it is checked and loaded, so it
	// cannot be swapped for another DLL in between
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return
	}
	fh, err := windows.CreateFile(p, windows.GENERIC_READ, windows.FILE_SHARE_READ, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return
	}
	defer windows.CloseHandle(fh)
	got := make([]byte, len(xkhashDLL)+1)
	total := 0
	for total < len(got) {
		var n uint32
		if windows.ReadFile(fh, got[total:], &n, nil) != nil || n == 0 {
			break
		}
		total += int(n)
	}
	if !bytes.Equal(got[:total], xkhashDLL) {
		return
	}
	d, err := windows.LoadDLL(path)
	if err != nil {
		logEvent("app", "warn", "xkhash", "the Rust hash is off, SHA-256 is used: "+err.Error(), nil)
		return
	}
	if b3.newP, err = d.FindProc("xk_b3_new"); err != nil {
		return
	}
	if b3.update, err = d.FindProc("xk_b3_update"); err != nil {
		return
	}
	if b3.final, err = d.FindProc("xk_b3_finish"); err != nil {
		return
	}
	if b3.dhash, err = d.FindProc("xk_dhash_jpeg"); err != nil {
		return
	}
	b3.ok = true
}

type b3Hasher struct{ h uintptr }

func (b *b3Hasher) Write(p []byte) (int, error) {
	if len(p) > 0 && b.h != 0 {
		b3.update.Call(b.h, uintptr(unsafe.Pointer(&p[0])), uintptr(len(p)))
	}
	return len(p), nil
}

// Sum ends the hash (once) and frees the Rust side.
func (b *b3Hasher) Sum(in []byte) []byte {
	var out [32]byte
	if b.h != 0 {
		b3.final.Call(b.h, uintptr(unsafe.Pointer(&out[0])))
		b.h = 0
	}
	return append(in, out[:]...)
}

func (b *b3Hasher) free() { b.Sum(nil) }

// newFileHasher is BLAKE3 from the Rust DLL, or SHA-256 when it is not there.
// The choice is made once, so hashes made in one run always compare.
func newFileHasher() interface {
	Write([]byte) (int, error)
	Sum([]byte) []byte
} {
	b3.once.Do(loadB3)
	if b3.ok {
		if h, _, _ := b3.newP.Call(); h != 0 {
			return &b3Hasher{h: h}
		}
	}
	return sha256.New()
}

// fastDHash: the similar-photo fingerprint of a JPEG by the Rust reader, with
// the picture's real size. ok=false: not a JPEG it reads (the Go reader then).
func fastDHash(path string) (hash uint64, w, h int, ok bool) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".jpg", ".jpeg", ".jfif":
	default:
		return 0, 0, 0, false
	}
	b3.once.Do(loadB3)
	if !b3.ok {
		return 0, 0, 0, false
	}
	if fi, err := os.Stat(path); err != nil || fi.Size() == 0 || fi.Size() > 64<<20 {
		return 0, 0, 0, false
	}
	data, err := os.ReadFile(path)
	if err != nil || len(data) == 0 {
		return 0, 0, 0, false
	}
	var ow, oh uint32
	r, _, _ := b3.dhash.Call(uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)),
		uintptr(unsafe.Pointer(&hash)), uintptr(unsafe.Pointer(&ow)), uintptr(unsafe.Pointer(&oh)))
	runtime.KeepAlive(data)
	if r != 0 {
		return 0, 0, 0, false
	}
	return hash, int(ow), int(oh), true
}
