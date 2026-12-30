//go:build hip && cgo

package renderer

/*
#cgo CXXFLAGS: -I/opt/rocm/include -D__HIP_PLATFORM_AMD__
#cgo LDFLAGS: -L/opt/rocm/lib -Wl,-rpath,/opt/rocm/lib -lamdhip64 -lhiprtc
#include <stdlib.h>
int hipTarget(char *target, int length, char *versions, int versionLength, char *message, int capacity);
int compileHIP(const char *source, const char *target, void **output, size_t *length, char *message, int capacity);
int renderHIP(const void *code, unsigned char *pixels, int width, int height, int depth,
 const float *scene, int count, char *message, int capacity);
*/
import "C"
import (
	_ "embed"
	"errors"
	"image"
	"unsafe"
)

//go:embed hip/raytrace.hip
var hipSource string

// RayTraceHIP executes the fixed scene on the first visible AMD GPU.
func RayTraceHIP(width, height, depth int) (*image.RGBA, error) {
	if err := validateTrace(width, height, depth); err != nil {
		return nil, err
	}
	// Flat float records avoid Go/C++ struct alignment differences.
	data := []C.float{C.float(lightPosition.X), C.float(lightPosition.Y), C.float(lightPosition.Z), floorY}
	for _, s := range spheres {
		c := s.surface.color
		data = append(data, C.float(s.center.X), C.float(s.center.Y), C.float(s.center.Z), C.float(s.radius),
			C.float(c.X), C.float(c.Y), C.float(c.Z), C.float(s.surface.reflection))
	}
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	var target [512]C.char
	var versions [128]C.char
	var message [4096]C.char
	if C.hipTarget(&target[0], C.int(len(target)), &versions[0], C.int(len(versions)), &message[0], C.int(len(message))) != 0 {
		return nil, errors.New(C.GoString(&message[0]))
	}
	path := kernelPath(hipCacheDir(), hipSource, C.GoString(&target[0]), C.GoString(&versions[0]))
	run := func(code []byte) C.int {
		return C.renderHIP(unsafe.Pointer(&code[0]), (*C.uchar)(&img.Pix[0]), C.int(width), C.int(height), C.int(depth), &data[0], C.int(len(spheres)), &message[0], C.int(len(message)))
	}
	if code := readKernel(path); code != nil {
		switch run(code) {
		case 0:
			return img, nil
		case 2: // The driver rejected the cached module. Recompile below.
		default:
			return nil, errors.New(C.GoString(&message[0]))
		}
	}
	source := C.CString(hipSource)
	defer C.free(unsafe.Pointer(source))
	var binary unsafe.Pointer
	var size C.size_t
	status := C.compileHIP(source, &target[0], &binary, &size, &message[0], C.int(len(message)))
	defer C.free(binary)
	if status != 0 {
		return nil, errors.New(C.GoString(&message[0]))
	}
	if size == 0 {
		return nil, errors.New("HIP compiler returned empty code")
	}
	code := unsafe.Slice((*byte)(binary), int(size))
	if run(code) != 0 {
		return nil, errors.New(C.GoString(&message[0]))
	}
	writeKernel(path, code)
	return img, nil
}
