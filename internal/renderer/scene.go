package renderer

import (
	"go-raytracer/internal/renderer/models"
	"math"
)

type vec = models.Vec3
type ray = models.Ray

func xyz(x, y, z float64) vec { return vec{X: x, Y: y, Z: z} }

type material struct {
	color      vec
	reflection float64
}

type sphere struct {
	center  vec
	radius  float64
	surface material
}

type hit struct {
	point, normal vec
	surface       material
}

const floorY = -1.3
const epsilon = 1e-5

var lightPosition = xyz(-3, 5, -1)

var spheres = []sphere{
	{xyz(-1.85, -0.36, -3.75), 0.94, material{xyz(0.025, 0.48, 0.52), 0.22}},
	{xyz(0.46, 0, -4.35), 1.3, material{xyz(0.86, 0.12, 0.045), 0.24}},
	{xyz(1.56, -0.72, -2.65), 0.58, material{xyz(0.96, 0.55, 0.08), 0.42}},
}

// Substitute origin + t*direction into |point - center|² = radius².
func (s sphere) intersect(r ray, limit float64) (float64, bool) {
	offset := r.Origin.Sub(s.center)
	a := r.Direction.LengthSquared()
	halfB := offset.Dot(r.Direction)
	c := offset.LengthSquared() - s.radius*s.radius
	discriminant := halfB*halfB - a*c
	if discriminant < 0 {
		return 0, false
	}
	root := math.Sqrt(discriminant)
	t := (-halfB - root) / a
	if t <= epsilon {
		t = (-halfB + root) / a
	}
	return t, t > epsilon && t < limit
}

func closest(r ray, limit float64) (hit, bool) {
	var h hit
	found := false
	for _, s := range spheres {
		if t, ok := s.intersect(r, limit); ok {
			p := r.PointAt(t)
			h = hit{p, p.Sub(s.center).Scale(1 / s.radius), s.surface}
			limit, found = t, true
		}
	}
	// The floor is the horizontal plane y = floorY.
	if r.Direction.Y < 0 {
		t := (floorY - r.Origin.Y) / r.Direction.Y
		if t > epsilon && t < limit {
			p := r.PointAt(t)
			return hit{p, xyz(0, 1, 0), floorMaterial(p, t*t)}, true
		}
	}
	return h, found
}

func floorMaterial(p vec, distanceSquared float64) material {
	shade := 0.42
	if math.Mod(math.Floor(p.X)+math.Floor(p.Z), 2) != 0 {
		shade = 0.18
	}
	// Fade distant checks toward their average near the horizon.
	shade = 0.3 + (shade-0.3)*math.Min(1, 100/distanceSquared)
	return material{xyz(0.8, 0.9, 1).Scale(shade), 0.16}
}
