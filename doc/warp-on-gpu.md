# Sculpting Organic Shapes with Warp & Rendering 100% on GPU

This guide documents the proven pattern for building continuous, sculpted
vehicles and organic forms in **pure declarative YAML** using `scrith/scene/shape/warp`
and rendering them **100% natively on Metal (`--renderer gpu-native`)**.

## 1. Stop Stacking Boxes & Cylinders — Start with `warp-profile` + CSG

Instead of assembling a fairing from separate `box` and `body` lofts (which
leave hard seams and stepped bumpers), author **one continuous base solid** and
carve smooth recesses with `subtract:` + `smooth-radius:`:

```yaml
- name: hull/sculpted-fairing
  shape: warp-profile
  knots:
    - {at: [0,0.10,-0.88], tangent: [0,0,1.76]}
    - {at: [0,0.10,0.88], tangent: [0,0,1.76]}
  up: [0,1,0]
  start-profile: [2.22,1.68,0.52] # [halfWidth, halfHeight, cornerRadius]
  end-profile: [2.18,1.68,0.52]
  subtract:
    - shape: warp-tube
      mirror: true
      start: [2.52,0.06,-1.20]
      end: [2.52,0.06,1.20]
      start-radius: 0.92
      end-radius: 0.92
      smooth-radius: 0.34
      feature: hull/thruster-waist
    - shape: warp-tube
      start: [0,-0.68,-1.25]
      end: [0,-0.68,-0.52]
      start-radius: 0.96
      end-radius: 0.86
      smooth-radius: 0.16
      feature: hull/sphere-recess
```

Available checked Warp shapes in `manufactory/manufacture/vehicle_warp.go`:
- `warp-profile` — tapered/twisted `RoundedRect` sweep along a Hermite curve
- `warp-sweep` — circular tube swept along an arbitrary spline
- `warp-tube` — analytic straight/tapered rod or hollow cylinder
- `warp-coons` — doubly-curved bilinear Coons shell with UV grooves/slot arrays
- `combine:` (`op: smooth-union` / `smooth-radius`) and `subtract:` (`SmoothDifference`)

## 2. How Warp Renders 100% on Metal (`gpu-native`)

`slayer/gpu/parts.go` handles `case warp.Solid:` by contouring every Warp
solid into a closed, smooth-normal triangle mesh onto the native Metal BVH:

1. Compute local `b := solid.Bounds()`, `longest := max(span.X, span.Y, span.Z)`.
2. Choose bounded pitch `pitch := longest / 72.0` with a 2-cell margin.
3. **Critical coordinate invariant:** `voxel.Grid.FieldSurfaceWith` centers its
   output vertices around `(0, 0, 0)` via `skin.grid.centre(0, 0, 0)`. Always
   use:
   ```go
   center := b.Min.Add(b.Max).Scale(0.5)
   shifted := func(p maths.Vec) (float64, voxel.Voxel) {
       return baseField(center.Add(p))
   }
   local := maths.NewSubspace(center, maths.Identity, 1).Within(space)
   ```
   Using `b.Min - pad` instead of `center` shifts the mesh by half its bounding
   box and clips/offsets it against sibling parts.
4. Call `grid.FieldSurfaceWith(shifted, voxel.FieldFinish{Tolerance: pitch * 0.25, Smoothing: 0.85})`
   and submit the resulting mesh to Metal via `encoded.stand(...)`.

Verified result on `triton-36000-2`:
- CPU preview (`640×360`, `4 spp`): `2m 38s`
- Metal `gpu-native` (`1280×720`, `16 spp`): `36–38 s` (16× more rays, 12
  software fallbacks out of 10.6M refined hits).

## 3. Glass & Transparency

Opaque blue glazing turns interiors pure black under path tracing. Use a true
dielectric material (`Through > 0`, `Index` matching acrylic `1.49` or glass
`1.50`) so Fresnel sky/ocean reflections and interior light transmission both
work physically:

```go
showcaseGlass: {Name: "smoked glazing", Colour: maths.RGB(.78, .90, .96), Gloss: .95, Index: 1.49, Through: .92}
```

## 4. Ducts & Nacelles

In `manufactory/manufacture/vehicle_duct.go`:
- Set `corner == min(halfWidth, halfHeight)` for **true circular/elliptical**
  nacelles (e.g. A-12 J58 inlets) instead of rounded shoeboxes.
- Pass optional 9th column `cantDeg` (`|cant| <= 45°`) to roll-cant intakes
  symmetrically across left/right (e.g. F-14 raked cheek intakes).

## 5. Verification Checklist for Every New Vehicle

1. Author the vessel in **pure YAML** under `manufactory/manufacture/vehicles/`.
2. Register the kind in `slayer/set/ecosystem-v2.schema.json`.
3. Render **on Metal** (`slayer draw --renderer gpu-native --spp 16`) directly to
   `${SLAYER_ROOT}/renders/frames/<date>-<set>/` (never commit PNGs
   to git repos).
4. Inspect bow-on + 3/4 renders visually against saved reference photos.
