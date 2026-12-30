# Honeycomb Storage Wall knobs

## Purpose

Put snap-in knobs for RostaP's Honeycomb Storage Wall on a part. The caller gives an outline in a plane; the feature
places knobs on the wall's grid, only where a whole knob fits, and joins them to the face or returns them as bodies.
All dimensions are in millimeters.

## Source

[Honeycomb storage wall](https://www.printables.com/model/152592-honeycomb-storage-wall) by RostaP, CC BY-NC. The
sizes below were measured from its published `insert-empty.stl` and `wall-honeycomb-106x89-fixed.stl`.

## Wall

| Size | Value |
| --- | --- |
| Cell, across flats | 20 |
| Cell centres apart | 23.6 |
| Wall depth | 8 |
| Lead-in at the front face | 0.4 wider each side, 0.5 deep |
| Groove behind the cell | widens from depth 5.1 to 22 across flats at depth 6, and stays so to the back |

Cells lie in columns 23.6 x sqrt(3)/2 apart, every other column shifted by 11.8 (flat face at the top). With a corner
at the top the grid is turned a quarter turn.

## Knob

z is measured from the face the knob stands on.

| Size | Value | Original |
| --- | --- | --- |
| Across flats | 19.7 | same |
| Length | 7.5 | same |
| Bore | round, radius 6.25 | hexagon, 13.4 across flats |
| Slot behind each strip | 8.25 to 9.05 from the axis, 8 long, from z 5 to the tip, round ends | same, square ends |
| Snap strip | 0.8 thick, attached at both ends | same |
| Catch | stands 10.37 from the axis, from z 5 to 7.1 | same reach and height |
| Window under each strip | z 4 to 5, 6 wide, inner corners rounded 0.6 | 8 wide |
| Root | 0.5 chamfer onto the face | sharp |

Changes from the original:

- The bore leaves 2 mm of wall behind each slot, where the original leaves 1.55.
- The window is 6 wide, so the strip's underside prints as a 6 mm bridge. This makes the strip stiffer than the
  original's.
- The catch's lower face is flat at 45 degrees and its ends are cut at 45 degrees, so it needs no support and no
  rounds.
- The root chamfer fits inside the wall's lead-in.
- The slot starts 0.02 below the strip and the knob's foot 0.01 inside its face. Neither changes the fit; they keep
  Decad's corner check from meeting faces that only touch or share a plane.

## Fit

A knob has 0.15 each side in a cell, as the original does. This is below the gallery's 0.2 Tight clearance: the wall
is someone else's printed part and its insert fit is kept. The catches touch nothing when seated and hook the groove
when the part is pulled.

## Placement

A knob fits when a hexagon reaching 10.37 toward each face, grown by the margin, lies inside the outline and outside
every hole. The grid is shifted in 0.25 steps to fit the most knobs, then to centre them. The places that fit are
numbered from the top row down and left to right; rows are the distinct heights and columns the distinct places
across.

Positions are then removed in this order:

1. `DropRows`, `DropColumns` and `Drop` remove positions by row, column and number. A name that does not exist is an
   error.
2. `Gap` goes through the rest in number order and keeps each one more than `Gap` steps from every knob kept. A step
   joins positions as close as any two in the layout, so it runs along a single row or column, or to any of the six
   neighbouring cells in an area.
3. `Count` takes that many as far apart as possible, starting high up. More than are left is an error that says how
   many can be placed.

## Printing

The plate prints with its back face on the bed and the knobs pointing up.

## Retained sharp corners

- The ends of the slot are full rounds of radius 0.4. The slot is 0.8 wide, too narrow for two 0.5 rounds, and the
  gallery's corner rule asks for a full round there.
- The floors of the window and of the slot meet their walls in sharp edges, as in the original.
- The snap strip is 0.8 thick, below the gallery's 1.2 for parts that bend. A 1.2 strip would strain far past what
  printed plastic takes at this length.
- The outline's own corners are the caller's.

## Known limit

Decad holds each knob as a mesh within 0.04 of the true surfaces. Exported files carry that error. It also stops the
overlap check and the corner check in `demo_test.go` from reaching a verdict.
