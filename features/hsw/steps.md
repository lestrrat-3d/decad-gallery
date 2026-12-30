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

1. Loft a hexagon 0.51 larger each side at z -0.01 to the knob hexagon at z 0.5.
2. Extrude the knob hexagon from z 0.5 to 7.5 and union it with the loft.
3. Cut a circle of radius 6.25 through it.
4. Build three tools facing +Y: the window (a rectangle with two rounded corners, extruded z 4 to 5), the slot (a
   stadium, extruded from z 4.98 past the tip) and the catch (its side profile extruded across the face, intersected
   with a 45 degree end profile extruded along the axis).
5. For each of the six faces, turn a copy of each tool onto the face; cut the window and the slot and union the catch.

Every sketch is verified fully constrained before it is used.

## 3. Place and join

Copy the knob to each centre, move it by the frame, and remove the source. `Apply` unions the host with all copies.

## 4. Demo

Extrude the outline by the thickness below z 0, cut the holes, chamfer the outline edges of both faces 0.5, then
apply the knobs with a margin of at least 0.5. The wall patch is a rectangle 8 thick, 14 past the outermost centres,
with a cell cut at each knob: four stacked hexagon lofts for the lead-in, cell, ledge and groove.
