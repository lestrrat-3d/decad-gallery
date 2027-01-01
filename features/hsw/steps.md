# Honeycomb Storage Wall knobs: Decad steps

These steps compile [instructions.md](instructions.md) into Sketch and Decad operations. Package `features/hsw`.

## Exported API

- `Params{Outline []Point; Holes [][]Point; Count, Gap int; Drop, DropRows, DropColumns []int; Margin float64;
  Orientation Orientation}`, `DefaultParams()`,
  `Rect(width, height)` and `Params.Validate()`.
- `Positions(p) ([]Position, error)` returns every place a knob fits, numbered, with its row and column.
- `Layout(p) ([]Point, error)` returns the knob centres after the drops, gap and count, without building anything.
- `Place(ctx, doc, p, f) (*Knobs, error)` adds the knobs as bodies. The frame's U and V span the outline's plane, V
  points up the wall, and the knobs stand along U x V.
- `Apply(ctx, doc, p, f, host) (*Knobs, error)` joins them to a face of `host`.
- `BuildDemo(ctx, doc, p, thickness) (*Demo, error)` builds a plate with the knobs and a wall patch.

## 1. Layout

No geometry. Shift the grid over one period, keep the cells whose knob fits, and pick the shift as the instructions say.

## 2. One knob, on the origin along +Z

All sketches lie on the knob's base plane, z 0, except the catch's side profile. A feature that begins higher starts at
an offset from its sketch.

1. Sketch the knob hexagon. Extrude it from z 0.5 to 7.5. Extrude it again from z 0.5 down to -0.01, widening by 45
   degrees, and union the two.
2. Sketch a circle of radius 6.25 and the six windows (rectangles with two rounded corners), one facing each side. Cut
   the circle right through, and all six windows at once from z 4 to 5.
3. Sketch the six slots (stadiums). Cut them all at once from z 4.98 past the tip.
4. Build one catch facing +Y: extrude its side profile across the face, and intersect it with a 45 degree end profile
   extruded along the axis. Repeat it in a circular pattern of six, and union all six with the knob at once.

Every sketch is verified fully constrained before it is used.

## 3. Place and join

Copy the finished knob straight to each centre in the frame, and move the original to the last one. `Apply` unions
the host with all copies.

## 4. Demo

Extrude the outline by the thickness below z 0, cut the holes, chamfer the outline edges of both faces 0.5, then
apply the knobs with a margin of at least 0.5. The wall patch is a rectangle 8 thick, 14 past the outermost centres,
with a cell cut at each knob: four stacked hexagon lofts for the lead-in, cell, ledge and groove.
