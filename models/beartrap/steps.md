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
2. For each end (+X, then -X) and each lug make a sketch on Y = 20 or Y = -10 with U = +X and V = +Z; at the -X end
   use Y = -20 or Y = 10 with U = -X, which draws the same lug turned a half turn about Z. Draw the bottom line at
   Z = 10 from X = 105 to 120, vertical sides up to Z = 19.5 and an R7.5 arc about (112.5, 19.5) over the top, tangent
   to both sides. Extrude it 10 along the frame normal and union it with the plate. Fillet its two outer vertical edges, those
   through (105, ±20, 10) and (120, ±20, 10), R1 as tangent chains, which run on over the round top. Then fillet the
   concave root edge along X through (106, ±20, 10) R2 as a tangent chain. At the -X end every point is turned a half
   turn about Z.
3. For each post make a sketch on X = x with U = +Y and V = +Z. Draw the bottom line at Z = 4 from Y = -8 to 8,
   vertical sides up to Z = 32 and an R8 arc about (0, 32) over the top, tangent to both sides. Extrude it 5 along +X
   and union it with the base. Fillet its two vertical edges through (x, 8, 10) and (x + 5, 8, 10) R1 as tangent
   chains, which run down the other side. Fillet the post's root R2 as a tangent chain, seeded on its edge
   along X through (x + 1, -8, 10).
4. Join the tab box, X = -16..16, Y = 31..51.45, Z = 0..10, and fillet its two vertical edges through (±16, 32) R2.
   Joined to the plate first, as a sketched outline, the tab's rounds stop Decad rounding the lugs.
5. For each ear make a sketch on X = -12.7 or X = 8.7 with U = +Y and V = +Z: a bottom line at Z = 4 from Y = 35.45 to
   47.45, vertical sides up to Z = 20 and an R6 arc about (41.45, 20) over the top. Extrude it 4 along +X and union it.
   Fillet its two vertical edges through (x, 47.45, 10) and (x + 4, 47.45, 10) R1 as tangent chains, then its root
   along X through (x + 1, 35.45, 10) R2 as a tangent chain.
6. Chamfer the plate's top and bottom outer boundaries 0.5.
7. Cut the jaw rods' sockets, each a radius 4.55 circle about (Y, Z) = (0, 32) on a plane normal to X, extruded
   along +X: from X = 52.25 by 4 and from X = -56.25 by 4 (the inner posts' blind sockets), from X = 71.75 by 7 and
   from X = -78.75 by 7 (right through the outer posts). Before cutting each blind socket's tool, fillet R0.5 the
   circular edge of its floor cap: the start cap of the +X tool, the end cap of the -X tool.
8. Cut the loop rod's sockets, each a radius 4.05 circle about (X, Z) = (112.5, 19.5) on a plane normal to Y, extruded
   along +Y: from Y = -18 by 9 (the -Y lug's blind socket, its start cap filleted R0.5 first) and from Y = 9 by 12
   (right through the +Y lug). Cut a copy of each, turned a half turn about Z, for the -X end.
9. For each leg groove sketch a slot on Z = 8: two R0.5 arcs about (91.785, ±4.65) and (99.6, ±4.65) joined by
   tangent lines. Extrude it 3 and cut it.
10. Make a sketch on Y = 10 with U = +X and V = +Z. Draw a vertical line at X = 105 from the R18.042 circle about
   (112.5, 19.5) down to Z = -1, a horizontal line to X = 125, a vertical line up to the circle, and the circle's arc
   back to the start. Extrude it 20 along the frame normal (-Y), round its eight edges along X, along Z and on the
   arc R1, and cut it. Cut a copy of each groove and of this recess, turned a half turn about Z, for the -X end.
11. Cut two rods along X on (Y, Z) = (41.45, 20): radius 3.05 from X = -13.7, 6 long, through the -X ear, and
    radius 4.0 from X = 7.7, 6 long, through the +X ear.
12. Make the arm's slot box, X = -0.2..5.2, Y = -33..52.45, Z = -1..8. Build the groove and the notch, each as the
    intersection of a section prism along Y (drawn in (X, Z)) and a plan prism along Z (drawn in (X, Y)) with 45°
    ends, as instructions.md lists. Run both plan prisms' 45° ends on 0.3 past X = -0.2 into the slot box, which leaves
   the cut shape the same: ended on that face, they leave a crease Decad cannot bound and the base reads undecided.
   Start the notch at Z = -0.9, not in the slot box's Z = -1 plane. Union the groove
    and the notch, union them with the slot box, and cut that one tool. Cut one after another, a second cut whose
    faces lie in the first one's planes is refused.
13. Sketch the three slits as slots on Z = -1 and extrude each 12. Make the pocket as a prism from Z = 4.2 to 11.
    Build the ridge as the intersection of its section prism and its plan prism. Union the slits and the pocket, cut
    the ridge from that union, and cut the result from the base. The ridge joined after the cuts, or the pocket cut
    on its own, is refused where they touch the cut faces along a line.
14. Tessellate the base at 0.05 with VerifyAll. Build the document with a chain tolerance of 0.01.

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

1. Jaw rod: on X = 52.5 sketch the radius 4.5 circle about (Y, Z) = (0, 32), extrude it 25.25 along +X, and chamfer
   the circular edge of its start cap 0.5.
2. Turn a copy 180 degrees about Z for the -X side.
3. Loop rod: on Y = -17.75 sketch the radius 4 circle about (X, Z) = (112.5, 19.5), extrude it 37.75 along +Y, and
   chamfer the circular edge of its start cap 0.5.

## Pan

1. Sketch the pan's half section on X = 0 with U = +Y and V = +Z, its two inside corners sharp. Constrain the axis
   points at (0, 48) and (0, 50), the radii and heights by distances, and the chamfers' legs 0.5. Verify it and
   revolve its one profile fully about Z.
2. Fillet R0.5 the circular edge R30.44 at Z = 43, then the circular edge R31.33 at Z = 48.
3. For each cheek, at X = -5.5 and X = 2.5:
   1. Sketch the cheek on X = x0 with U = +Y and V = +Z, as instructions.md lists. Constrain the hub's centre and
      radius, the front point, the bottom and 45° lines tangent to the hub, the back point, and the top at Z = 49.
      Verify it and extrude it 3 along +X.
   2. Cut a radius 3.85 rod along X on P through it.
   3. Union a box X = x0 - 1..x0 + 4, Y = -3..30, Z = 48..49 with it. Fillet R0.5 the two reflex edges along Y at
      Z = 48. The box lies inside the plate and joins it later.
   4. Chamfer 0.5 the outer edges of its X faces, except those reaching above Z = 45.
   5. For X = -5.5, union the nose prism, drawn in (X, Z) and extruded over |Y| <= 2.
   6. Union the cheek with the pan.

   After the cheeks join the pan, Decad refuses each of these steps. The cheek's front corner stays sharp: Decad
   refuses a fillet over edges that share a corner.
4. Verify the pan.

## Pan axle, arm and dog

1. Pan axle: sketch its half section on the plane through (0, 41.45, 20) with U = +X and V = +Z, the closed
   polyline (X, r) (-12.7, 0), (-12.7, 2.5), (-12.2, 3), (-5.787, 3), (-4.921, 3.5), (8.613, 3.5), (9.393, 3.95),
   (12.2, 3.95), (12.7, 3.45), (12.7, 0). Verify it and revolve it a full turn about the line along X through P.
   Collar rings: on X = -8.7 and X = 5.7, circles of radius 5.5 and 3.05 (-X) or 3.55 (+X) about P, extruded 3 along
   +X, both outer cap edges chamfered 0.5.
2. Arm: draw the arm and its clip as one outline on X = 0 in (Y, Z), with the clip's bore, and verify it. Extrude its
   one profile with one hole 5 along +X. Cut the box X = -1..3, Y = 89..100, Z = 25..49.22 from it, so the clip stands
   at X = 3..5. Chamfer the outer edges of the X = 5 face 0.5, all but the clip's underside, round and top edge,
   which keep the clip's 2.0 mm wall. Then chamfer the outer edges of the X = 0 face 0.5: Decad refuses a part of a
   face's outline after a whole one. A clip joined as a second body, flush at X = 5, is refused at this chamfer.
   Build the rib as the intersection of its section prism and its plan prism and union it.
3. Dog: extrude the dog's outline, drawn on X = -2 in (Y, Z), 4 along +X. Union a radius 2.5 rod along X on (95,
   43.22) from X = 2, 3 long. Nothing stands past X = -2, the face the dog prints on.
4. Find the dog's set turn by bisection: the least turn about its pivot at which the rim's outer bottom corner (R32.83,
   Z = 43), turned back into the dog's pose, lies outside its outline and its end's top corner lies at or under Z = 43.
5. Find the pan's stop tilt by bisection: the tilt about P at which the nose's tip corners reach Z = 4.2. Find the
   fired dog's turn by bisection: the turn at which its outline comes within 3.5 of P.

## Trap

1. Build the base and one jaw and a copy. Find both loops' angles: set, the +X loop's is the one at which its law
   lifts the +Y jaw to 2.4604, where the jaw's tooth meets the set dog, and the -X loop's the one at which its law for
   the -Y jaw reaches 2.4604. Sprung, both are the angle at which the law lifts the -Y jaw to 75.5. Pose each jaw at
   the higher of the two lifts the loops give it: from the +X loop its own law, from the -X loop the other jaw's.
2. For each loop build the spring at its angle and the loop turned to its angle, and turn the -X ones a half turn
   about Z.
3. Build the rods as in Pins, with the -X loop rod the +X one turned a half turn about Z.
4. Build the pan, its axle, the arm and the dog. Set, pose the pan level and the dog at its set turn. Sprung, pose
   the pan at its stop tilt and the dog at its fired turn.
5. Put the bodies in the Bases, Jaws, Loops, Loop Springs, Jaw Pins, Loop Pins, Pans, Pan Axles, Pan Collars, Arms
   and Dogs containers.
