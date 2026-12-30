package main

import (
	"errors"
	"flag"
	"fmt"
	"go-raytracer/internal/renderer"
	"image"
	"image/png"
	"io"
	"os"
	"time"
)

func run(args []string, log io.Writer) error {
	flags := flag.NewFlagSet("raytracer", flag.ContinueOnError)
	flags.SetOutput(log)
	width := flags.Int("width", 1280, "image width in pixels")
	height := flags.Int("height", 720, "image height in pixels")
	device := flags.String("device", "cpu", "execution device: cpu or gpu (ROCm HIP, raytrace only)")
	mode := flags.String("mode", "raytrace", "renderer: raytrace or lightweight")
	depth := flags.Int("depth", 3, "reflection bounces (0-16, raytrace only)")
	output := flags.String("output", "render.png", "output PNG path")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected argument %q", flags.Arg(0))
	}
	if *output == "" {
		return errors.New("output path is empty")
	}
	if *device != "cpu" && *device != "gpu" {
		return fmt.Errorf("unknown device %q: choose cpu or gpu", *device)
	}
	start := time.Now()
	var img *image.RGBA
	var err error
	label := *mode
	switch *mode {
	case "raytrace":
		render := renderer.RayTrace
		if *device == "gpu" {
			render = renderer.RayTraceHIP
		}
		img, err = render(*width, *height, *depth)
		label = fmt.Sprintf("raytrace, %s, depth %d", *device, *depth)
	case "lightweight":
		if *device != "cpu" {
			return errors.New("lightweight supports only --device cpu")
		}
		img, err = renderer.Lightweight(*width, *height)
	default:
		return fmt.Errorf("unknown mode %q: choose raytrace or lightweight", *mode)
	}
	if err != nil {
		return err
	}
	elapsed := time.Since(start)
	f, err := os.Create(*output)
	if err != nil {
		return err
	}
	encodeErr := png.Encode(f, img)
	closeErr := f.Close()
	if err := errors.Join(encodeErr, closeErr); err != nil {
		return err
	}
	fmt.Fprintf(log, "Rendered %dx%d in %s (%s) → %s\n", *width, *height, elapsed.Round(time.Microsecond), label, *output)
	return nil
}

func main() {
	err := run(os.Args[1:], os.Stderr)
	if err != nil && !errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(os.Stderr, "raytracer:", err)
		os.Exit(1)
	}
}
