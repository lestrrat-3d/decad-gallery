# Bear trap toy jaw steps

All dimensions are in millimeters. Solve and verify every sketch as fully constrained, with zero degrees
of freedom, no redundant constraints, and no conflicts.

## Ring

1. Make an XY sketch at Z = 5. About its origin draw R68 and R60 arcs from positive X to negative X through
   positive Y. Join their endpoints with radial lines. Constrain all four ends horizontally to the origin,
   and constrain the two radii. Select the sole valid profile and extrude it 10 along +Z.

## Negative-X barrel

1. Make a sketch at X = -60 with U along +Z and V along +Y. Its sketch coordinates are reference Y and
   reference Z minus the ring center height. Draw the outside R8 semicircle centered at (0,-8), from (0,0)
   through negative U to (0,-16). Add a horizontal line to (15-5√2,-16), an R5 arc centered at
   (15-5√2,-11) ending at (15-2.5√2,-11-2.5√2), a 45-degree line to (15,-11), a vertical line to
   (15,0), and a horizontal line to (0,0). Draw the concentric R5 bore circle.
2. Constrain the center to (0,-8), the semicircle ends vertically to that center, both radii, the horizontal
   and vertical lines, both R5 transition tangencies, and the 45-degree slope. Dimension the outer wall at
   U = 15 and its lower end at V = -11. Select the unique valid profile with one hole and extrude it 8
   along the frame normal (-X).
3. Chamfer both complete outer cap boundaries and both circular bore rims by 1 in one operation. Union the
   result with the ring without overlap. Tessellate the joined body at 0.05 with VerifyAll.

The opposite barrel, teeth, and any unmeasured transition remain future work.
