package renderer

import (
	"fmt"
	"go-raytracer/internal/renderer/models"
	"image"
	"image/color"
	"math"
	"runtime"
	"sync"
)

func mix(a, b vec, weight float64) vec {
	return a.Scale(1 - weight).Add(b.Scale(weight))
}

func trace(r ray, depth int) vec {
	h, ok := closest(r, math.Inf(1))
	if !ok {
		return sky(r.Direction)
	}
	n := h.normal
	reflected := r.Direction.Sub(n.Scale(2 * r.Direction.Dot(n)))
	// Lift secondary rays off the surface to avoid hitting it again through roundoff.
	origin := h.point.Add(n.Scale(epsilon))
	toLight := lightPosition.Sub(origin)
	light := toLight.Normalize()
	local := h.surface.color.Scale(0.17)
	if cosine := n.Dot(light); cosine > 0 {
		_, blocked := closest(ray{Origin: origin, Direction: light}, toLight.Length())
		if !blocked {
			diffuse := h.surface.color.Scale(0.95 * cosine)
			specular := math.Pow(math.Max(0, reflected.Dot(light)), 80)
			local = local.Add(diffuse).Add(xyz(1, 1, 1).Scale(specular))
		}
	}
	if depth == 0 {
		return local
	}
	bounce := trace(ray{Origin: origin, Direction: reflected}, depth-1)
	return mix(local, bounce, h.surface.reflection)
}

func channel(linear float64) uint8 {
	return uint8(255*math.Sqrt(min(1, max(0, linear))) + 0.5)
}

// RayTrace renders the fixed scene. Depth counts additional mirror bounces.
func RayTrace(width, height, depth int) (*image.RGBA, error) {
	if err := validateTrace(width, height, depth); err != nil {
		return nil, err
	}
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	camera := models.NewCamera(float64(width*2), float64(height*2))
	parallelRows(height, func(y int) {
		for x := range width {
			img.SetRGBA(x, y, samplePixel(camera, x, y, depth))
		}
	})
	return img, nil
}

func samplePixel(camera *models.Camera, x, y, depth int) color.RGBA {
	// Average four subpixel samples in linear light before gamma correction.
	var sum vec
	for dy := range 2 {
		for dx := range 2 {
			sum = sum.Add(trace(camera.GetRayAt(2*x+dx, 2*y+dy), depth))
		}
	}
	return rgba(sum.Scale(0.25))
}

func rgba(c vec) color.RGBA {
	return color.RGBA{R: channel(c.X), G: channel(c.Y), B: channel(c.Z), A: 255}
}

func sky(direction vec) vec {
	return mix(xyz(0.82, 0.9, 1), xyz(0.09, 0.25, 0.55), math.Max(0, direction.Y))
}

func validateSize(width, height int) error {
	if width <= 0 || height <= 0 || width > 32_000_000/height {
		return fmt.Errorf("dimensions must be positive and total at most 32 million pixels")
	}
	return nil
}

func parallelRows(height int, draw func(int)) {
	rows := make(chan int)
	var wg sync.WaitGroup
	for range min(height, runtime.GOMAXPROCS(0)) {
		wg.Go(func() {
			for y := range rows {
				draw(y)
			}
		})
	}
	for y := range height {
		rows <- y
	}
	close(rows)
	wg.Wait()
}

func validateTrace(width, height, depth int) error {
	if err := validateSize(width, height); err != nil {
		return err
	}
	if depth < 0 || depth > 16 {
		return fmt.Errorf("depth must be between 0 and 16")
	}
	return nil
}
