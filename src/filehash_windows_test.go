package main

import (
	"crypto/sha256"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

// The Rust DLL loads in the real app and gives the official BLAKE3 result.
func TestRustFileHash(t *testing.T) {
	if _, ok := newFileHasher().(*b3Hasher); !ok {
		t.Fatal("the Rust BLAKE3 DLL did not load (SHA-256 fallback in use)")
	}
	p := filepath.Join(t.TempDir(), "abc.txt")
	if err := os.WriteFile(p, []byte("abc"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stop atomic.Bool
	h, err := fullHash(p, &stop, func(int64) {})
	if err != nil {
		t.Fatal(err)
	}
	if want := "6437b3ac38465133ffb63b75273a8db548c558465d79db03fd359c6cd5bd9d85"; h != want {
		t.Fatalf("BLAKE3(abc) = %s, want %s", h, want)
	}
}

// The speed on this PC, in the log: Rust BLAKE3 against Go SHA-256 (256 MB in memory, no disk).
func TestRustFileHashSpeed(t *testing.T) {
	buf := make([]byte, 1<<20)
	rate := func(h interface {
		Write([]byte) (int, error)
		Sum([]byte) []byte
	}) float64 {
		t0 := time.Now()
		for i := 0; i < 256; i++ {
			h.Write(buf)
		}
		h.Sum(nil)
		return 256 / time.Since(t0).Seconds()
	}
	b3 := rate(newFileHasher())
	sh := rate(sha256.New())
	t.Logf("hash speed: Rust BLAKE3 %.0f MB/s, Go SHA-256 %.0f MB/s (%.1fx)", b3, sh, b3/sh)
}
