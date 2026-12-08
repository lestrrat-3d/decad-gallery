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

1. Sketch and extrude the 248 x 64 x 6 plate from (-124,-32,0). Chamfer its top and bottom outer boundaries 0.5.
2. Sketch each post rectangle at Z = 4, extrude it to Z = 40 and fillet its four vertical edges R1. Chamfer its top
   rim 0.5 as one tangent chain. Sketch each lug the same way, extrude it to Z = 27.5 and fillet its vertical edges R1.
3. Union the plate, posts and lugs. Fillet all 48 concave root edges R2 as tangent chains.
4. Cut a radius 4.55 rod along X at Y = 0, Z = 32 through the whole base, and a radius 4.05 rod along Y through
   (112.5, 0, 19.5).
5. For each coil take the outer leg's tip and direction with the loop at half the closing angle. Sketch a radius
   0.95 circle on a frame 0.3 past the tip across the leg, extrude it back along the leg to Z = 8 and cut it.
6. Tessellate the base at 0.05 with VerifyAll.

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

## Springs and hubs

1. Find the inner leg's start angle about the pin by bisection: the leg's axis, tangent to the 9 mm coil radius and
   tilted by the coil's lead, passes 0.05 + 0.75 from the frame's chamfered bottom edge sampled over |Y| 9..13.
2. Take the outer leg's start angle from the tangent through (96, 6). The part turn is the angle from the inner start
   to the outer start, winding upward, divided by 360; the inner start turns back by the loop angle.
3. Build each coil with `torsionspring.Build` at that part turn. Place it with a frame whose origin is on the pin
   axis at |Y| = 11, U along the radius to the inner start and V = axis x U.
4. Sketch each hub as two concentric circles, radii 7.4 and 4.35, on Y = 10 or -22 and extrude it 12 along +Y.

## Trigger

1. Sketch the plate and its +Y tab as one outline with R2 rounds where they meet, and extrude it 6. Sketch the cheek
   block and the two bosses in plan at Z = 4 with their corner rounds, extrude them to Z = 26 and 8, and union each
   with the plate, one at a time. Round the three roots 0.5 in one fillet call as tangent chains, before any other
   round. Then add the posts and lugs as listed under Base.
2. After the base's chamfers, cut the arm foot's slot, the pan pivot's hole, head pocket and hex pocket, and the foot
   bolts' holes and hex pockets.
3. Sketch the lever's outline on X = 3.3 with `roundedOutline`: lines horizontal or vertical with one distance from
   the origin, slanted lines by their angle to the previous line and their distance from the origin, each round
   tangent to its two lines. Extrude it 8 along +X. Cut the two 45° corner triangles below the stop, then the pivot
   hole, the disc bolt hole and its hex pocket.
4. Sketch the disc with its rim arc running the long way round, outside the notch. Extrude it 3, cut its bolt hole
   and head pocket, then chamfer its outer edges 0.5.
5. Sketch the dog on X = 5.3 and extrude it 4. Cut the pivot hole.
6. Sketch the arm on X = 0.3 and extrude it 13. Chamfer its side faces' outer edges 0.5. Round the floor edges of a
   box over X = 4.8..9.8, Y = 84..100, Z = 44..58.5 by 0.5 and cut it. Cut the dog pivot's hole, head pocket and hex
   pocket, and the foot bolts' holes and head pockets.

## Trap

1. Build the base, one jaw and a copy, both coils and hubs, and the loop. Pose each jaw at `JawLift` for the loop
   angle and the loop at its angle.
2. Build the jaw pins and the loop pin as rods.
3. Build the pan lever and disc and turn them by the pan angle about the pan pivot. Build the dog and turn it up by
   the dog angle about its pivot: 0 when set, 120° when sprung. Build the arm. Place each M2 bolt and nut at its
   site, and turn the disc bolt and nut with the pan.
4. Put the bodies in the Bases, Jaws, Loops, Loop Springs, Spring Hubs, Jaw Pins, Loop Pins, Pan Levers, Pan Discs,
   Dogs, Dog Arms, Bolts and Nuts containers.
