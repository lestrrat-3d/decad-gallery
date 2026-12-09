# Bear trap toy steps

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
3. Chamfer both complete outer cap boundaries and both circular bore rims by 1 in one operation. Mirror a copy
   across X = 0. Union the ring and the measured barrel, then union the mirrored barrel with that result.

## Teeth

1. Use eleven centers at `85.5 + 14.4·(i-5)` degrees, where i = 0..10. Use middle = 0 and sense = 1.
2. On an XY frame at Z = middle-5, constrain concentric R60 and R68 circles, select the valid annulus with
   one hole, and extrude it 10 along +Z to make the clipping solid.
3. Let `radial = (cos(angle), sin(angle), 0)` and `tangent = (-sin(angle), cos(angle), 0)`. Make a frame
   at `59.7·radial + (0,0,middle)`, with U = `sense·tangent` and V = `(0,0,sense)`. Draw a closed trapezoid
   through (-5.037,5), (5.037,5), (2,-5), (-2,-5). Round its two tip corners R1. Dimension the base ends,
   constrain the tip line horizontal and 5 from the origin, and constrain the sides at angles derived from
   `atan2(10,3.037)`. Extrude its sole valid profile 8.6 along the frame normal and intersect with the annulus.
4. Union each clipped tooth with the jaw, one at a time. Tessellate the final body at 0.05 with VerifyAll.

The complete three-dimensional barrel transition and the assembled fit remain unverified.

The ring-to-barrel grooves have four known 135-degree inside turns at (X, Y, Z) =
(±61, 0, 10) and (±67, 0, 10) mm. A 0.5 mm tangent fillet needs 1.207 mm setback
on each face, but only 1.000 mm of ring land is available. The reference has gentler grooves.

## Pair

Copy the jaw, turn the copy 180 degrees about +Y, and place the jaws at X = -4.25
and +4.25. Turn the copy -10.5 degrees about +X through (0,-8,0). Both bores share
that X axis. The reference file's mirrored pose overlaps at the teeth, so this observed
pose opens it slightly; it is not a measured closed limit.

## Base

Build in this order; Decad cannot follow the lugs' R1 rounds with a root fillet if the chamfers come first.

1. Make the 248 x 64 x 10 plate as a box from (-124,-32,0).
2. For each lug make a sketch on Y = 20 or Y = -10 with U = +X and V = +Z. Draw the bottom line at Z = 4 from X = 105
   to 120, vertical sides up to Z = 19.5 and an R7.5 arc about (112.5, 19.5) over the top, tangent to both sides.
   Extrude it 10 along the frame normal (-Y) and union it with the plate. Fillet its two outer vertical edges, those
   through (105, ±20, 10) and (120, ±20, 10), R1 as tangent chains, which run on over the round top. Then fillet the
   concave root edge along X through (106, ±20, 10) R2 as a tangent chain.
3. For each post make a sketch on X = x with U = +Y and V = +Z. Draw the bottom line at Z = 4 from Y = -8 to 8,
   vertical sides up to Z = 32 and an R8 arc about (0, 32) over the top, tangent to both sides. Extrude it 5 along +X
   and union it with the base. Fillet its two vertical edges through (x, 8, 10) and (x + 5, 8, 10) R1 as tangent
   chains, which run down the other side. Fillet the post's root R2 as a tangent chain, seeded on its edge
   along X through (x + 1, -8, 10).
4. Chamfer the plate's top and bottom outer boundaries 0.5.
5. Cut a radius 5 rod along X at Y = 0, Z = 32 through the whole base. Cut the +X inner post's keyway: on X = 49.25
   sketch (-3.415, 22.51), (3.34, 22.51), (3.34, 28.76) and (-1.54, 28.76), extrude it 4.25, fillet its two side
   edges at X = 53.5 R1, the sloping one first in a call of its own, and cut it. Cut the +X outer post's keyway: on X = 71.75 sketch the trapezoid with corners
   (±3.127, 22.51) and (±1.252, 28.76), extrude it 7, and cut it. Cut copies of both tools turned 180 degrees about Z.
6. Cut a radius 4.5 rod along Y through (112.5, 0, 19.5). Cut the loop pin keyway: on Y = -15.1 sketch, with
   U = +X and V = +Z, the key's section with its -X side at X = 108.95, its sloping side 0.05 further out, from
   Z = 10.25 to 17.7. Extrude it 7.9 toward -Y, fillet its two side edges at Y = -15.1 R1, the sloping one first in a
   call of its own, and cut it. Decad refuses the sloping fillet when both edges go in one call, or when the sketch
   lies on the other end or its U runs along Z.
7. For each leg groove sketch a slot on Z = 8: two R0.5 arcs about (91.785, ±4.65) and (99.6, ±4.65) joined by
   tangent lines. Extrude it 3 and cut it.
8. Make a sketch on Y = 10 with U = +X and V = +Z. Draw a vertical line at X = 105 from the R18.042 circle about
   (112.5, 19.5) down to Z = -1, a horizontal line to X = 125, a vertical line up to the circle, and the circle's arc
   back to the start. Extrude it 20 along the frame normal (-Y), round its eight edges along X, along Z and on the
   arc R1, and cut it.
9. Tessellate the base at 0.05 with VerifyAll. Build the document with a chain tolerance of 0.01.

## Loop

1. On a frame at Z = 10.68 sketch the frame's outer outline and window as listed in instructions.md. Constrain lines
   horizontal or vertical, arcs tangent to their neighbours, the radii, the corner centres and the outline's X and Y
   extents by distances from the origin. Solve and verify, select the valid profile with one hole and extrude it 8.
2. Chamfer the long edges of the faces at Z = 10.68 and 18.68 by 0.5.
3. On a frame at Y = 9.5 with U = +X and V = +Z sketch the tongue: bottom and top lines at Z = 10.68 and 18.68 from
   X = 100, 45 degree flanks tangent to an R7.5 arc about (112.5, 19.5), and the end line at X = 100. Extrude it 19
   along the frame normal (-Y) and union it with the frame. Starting the tongue at X = 90, over the frame's 1 mm
   rounds, left the union faceted at a 0.45 mm mesh bound.
4. Cut a radius 4.35 rod along Y on the hinge. Cut the pocket box with R1 vertical edges. Tessellate at 0.05.

## Spring

1. Find the lower leg's angle about the coil axis by bisection: the leg leaves the coil's -Y end on the tangent at
   that angle, and with the loop at its angle the leg's tip clears the groove floor (Z = 8) by 0.05.
2. Build the coil with `torsionspring.Build`: wire 0.8, outside diameter 7.5, 10 body turns, legs 10.4 and 9,
   left-hand, with the legs spread by that angle.
3. Turn it by the helix's lead angle about the line along +X through the coil's far end (Z = the coil length), so the
   lower leg lies square to the coil axis.
4. Place it with a frame whose origin is the coil axis at (103, -4.65, 11.84), U along the coil radius to the lower
   leg's start and V = +Y, then turn it with the loop.

## Pins

1. Jaw pin: on X = 50.25 sketch the radius 4.5 circle about (Y, Z) = (0, 32) cut by the flat at Y = 3, and extrude
   it 27.5. Cut the key slot: on X = 74.5 sketch the triangle (-2.571, 26.76), (1.450, 26.76), (1.897, 31.228), and
   extrude it 4.25. Make the foot: on X = 50.25 sketch (-3, 22.76), (3, 22.76), (3, 28.76) and (-1.2, 28.76),
   extrude it 3, and chamfer its edges at X = 53.25 through (3, 22.76) and (-3, 22.76) by 1. Union it with the pin.
   Build it as one rod, slot, then foot; joining a separate foot piece first leaves a mesh the slot cut cannot follow.
2. Jaw key: on X = 74.75 sketch (±3, 22.76), (±1.5, 27.76), (1.75, 30.26) and (1, 30.26) and extrude it 3.
3. Turn a copy of the pin and the key 180 degrees about Z for the -X side.
4. Loop pin: on Y = 23.35 sketch the radius 4 circle about (X, Z) = (112.5, 19.5) cut by the flat at X = 109, and
   extrude it 43.7 toward -Y. Union the head plate, the lug outline from Z = 13.6 on Y = -20.35 extruded 2 toward -Y.
   Make the key: on Y = -15.35 sketch its section from Z = 10.5 to 17.7 with its -X side at X = 108.5, and extrude it
   4.99 toward -Y. At Y = -15.35 chamfer its sloping end edge 1 and its -X end edge 1.5. Union it, then cut away
   everything at X < 109 from Y = -23.35 to -14.35, so the head plate and the key stop at the flat's plane. Joining
   pieces already cut to that plane fails: Decad refuses a union of faces that lie in one plane.

## Trap

1. Build the base, one jaw and a copy, the spring and the loop. Pose each jaw at `JawLift` for the loop
   angle and the loop at its angle.
2. Build the pins and keys as in Pins.
3. Put the bodies in the Bases, Jaws, Loops, Loop Springs, Jaw Pins, Jaw Keys and Loop Pins containers.
