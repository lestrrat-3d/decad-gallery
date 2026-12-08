# Bear trap toy instructions

All dimensions are in millimeters. The jaw follows a reference toy; the loop follows the owner's loop with its window
widened. The trigger is not built yet. Nobody has physically built or tested this model.

In gallery coordinates, the semicircular ring occupies Y ≥ 0 and Z = 5..15. Its inner and outer radii are
60 and 68 about the Z axis. The negative-X barrel spans X = -68..-60. Its bore runs along X through
(Y,Z) = (-8,0), with radius 5 in the middle and radius 6 at each chamfered end. The outside includes an R8
semicircle about the bore axis and an R5 transition into the side. Each end has a 1 mm equal-setback chamfer.
The barrel joins the ring along the face at Y = 0, Z = 5..15. The opposite barrel is its mirror across X = 0.
Both follow the measured negative-end middle-cut outline; the full 3D transitions have not been established.

One face has eleven teeth at 14.4-degree pitch, centered at 13.5, 27.9, …, 157.5 degrees in XY. The teeth
project 10 from Z = 5 to -5. Their tangential section uses a 10.074-wide base, a
4-wide flat before R1 tip rounds, and straight sloped sides. This rounded trapezoid approximates the sampled
reference section. The README lists which assembly fits and motions are proven.

The ring-to-barrel grooves have four known 135-degree inside turns at (X, Y, Z) =
(±61, 0, 10) and (±67, 0, 10) mm. A 0.5 mm tangent fillet needs 1.207 mm setback
on each face, but only 1.000 mm of ring land is available. The reference has gentler grooves.

## Layout

X runs along the jaw pivot and Z up from the base's underside. Both jaws turn about X at Y = 0, Z = 32. The loop turns
about the line along Y through (112.5, 0, 19.5); a positive angle raises its frame.

Place each jaw by lift, in degrees up from lying flat. The -Y jaw shifts to X = -4.25, the +Y jaw turns 180 degrees
about Y and shifts to X = +4.25. Turn each so its local Z points to -Y and its pivot (local Y = -8) sits at Z = 32.
Lying flat is 80.6 degrees about X from there, toward its own side; the teeth meet when the two lifts add up to 151.

## Base

The plate spans X = -124..124, Y = -32..32 and Z = 0..6, with 0.5 mm chamfers round its top and bottom outer edges.
Four posts span X = -77.75..-72.75, -55.25..-50.25, 50.25..55.25 and 72.75..77.75, Y = -10..10 and Z = 4..40. Two lugs
span X = 106..119, |Y| = 22.5..27.5 and Z = 4..27.5. Round every post and lug vertical edge R1, chamfer each post's
top rim 0.5, join them to the plate and round all 48 root edges R2. Bore radius 4.55 along X at Y = 0, Z = 32 through
the posts, and radius 4.05 along Y through the lugs on the loop pin axis. Cut each spring seat: radius 0.95 along the
outer leg's axis with the loop halfway through its stroke, from 0.3 past the leg tip up through the plate.

## Loop

Draw the frame on its underside at Z = 10.68 and extrude it 8. Its outer outline runs from (42.25, -20.5) to
(80.043, -20.5), round an R15 corner about (80.043, -5.5) and a 1 mm round onto the tongue side Y = -9.5, along it to
X = 101, across to Y = 9.5 and back the same way, then along Y = 20.5 to X = 42.25, round R7 corners about
(42.25, ±13.5) and along X = 35.25. The window runs along Y = ±17 from X = 42.25 to 79.5, round R10 ends about
(79.5, ±7) to X = 89.5, and round R2 corners about (42.25, ±15) to X = 40.25. Chamfer the long edges of the top and
bottom faces 0.5.

The tongue and barrel are drawn in (X, Z) on Y = 9.5 and extruded 19 toward -Y. The outline runs along Z = 10.68
and 18.68 from X = 100 to 45-degree flanks tangent to an R7.5 arc about the hinge. Bore radius 4.35 along Y on the
hinge. Cut the owner's pocket under the tongue: X = 91.285..112.5, |Y| <= 5.15, from Z = 9.68 to 15.68, its vertical
edges R1.

`JawLift` gives each jaw's lift for a loop angle. It cuts sections across X every 0.25 along the window's straight
faces. In each section it finds the lift at which the frame's chamfer corners first meet the jaw's barrel (inset by
its 1 mm end chamfer) or ring, and takes the largest over all sections.

## Spring

Build each coil with `torsionspring.Build`: 1.5 wire, 19.5 outside diameter, 6 body turns, inner (lower) leg 24,
outer (upper) leg about 23.2, left-hand for the +Y coil and right-hand for the -Y coil. The coil axis is the loop pin
axis, the inner wire face at |Y| = 10.25. The inner leg leaves the coil about 1.9 degrees past its bottom, toward
+X, where its tangent passes 0.05 under the frame's chamfered bottom edge; it turns with the loop. The outer leg
leaves the coil on the tangent through (96, 6) in (X, Z) and ends at Z = 2.5. The leg angle is 180 minus 360 times
the part turn between those two points. Each printed hub is radius 7.4 outside and 4.35 inside, over |Y| = 10..22.

Each coil gives E d^4 / (10.8 D Na) per turn with E = 207000 and Na = 6 + (L1 + L2) / (3 pi D). The model takes
380 Nmm from both coils when set.

## Hardware

The jaw pins are steel, radius 4.5, over X = -77.75..-50.25 and 50.25..77.75. The loop pin is steel, radius 4, over
Y = -27.5..27.5.

## Retained sharp corners

- The four ring-to-barrel groove turns listed above remain.
