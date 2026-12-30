package main

import (
	"errors"
	"flag"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestRun(t *testing.T) {
	path := filepath.Join(t.TempDir(), "scene.png")
	if err := run([]string{"--width", "48", "--height", "27", "--output", path}, io.Discard); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != 48 || img.Bounds().Dy() != 27 {
		t.Fatal(img.Bounds())
	}
	if err := run([]string{"--help"}, io.Discard); !errors.Is(err, flag.ErrHelp) {
		t.Fatal(err)
	}
	if err := run([]string{"--width", "0"}, io.Discard); err == nil {
		t.Fatal("accepted zero width")
	}
}

func TestMode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mode.png")
	render := func(mode string) string {
		t.Helper()
		args := []string{"--width", "64", "--height", "36", "--output", path}
		if mode != "" {
			args = append(args, "--mode", mode)
		}
		if err := run(args, io.Discard); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	original := render("")
	if render("raytrace") != original {
		t.Fatal("default must be raytrace")
	}
	if render("lightweight") == original {
		t.Fatal("lightweight returned raytraced image")
	}
	if err := run([]string{"--mode", "unknown", "--output", path}, io.Discard); err == nil {
		t.Fatal("accepted unknown mode")
	}
}

func TestInvalidDevice(t *testing.T) {
	for _, args := range [][]string{{"--device", "unknown"}, {"--device", "gpu", "--mode", "lightweight"}} {
		if err := run(args, io.Discard); err == nil {
			t.Errorf("accepted %v", args)
		}
	}
}
