//go:build hip && cgo

package renderer

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
)

// Anchor the cache to the source checkout, even when invoked from a subdirectory.
// A relocated or path-trimmed executable can still render without a cache.
func hipCacheDir() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok || !filepath.IsAbs(file) {
		return ""
	}
	root := filepath.Join(filepath.Dir(file), "../..")
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		return ""
	}
	return filepath.Join(root, ".cache", "hip")
}

func kernelPath(dir, source, target, versions string) string {
	if dir == "" {
		return ""
	}
	key := sha256.Sum256([]byte(source + "\x00" + target + "\x00" + versions))
	return filepath.Join(dir, fmt.Sprintf("%x.bin", key))
}

const maxKernelBytes = 16 << 20

func readKernel(path string) []byte {
	if path == "" {
		return nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxKernelBytes+sha256.Size+1))
	if err != nil || len(data) <= sha256.Size || len(data) > maxKernelBytes+sha256.Size {
		return nil
	}
	code := data[sha256.Size:]
	digest := sha256.Sum256(code)
	if !bytes.Equal(digest[:], data[:sha256.Size]) {
		return nil
	}
	return code
}

// Cache writes are best effort. Rename only complete files so concurrent CLI
// processes never see partially written GPU code.
func writeKernel(path string, code []byte) {
	if path == "" || len(code) == 0 || len(code) > maxKernelBytes {
		return
	}
	dir := filepath.Dir(path)
	if os.MkdirAll(dir, 0700) != nil {
		return
	}
	f, err := os.CreateTemp(dir, ".kernel-*")
	if err != nil {
		return
	}
	defer os.Remove(f.Name())
	digest := sha256.Sum256(code)
	_, err = f.Write(digest[:])
	if err == nil {
		_, err = f.Write(code)
	}
	if f.Close() == nil && err == nil {
		_ = os.Rename(f.Name(), path)
	}
}
