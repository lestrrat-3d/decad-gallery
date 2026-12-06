# Bear trap toy part steps

Verify each solved sketch as fully constrained, with zero degrees of freedom, no redundant constraints,
and no conflicts. Extrude or revolve only a valid profile. Coordinates and dimensions are in millimeters.

## Base

1. In XY, sketch a rectangle from (0,0) to (64,200). Anchor its first corner to the origin and constrain
   its width and height. Extrude 6 along +Z, then translate (-32,-100,0). Chamfer the complete outer
   boundary of both Z = 0 and Z = 6 faces by 0.5 in one operation.
2. Make eight 12 × 4 rectangles anchored and dimensioned in their own XY sketches. Extrude each 20 and
   translate its minimum corner to (x-6,y-2,4), for x = ±22 and y = -90, -70, 70, 90. Union all nine
   solids in one call.
3. For each x = ±22, use a sketch frame with origin (x,-100,17), U = +X and V = -Z. Constrain an R1.3
   circle at its origin. Extrude it 200 along the frame normal and cut the base.

## Jaw

1. In XY, anchor the outline to the sketch origin. Make an R86 outer arc from (0,-86) to (0,86), R6
   end arcs centered at (0,±80), and R74 inner arcs. Constrain the end centers and ends vertically to
   the origin, and dimension the centers and outer radius.
2. Let `alpha = acos((71² + 73² - 36)/(2·71·73))`. For each angle -60, -40, -20, 20, 40, 60 degrees,
   create a tip center at polar (73, angle), root centers at polar (71, angle ± alpha), and inner-arc
   contacts at polar (74, angle ± alpha). Put each tip/root contact halfway between its two centers.
   Create an R3 tip arc and two R3 root arcs. Dimension the tip center in X and Y; constrain both roots
   tangent to the tip and each adjoining R74 inner arc. Join successive roots with R74 arcs.
3. Let `xf = sqrt(71² - 7²)`. The central extension has root centers (xf,±7), inner contacts
   `(xf·74/71, ±7·74/71)`, and root-to-extension contacts (xf,±4). Use R3 root arcs. Draw horizontal
   sides to (20,-4) and (27,4). Close the extension with the R4 arc centered at (20,0), the vertical
   segment from (16,0) to (16,12), the R4 arc centered at (20,12), the vertical segment from (24,12)
   to (24,7), and the R3 arc centered at (27,7). Constrain the lines horizontal or vertical as drawn,
   all joined arcs tangent to their lines, and the upper line 4 from (20,0). Connect both R3 roots to
   the R74 inner arcs with tangent constraints. Solve, verify, select the valid closed outline, and extrude 7.
4. Make the bore sketch in a frame with origin (0,-100,3.5), U = +X and V = -Z. Constrain an R1.35 circle
   at the origin; verify it and retain its profile for the cut.
5. In the arm frame with origin (0,87.5,3.5), U = +X and V = +Z, draw a construction reference 20 long
   horizontally from the origin. Draw a construction axis at 42 degrees and length `hypot(5.7,8)`. At its
   endpoints, draw R2 semicircles connected by tangent lines. Constrain both radii, axis angle and length,
   and four tangencies; solve and verify. Extrude the capsule 3 along the frame normal and union it to the
   jaw. Fillet the complete concave arm-to-jaw wall chain of five edges at R1.5 in one operation.
6. Extrude the saved bore profile 200 along its frame normal, then cut it from the rounded jaw. Tessellate
   at 0.05 with VerifyAll. Check sections normal to Z and record the one known tip.

## Cup

1. Build a sketch frame with origin at the world origin, U = (cos(-5°),0,sin(-5°)), V = +Y. Draw a section
   through (6.3,86.5), (8.3,86.5), (8.3,93), (8.8,93.5), and (6.3,93.5), closing at the first point.
   Constrain the bottom and floor horizontal, the inner and outer walls vertical, and the listed coordinates.
   Fillet the inner wall/floor corner R1. Solve and verify; select the one valid profile without holes.
   Revolve it 254 degrees along +Y about the world Y axis.
2. In the frame at (0,95,0), U = +X and V = +Z, constrain concentric circles of diameters 17.6 and 2.7
   to the origin. Solve and verify. Select the valid profile with one hole and extrude it 2 along the frame
   normal. Union the disk and wall, which overlap by 0.5 in Y. Tessellate at 0.05 with VerifyAll.
