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

## Base and pivot study

1. On XY, sketch and extrude the 240 x 64 x 6 base. Sketch each post rectangle and the stop
   rectangle, solve and verify the sketch, extrude it from Z = 4, and fillet its four vertical
   edges R1. Sketch the 5 x 5 seat post the same way at (76,-25,4), extrude it 12 and fillet its
   vertical edges R1. Union the six upright bodies with the base. Fillet all 48 concave root edges R2
   as tangent chains.
2. On a frame at (-120,0,32) with U = +Y and V = +Z, sketch a concentric R5 circle. Solve and
   verify the sketch, extrude 240 along +X and cut it from the base. Verify the resulting solid
   at 0.05 mm and check four R5 cylindrical bore faces parallel to X.
3. Build the two jaws and transform them by X = -4.25 and +4.25 with a 180 degree turn of the
   latter around Y. Turn the second jaw about the common pivot by -38 degrees for closed or -50
   degrees for set. Rotate both by +90 degrees about X and translate by (0,0,40).
4. Build purchased hardware envelopes as cylinders and annuli on the X axis at Y = 0, Z = 32.
   Use the positions in instructions.md. Verify each sketch and final body. Place the hardware
   and jaws in named containers. Check the actual base, jaws and hardware in both poses.

## Spring, seat and anchor

1. Build the torsion spring with 1.2 wire, 21.1 outside diameter, 6 turns, 28 legs, left hand, and a
   leg angle of 150 + (jaw angle + 38) degrees. Turn it 90 degrees about +Y, translate by (79.1,0,32)
   and turn it -120 degrees about +X through (0,0,32).
2. Take the lower leg tip from the path start and its direction from the helix start (r,0,0), with
   r = (21.1 - 1.2)/2. Take the upper leg tip from the path end and its direction from the helix end,
   turned 2π·turns about -Z for the left-hand coil. Require both directions to have unit length.
3. For each leg bore make a frame 5 mm inside the tip, U across the leg in XY and V = leg × U.
   Sketch a circle at the origin with its radius constrained, verify it, and extrude it along the
   leg. Cut the radius 1.0 seat bore, 12 long, from the base and verify the base at 0.05 with VerifyAll.
4. In the jaw's frame place the M2 x 10 site at radius 64, azimuth 150.3 degrees, head at Z = 18,
   pointing -Z, corners along the radius, cavity 11 from the head. Cut the clearance hole and a hex
   pocket 3 deep from the cavity through Z = 5 from the jaw before copying it. Verify the jaw.
5. Sketch the 32 x 7 bar and the 6 x 19 stem as boxes, extrude them 3 and 21, place them at
   (-84,28.5,15) and (-86,19,-3), union them and fillet the three concave roots R1.5. Cut the radius
   1.05 bore along the closed spring's upper leg, 25 long, the clearance hole and the head pocket.
   Verify the anchor and move it, the bolt and the nut with the moving jaw.
6. Put the spring, anchor, bolt and nut in the Springs, Spring Anchors, Bolts and Nuts containers.
