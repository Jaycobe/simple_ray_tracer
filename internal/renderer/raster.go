package renderer

import (
	"image"
	"math"

	"go-raytracer/internal/renderer/models"
)

// Lightweight draws the fixed scene with Gouraud-shaded sphere meshes.
func Lightweight(width, height int) (*image.RGBA, error) {
	if err := validateSize(width, height); err != nil {
		return nil, err
	}
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	camera := models.NewCamera(float64(width), float64(height))
	// All spheres sit above the floor, so it can be painted as a background.
	parallelRows(height, func(y int) {
		for x := range width {
			r := camera.GetRayAt(x, y)
			if r.Direction.Y >= 0 {
				img.SetRGBA(x, y, rgba(sky(r.Direction)))
				continue
			}
			t := floorY / r.Direction.Y
			p := r.PointAt(t)
			img.SetRGBA(x, y, rgba(diffuse(p, xyz(0, 1, 0), floorMaterial(p, t*t))))
		}
	})
	depth := make([]float64, width*height)
	for _, s := range spheres {
		drawSphere(img, depth, camera, s)
	}
	return img, nil
}

func diffuse(p, n vec, m material) vec {
	light := lightPosition.Sub(p).Normalize()
	return m.color.Scale(0.17 + 0.95*max(0, n.Dot(light)))
}

type vertex struct {
	x, y, invZ float64
	colorOverZ vec
}

func drawSphere(img *image.RGBA, depth []float64, camera *models.Camera, s sphere) {
	const stacks, slices = 24, 48
	var previous, current [slices]vertex
	for i := 0; i <= stacks; i++ {
		y, radius := math.Sincos(math.Pi * (float64(i)/stacks - 0.5))
		for j := range slices {
			sin, cos := math.Sincos(2 * math.Pi * float64(j) / slices)
			n := xyz(radius*cos, y, radius*sin)
			p := s.center.Add(n.Scale(s.radius))
			x, screenY, invZ := camera.Project(p)
			current[j] = vertex{x, screenY, invZ, diffuse(p, n, s.surface).Scale(invZ)}
		}
		if i > 0 {
			for j := range slices {
				k := (j + 1) % slices
				drawTriangle(img, depth, previous[j], previous[k], current[j])
				drawTriangle(img, depth, current[j], previous[k], current[k])
			}
		}
		previous = current
	}
}

// edge gives twice the signed area of the triangle formed with (x,y).
func edge(a, b vertex, x, y float64) float64 {
	return (b.x-a.x)*(y-a.y) - (b.y-a.y)*(x-a.x)
}

func drawTriangle(img *image.RGBA, depth []float64, a, b, c vertex) {
	area := edge(a, b, c.x, c.y)
	if math.Abs(area) < 1e-10 {
		return
	}
	w, h := img.Rect.Dx(), img.Rect.Dy()
	left := max(0, int(math.Ceil(min(a.x, b.x, c.x))))
	right := min(w-1, int(math.Floor(max(a.x, b.x, c.x))))
	top := max(0, int(math.Ceil(min(a.y, b.y, c.y))))
	bottom := min(h-1, int(math.Floor(max(a.y, b.y, c.y))))
	for y := top; y <= bottom; y++ {
		for x := left; x <= right; x++ {
			// Barycentric weights are nonnegative inside the triangle.
			u := edge(b, c, float64(x), float64(y)) / area
			v := edge(c, a, float64(x), float64(y)) / area
			t := 1 - u - v
			if min(u, v, t) < -1e-10 {
				continue
			}
			// Reciprocal depth interpolates linearly in screen space. Larger is closer.
			invZ := u*a.invZ + v*b.invZ + t*c.invZ
			index := y*w + x
			if invZ <= depth[index] {
				continue
			}
			depth[index] = invZ
			col := a.colorOverZ.Scale(u).Add(b.colorOverZ.Scale(v)).Add(c.colorOverZ.Scale(t))
			img.SetRGBA(x, y, rgba(col.Scale(1/invZ)))
		}
	}
}
