package renderer

import (
	"image"
	"testing"
)

func TestTriangleVisibility(t *testing.T) {
	for _, order := range [][]float64{{1, 2}, {2, 1}} {
		img := image.NewRGBA(image.Rect(0, 0, 4, 4))
		depth := make([]float64, 16)
		for _, z := range order {
			col := xyz(0, 1, 0)
			if z == 2 {
				col = xyz(1, 0, 0)
			}
			c := col.Scale(z)
			drawTriangle(img, depth, vertex{0, 0, z, c}, vertex{3, 0, z, c}, vertex{0, 3, z, c})
		}
		if img.RGBAAt(1, 1) != rgba(xyz(1, 0, 0)) || img.RGBAAt(3, 3).A != 0 {
			t.Errorf("incorrect coverage or depth for %v", order)
		}
	}
}

func TestLightweight(t *testing.T) {
	if _, err := Lightweight(0, 1); err == nil {
		t.Fatal("accepted zero width")
	}
	img, err := Lightweight(101, 101)
	if err != nil {
		t.Fatal(err)
	}
	center := img.RGBAAt(50, 50)
	if center.R <= center.G || center.R <= center.B {
		t.Errorf("expected red sphere at center, got %v", center)
	}
}
