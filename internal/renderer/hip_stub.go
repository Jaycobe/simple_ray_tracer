//go:build !hip || !cgo

package renderer

import (
	"errors"
	"image"
)

func RayTraceHIP(width, height, depth int) (*image.RGBA, error) {
	return nil, errors.New("GPU unavailable: rebuild with CGO_ENABLED=1 and -tags hip (see readme.md)")
}
