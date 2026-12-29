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
	// Sample pixel centers. Image rows start at the top, world Y points up.
	u := (float64(x) + 0.5) / c.width
	v := 1 - (float64(y)+0.5)/c.height
	point := c.lowerLeftCorner.Add(c.horizontal.Scale(u)).Add(c.vertical.Scale(v))
	return Ray{Origin: c.origin, Direction: point.Sub(c.origin).Normalize()}
}

// Project maps a point in front of the camera to pixel coordinates and inverse depth.
// Integer pixel coordinates denote centers, matching GetRayAt.
func (c *Camera) Project(point Vec3) (x, y, invZ float64) {
	p := point.Sub(c.origin)
	invZ = -1 / p.Z
	scale := cameraFocalLengthDefaultValue * invZ
	return (p.X*scale/c.horizontal.X+0.5)*c.width - 0.5,
		(0.5-p.Y*scale/c.vertical.Y)*c.height - 0.5, invZ
}
