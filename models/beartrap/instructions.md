# Bear trap toy jaw instructions

All dimensions are in millimeters. This is a reference-based jaw, not a complete assembly. Nobody has physically
built or tested this model.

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

## Base and pivot study

The base spans X = -120..120, Y = -32..32 and Z = 0..6. Four upright posts span X =
-77.75..-72.75, -55.25..-50.25, 50.25..55.25 and 72.75..77.75; each spans Y = -10..10
and Z = 4..40. Round its four vertical edges R1. Join the posts to the base and round their roots R2.
Cut four coaxial 10 mm bores on the X axis at Y = 0, Z = 32. A rounded stop stands at
X = 58..62, Y = 13..17, Z = 4..54; its vertical edges are R1 and its root is R2.

The jaw pair uses the measured 8.5 mm shift and sits with the pivot on X, Y = 0, Z = 32.
The moving jaw uses 38 degrees in the closed pose and 50 degrees in the set pose. This model has
no latch. The closed stop position and rim gap are sampled, not physically tested.

Each end uses a purchased 9 x 50 mm pin and two purchased 9 mm bore, 18 mm OD, 10 mm wide shaft
collars. The positive pin spans X = 39..89. Its collars span X = 39.9..49.9 and 78.1..88.1.
Mirror these positions at the negative end. The simplified collar body represents the supplier's
external envelope; its set screw and purchased shaft tolerances require separate verification.

The reference mirrored pose has 8.5 mm barrel spacing and overlapping teeth. A 0.25 mm
column grid estimates 1613 mm³ overlap in the reference and 1483 mm³ in this model.
For the displayed observed pose, turn one jaw 10.5 degrees away about the common pivot.
The same grid finds no overlap and a 0.256 mm minimum tooth-axis gap; Decad bounds the
whole-pair gap at 0.190 ± 0.088 mm. This pose is not a proven closed limit.

## Spring, seat and anchor

The spring is `torsionspring.Build` with 1.2 mm wire, 21.1 mm outside diameter, 6 body turns, 28 mm legs and a
left-hand coil. Its leg angle is 150 degrees closed and 138 degrees set. Its Z axis lies on the pivot axis, its coil
starting at X = 79.1, turned -120 degrees about the pivot so the lower leg points at the base seat. The coil wraps
the outer collar at X = 78.1..88.1 with 0.35 mm nominal radial clearance.

A 5 x 5 x 12 seat post stands on the base at X = 76..81, Y = -25..-20, Z = 4..16. Its vertical edges are R1 and its
root is R2. A radius 1.0 bore follows the lower leg from 5 mm inside its tip to 7 mm past it.

The anchor is defined in the jaw's own frame and moves with the moving jaw. Its bar spans X = -84..-52,
Y = 28.5..35.5, Z = 15..18 and its stem spans X = -86..-80, Y = 19..38, Z = -3..18. Their three concave roots are
R1.5, half the 3 mm bar. A radius 1.05 bore follows the closed spring's upper leg from 5 mm inside its tip to 20 mm
past it, through the stem. The anchor is the same part in both poses. Print it standing on the stem's X = -86 face.

One M2 x 10 bolt from `models/fastener` stands at radius 64 and azimuth 150.3 degrees in the jaw's frame, midway
between the teeth at 143.1 and 157.5 degrees. Its head pocket sinks 2 mm into the bar's top face at Z = 18, leaving
1 mm under it. The clearance hole is 2.6 mm across through bar and ring. The nut sits in a hex pocket open to the
ring's lower face at Z = 5, 2 mm deep, with its corners along the radius. The tip ends at Z = 6, inside the nut. Both
jaws carry the hole and pocket, so the two jaws remain one printed part.

## Retained sharp corners

- Each jaw's nut pocket keeps six sharp corners that match the nut's corners.
- The four ring-to-barrel groove turns listed above remain.
