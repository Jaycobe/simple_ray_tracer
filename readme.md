# simple ray tracer  

## CPU ray tracer

Run from the repository root with Go 1.27. The CLI needs no Wails or frontend build.

```sh
go run ./cmd/raytracer
go run ./cmd/raytracer --mode lightweight --output preview.png
go run ./cmd/raytracer --depth 0 --output direct.png
go run ./cmd/raytracer --width 1920 --height 1080 --depth 3 --output hd.png
```

The default render writes a 1280×720 image to `render.png`. Existing output files
are overwritten. Use positive dimensions up to 32 million pixels total.
Reported render time excludes PNG encoding.

Use `--mode lightweight` for a quick CPU preview of the same scene. It projects
sphere meshes into triangles, interpolates vertex colors, and uses a depth buffer
to resolve overlaps. It skips shadows, reflections, highlights, and supersampling.
`--depth` only affects `--mode raytrace` (the default).

Compare the checkerboard in `render.png` and `direct.png`. At depth zero,
shadows and bright highlights remain, but the reflected spheres disappear.
Each additional depth level allows one more mirror bounce (default 3, maximum 16).

Edit the sphere positions, materials, and floor in `internal/renderer/scene.go`.
Camera rays originate in `internal/renderer/models/camera.go`. Lighting and
reflections are calculated in `internal/renderer/trace.go`.

## Optional GPU ray tracing with ROCm HIP

CPU builds require no ROCm packages. GPU rendering uses the first visible AMD
device, cgo, a C++ compiler, HIP headers, and the HIP and HIPRTC libraries.
HIPRTC compiles the embedded kernel at runtime. No separate hipcc step is needed.

### Ubuntu 24.04 setup

Check [AMD's compatibility matrix](https://rocm.docs.amd.com/en/latest/compatibility/compatibility-matrix.html)
for your exact GPU, operating system, and ROCm release. On a fresh installation,
follow [AMD's Ubuntu instructions](https://rocm.docs.amd.com/projects/install-on-linux/en/latest/install/install-methods/package-manager/package-manager-ubuntu.html)
to configure the driver and AMD apt repository first. Keep headers and libraries
on the same ROCm release. These commands assume AMD packages under `/opt/rocm`.

```sh
sudo apt update
apt-cache policy hip-runtime-amd hip-dev
sudo apt install build-essential hip-runtime-amd rocminfo
sudo usermod -aG render "$USER"
```

Sign out of the desktop completely and sign back in. Check GPU visibility
before building. Expect a GPU agent such as `gfx1103` on a Radeon 780M.

```sh
id -nG
ls -l /dev/kfd /dev/dri/render*
/opt/rocm/bin/rocminfo | grep gfx
```

If the account is already in `getent group render` but the current shell lacks
the group, run `newgrp render` to start a shell with GPU access. Verify again
with `id -nG` and `rocminfo`.

Install the development headers with `sudo apt install hip-dev`. This can pull
in a large LLVM toolchain. To save space on ROCm 6.2.3, use the following
alternative to extract just the development package locally. Run it in the
shell you will use to build. Repeat the export in new shells.

```sh
(
    set -e
    mkdir -p "$HOME/.local/share/raytracer-hip"
    cd "$HOME/.local/share/raytracer-hip"
    apt download "hip-dev=$(dpkg-query -W -f='${Version}' hip-runtime-amd)"
    dpkg-deb -x hip-dev_*.deb .
)
export CGO_CXXFLAGS="-I$HOME/.local/share/raytracer-hip/opt/rocm-6.2.3/include"
```

### Render and verify

From the repository root, use the `hip` build tag and request the GPU explicitly.

```sh
CGO_ENABLED=1 go run -tags hip ./cmd/raytracer --device gpu --output gpu.png
go run ./cmd/raytracer --device cpu --output cpu.png
HIP_TEST_GPU=1 CGO_ENABLED=1 go test -tags hip ./internal/renderer -run TestHIPParity -count=1
```

Compare sphere edges, shadows, and checkerboard reflections. Small differences
are expected from GPU float32 arithmetic. GPU timings include initialization,
kernel compilation on cache misses, and memory transfers. Lightweight mode remains CPU-only.

If HIP reports no device, check that your current session can read and write
`/dev/kfd` and the render node. Restart any IDE or terminal launched before
the group change. If `rocminfo` still shows no GPU, check driver and ROCm
support for the exact APU. Compiling for an architecture does not guarantee
runtime support. GPU requests fail explicitly when HIP is unavailable.

### HIP kernel cache

The first successful GPU render saves compiled code in `.cache/hip/` at the
repository root. Subsequent CLI launches reuse it across resolutions, scenes,
and reflection depths. The kernel source, GPU target, HIP runtime version,
and HIPRTC version determine the cache key. Git ignores the cache.

To measure a cold start, move the matching `.bin` file out of that directory.
Run the same GPU command twice and compare the reported render times.
The renderer recompiles damaged or rejected entries. It also works without
a writable checkout or when built with `-trimpath`, but skips caching.

## Roadmap

- [ ] .obj models support
- [ ] setting up scene in lightweight mode
- [x] choose between CPU and ROCm HIP for ray tracing
- [ ] volumetric fog?
