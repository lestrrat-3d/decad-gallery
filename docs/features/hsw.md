# Honeycomb Storage Wall knobs

The feature in `features/hsw` places snap-in knobs for RostaP's Honeycomb Storage Wall inside an outline, on a face of
a host body or as bodies of their own. The sizes and their source are in
[instructions.md](../../features/hsw/instructions.md), the operations in [steps.md](../../features/hsw/steps.md).

## API

`Params` holds `Outline`, `Holes`, `Count`, `Gap`, `Drop`, `DropRows`, `DropColumns`, `Margin` and `Orientation` (`FlatTop` or `PointTop`). `Rect(w, h)` makes a
rectangle outline. `DefaultParams()` is a 100 x 90 mm rectangle with every knob that fits.

| Function | Result |
| --- | --- |
| `Positions(p)` | every place a knob fits, with its number, row and column |
| `Layout(p)` | the knob centres after drops, gap and count, without building anything |
| `Place(ctx, doc, p, f)` | one body per knob, standing on the frame's plane |
| `Apply(ctx, doc, p, f, host)` | `host` with the knobs joined to it; `host` is retired |
| `BuildDemo(ctx, doc, p, thickness)` | a plate with knobs, and a patch of wall |

The frame's U and V span the plane of the outline, V points up the wall, and the knobs stand along U x V. To put knobs
on a face of your own part, give `Apply` a frame on that face with the normal pointing out of the part.

## Command

`features/hsw/cmd/hsw-knobs` writes a plate (`.stl` or `.3mf`) or knobs alone (`.3mf`); see the
[feature README](../../features/hsw/README.md).

## Build and images

```sh
go test ./features/hsw
go run ./tools/render -all -model hsw
```

The wall patch from `BuildDemo` exists for the fit checks and images. It is not a part to print.
