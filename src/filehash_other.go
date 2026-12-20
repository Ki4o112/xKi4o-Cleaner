//go:build !windows

package main

import "crypto/sha256"

// newFileHasher: the Rust BLAKE3 DLL is Windows only; elsewhere (the tests) SHA-256.
func newFileHasher() interface {
	Write([]byte) (int, error)
	Sum([]byte) []byte
} {
	return sha256.New()
}
