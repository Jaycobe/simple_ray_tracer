package renderer

import (
	"bytes"
	"math"
	"testing"
)

func TestSphereIntersection(t *testing.T) {
	s := sphere{center: xyz(0, 0, -3), radius: 1}
	for _, tc := range []struct {
		name              string
		origin, direction vec
		limit, want       float64
	}{
		{"nearest", vec{}, xyz(0, 0, -1), 10, 2},
		{"inside", s.center, xyz(1, 0, 0), 10, 1},
		{"tangent", xyz(1, 0, 0), xyz(0, 0, -1), 10, 3},
		{"behind light", vec{}, xyz(0, 0, -1), 1, 0},
		{"behind camera", vec{}, xyz(0, 0, 1), 10, 0},
		{"miss", vec{}, xyz(1, 0, 0), 10, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := s.intersect(ray{Origin: tc.origin, Direction: tc.direction}, tc.limit)
			if ok != (tc.want > 0) || ok && math.Abs(got-tc.want) > 1e-9 {
				t.Fatalf("got %v, %v", got, ok)
			}
		})
	}
}

func TestFloor(t *testing.T) {
	r := ray{Direction: xyz(0, -1, 0)}
	h, ok := closest(r, 10)
	if !ok || h.point != xyz(0, floorY, 0) || h.normal != xyz(0, 1, 0) {
		t.Fatal(h)
	}
	if _, ok := closest(ray{Direction: xyz(1, 0, 0)}, 10); ok {
		t.Fatal("parallel ray hit floor")
	}
	if trace(r, 0) == trace(r, 1) {
		t.Fatal("expected reflected sky")
	}
}

func TestRender(t *testing.T) {
	for _, args := range [][3]int{{0, 1, 0}, {1, -1, 0}, {math.MaxInt, 2, 0}, {1, 1, -1}, {1, 1, 17}} {
		if _, err := RayTrace(args[0], args[1], args[2]); err == nil {
			t.Errorf("accepted %v", args)
		}
	}
	a, err := RayTrace(64, 36, 3)
	if err != nil {
		t.Fatal(err)
	}
	b, err := RayTrace(64, 36, 3)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a.Pix, b.Pix) {
		t.Fatal("inconsistent output")
	}
}
