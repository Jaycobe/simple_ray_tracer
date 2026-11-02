package models

const (
	cameraViewportHeightDefaultValue = 2.0
	cameraFocalLengthDefaultValue    = 1.0
)

type Camera struct {
	width, height float64

	vertical   Vec3
	horizontal Vec3

	lowerLeftCorner Vec3

	origin Vec3
}

func NewCamera(width, height float64) *Camera {
	res := &Camera{
		width:  width,
		height: height,
		origin: Vec3{0, 0, 0},
	}

	aspectRatio := res.width / res.height
	viewportHeight := cameraViewportHeightDefaultValue
	viewportWidth := viewportHeight * aspectRatio
	focalLength := cameraFocalLengthDefaultValue

	res.horizontal = Vec3{viewportWidth, 0, 0}
	res.vertical = Vec3{0, viewportHeight, 0}

	halfH := res.horizontal.Scale(.5)
	halfV := res.vertical.Scale(.5)
	res.lowerLeftCorner = res.origin.Sub(halfH).Sub(halfV).Sub(Vec3{0, 0, focalLength})

	return res
}

func (c *Camera) GetRayAt(x, y int) Ray {
	u := float64(x) / (c.width - 1)
	v := (c.height - 1 - float64(y)) / (c.height - 1)

}
