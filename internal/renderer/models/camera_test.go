package models

import "testing"

func TestCameraRays(t *testing.T) {
	for _, tc := range []struct {
		name                string
		width, height, x, y int
		want                Vec3
	}{
		{"single pixel", 1, 1, 0, 0, Vec3{0, 0, -1}},
		{"top left", 4, 2, 0, 0, Vec3{-1.5, .5, -1}},
		{"bottom right", 4, 2, 3, 1, Vec3{1.5, -.5, -1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := NewCamera(float64(tc.width), float64(tc.height)).GetRayAt(tc.x, tc.y)
			if r.Origin != (Vec3{}) || !vecApproxEqual(r.Direction, tc.want.Normalize()) {
				t.Fatal(r)
			}
		})
	}
}

func TestProject(t *testing.T) {
	camera := NewCamera(640, 360)
	for _, p := range [][2]int{{0, 0}, {319, 180}, {639, 359}} {
		point := camera.GetRayAt(p[0], p[1]).PointAt(4)
		x, y, d := camera.Project(point)
		if !approxEqual(x, float64(p[0])) || !approxEqual(y, float64(p[1])) || !approxEqual(d, -1/point.Z) {
			t.Errorf("pixel %v projected to (%g,%g,%g)", p, x, y, d)
		}
	}
}
