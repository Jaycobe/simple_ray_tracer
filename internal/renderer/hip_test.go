//go:build hip && cgo

package renderer

import (
	"math"
	"os"
	"testing"
)

func TestHIPParity(t *testing.T) {
	if os.Getenv("HIP_TEST_GPU") != "1" {
		t.Skip("set HIP_TEST_GPU=1 on a ROCm host")
	}
	for _, depth := range []int{0, 3} {
		// Odd sizes exercise partially filled edge blocks.
		cpu, err := RayTrace(321, 181, depth)
		if err != nil {
			t.Fatal(err)
		}
		gpu, err := RayTraceHIP(321, 181, depth)
		if err != nil {
			t.Fatal(err)
		}
		var total float64
		for i, c := range cpu.Pix {
			total += math.Abs(float64(c) - float64(gpu.Pix[i]))
		}
		if mean := total / float64(len(cpu.Pix)); mean > 0.5 {
			t.Errorf("depth %d: mean channel error %g", depth, mean)
		}
	}
}

func TestKernelCache(t *testing.T) {
	dir := t.TempDir()
	path := kernelPath(dir, "source", "gfx1103", "6.2")
	if readKernel(path) != nil {
		t.Fatal("unexpected cache hit")
	}
	code := []byte("compiled kernel")
	writeKernel(path, code)
	if got := readKernel(path); string(got) != string(code) {
		t.Fatalf("cached code = %q", got)
	}
	for _, tc := range []struct{ name, source, target, version string }{
		{"source", "changed", "gfx1103", "6.2"},
		{"target", "source", "gfx1100", "6.2"},
		{"version", "source", "gfx1103", "6.3"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if readKernel(kernelPath(dir, tc.source, tc.target, tc.version)) != nil {
				t.Fatal("reused incompatible code")
			}
		})
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	data[len(data)-1] ^= 1
	for _, bad := range [][]byte{data, data[:2]} {
		if err := os.WriteFile(path, bad, 0600); err != nil {
			t.Fatal(err)
		}
		if readKernel(path) != nil {
			t.Fatal("accepted damaged code")
		}
	}
	writeKernel(path, code)
	if string(readKernel(path)) != string(code) {
		t.Fatal("failed to replace damaged cache")
	}
}
