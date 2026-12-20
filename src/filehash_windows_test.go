package main

import (
	"bytes"
	"crypto/sha256"
	"image"
	"image/color"
	"image/jpeg"
	"math"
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

// The Rust JPEG fingerprint agrees with the Go one, gives the real size,
// survives a broken file and leaves other kinds to Go; the speed goes to the log.
func TestRustDHash(t *testing.T) {
	dir := t.TempDir()
	img := image.NewRGBA(image.Rect(0, 0, 3200, 2400))
	for y := 0; y < 2400; y++ {
		for x := 0; x < 3200; x++ {
			// light and shade like a photo (a flat picture has no stable fingerprint in any reader)
			v := 128 + 90*math.Sin(float64(x)/230)*math.Cos(float64(y)/310)
			img.SetRGBA(x, y, color.RGBA{uint8(v), uint8(v * .8), uint8(255 - v*.6), 255})
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 88}); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "photo.jpg")
	os.WriteFile(p, buf.Bytes(), 0o644)

	h, w, hh, ok := fastDHash(p)
	if !ok {
		t.Fatal("the Rust JPEG reader did not read it")
	}
	gimg, err := decodePicture(p)
	if err != nil {
		t.Fatal(err)
	}
	if d := hamming(h, dHash(gimg)); d > 2 || w != 3200 || hh != 2400 {
		t.Fatalf("Rust %016x %dx%d, Go %016x 3200x2400: %d bits apart", h, w, hh, dHash(gimg), d)
	}

	half := filepath.Join(dir, "broken.jpg")
	os.WriteFile(half, buf.Bytes()[:buf.Len()/2], 0o644)
	fastDHash(half) // read or refused, never a crash
	png := filepath.Join(dir, "x.png")
	os.WriteFile(png, []byte("not read here"), 0o644)
	if _, _, _, ok := fastDHash(png); ok {
		t.Fatal("a PNG went to the Rust JPEG reader")
	}

	t0 := time.Now()
	for i := 0; i < 5; i++ {
		fastDHash(p)
	}
	rs := time.Since(t0) / 5
	t0 = time.Now()
	for i := 0; i < 5; i++ {
		g, _ := decodePicture(p)
		dHash(g)
	}
	gs := time.Since(t0) / 5
	t.Logf("similar-photo fingerprint of a 7.7 MP JPEG: Rust %v, Go %v (%.1fx)", rs.Round(time.Millisecond), gs.Round(time.Millisecond), float64(gs)/float64(rs))
}
