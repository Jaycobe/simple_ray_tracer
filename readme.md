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

## Roadmap

- [ ] .obj models support
- [ ] setting up scene in lightweight mode
- [ ] choose between gpu and cpu modes 
- [ ] volumetric fog?
