# Bear trap toy instructions

All dimensions are in millimeters. The jaw follows a reference toy; the loop follows the owner's loop with its window
widened, and the spring, base recess and pins follow the owner's design. The trigger is not built yet. Nobody has physically built or tested this model.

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

The plate spans X = -124..124, Y = -32..32 and Z = 0..10, with 0.5 mm chamfers round its top and bottom outer edges;
the owner's plate is 10 thick. Four posts span X = -77.75..-72.75, -55.25..-50.25, 50.25..55.25 and 72.75..77.75,
Y = -8..8 and Z = 4..40, the owner's: straight sides up to Z = 32 and an R8 round top about the jaw pivot, with R1
edges running up both sides and over the top. Two lugs, the owner's, span
X = 105..120 and |Y| = 10..20, with an R7.5 round top about the hinge, R1 outer vertical edges and sharp inner ones.
Round every post root and each lug's outer root R2. Bore radius 5 along X at Y = 0, Z = 32 through the posts, and
radius 4.5 along Y through the lugs on the loop pin axis.

Under the post bores cut the jaw keyway through all four posts: a trapezoid in (Y, Z), 6.68 wide at Z = 22.51 and
narrowing on the same slope until it runs 0.5 into the bore. Under the lug bore cut the loop pin keyway through the
-Y lug, from Y = -23 to -9: a trapezoid in (X, Z) from Z = 10.25 up into the bore, its sides 0.25 outside the key's.

Cut the owner's spring recess between the lugs, over |Y| <= 10: everything within 18.042 of the hinge, and
everything at X >= 105 right through the plate. Cut the owner's two leg grooves, 1 wide and 2 deep (floor at Z = 8),
centred at Y = ±4.65 and running X = 91.285..98.6, their +X ends open into the recess. Round the grooves' edges R0.5
and the recess's edges R1. The owner's recess rounds are R0.5; on the sloping rims a print layer would cross them as a
curve sharper than 0.5.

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

One bought torsion spring sits in the pocket under the loop's tongue, as in the owner's design. Build it with
`torsionspring.Build`: 0.8 wire, 7.5 outside diameter, 10 body turns, lower leg 10.4, upper leg 9, left-hand. The
coil axis runs along +Y from (103, -4.65, 11.84) with the loop set, and turns with the loop. The model's legs run on
along the helix, so tilt the coil by its helix angle about the line along its starting radius through the upper leg's
end of the coil. The lower leg then lies square across Y, in its groove. The lower leg leaves the
coil's -Y end at its bottom and lies along the -Y groove, its tip 0.05 above the groove floor. The upper leg leaves the
+Y end at its top and lies along the pocket roof (Z = 15.68), 0.05 below it. Both point toward -X. The leg angle is
the lower leg's tilt down from the roof, found by bisection at each loop angle.

The spring gives E d^4 / (10.8 D Na) per turn with E = 200000 and Na = 10.5 + (L1 + L2) / (3 pi D). Its free legs
spread 220 degrees.

## Pins

The pins are the owner's printed keyed pins. Each prints whole, lying on its flat, as
[Split shafts](../../docs/model-pipeline.md#split-shafts) allows: the jaw pins on the flat at Y = 4 (+X pin), the loop
pin on the flat at X = 109. The jaw keys print on an end face.

The +X jaw pin is a radius 4.5 rod along X from X = 50.25 to 77.75 about (Y, Z) = (0, 32), cut by a flat at Y = 4.
A foot hangs under its inner 3: a trapezoid 6 wide at Z = 22.76 narrowing to 3 at Z = 27.76, where it meets the rod.
A slot crosses its outer 3.25 from below, 3.52 wide at Z = 27.86 and 4.56 wide at Z = 33.01. The jaw key, 3 long at
X = 74.75..77.75, follows the foot's trapezoid up to Z = 27.76 and widens again to 4 at Z = 32.76, inside the slot. The
-X pin and key are the +X ones turned 180 degrees about Z.

The loop pin is a radius 4 rod along Y from Y = -20.35 to 23.35 about (X, Z) = (112.5, 19.5), cut by a flat at
X = 109. A 2 thick head plate on its -Y end, Y = -22.35..-20.35, has the lug's outline from Z = 13.6 up. A key 5 long
hangs under the rod from the head plate: a trapezoid in (X, Z) whose sides run from 8 apart at Z = 10 to 4 apart where
they meet the rod, cut off at Z = 10.5. The head plate and the key stop at X = 109, the flat's plane, so the pin
prints lying on its flat.

The jaw pins and the jaws keep 0.5 radial clearance (Loose), the loop on its pin 0.35 (Regular), and every foot, key
and keyway 0.2 or more (Tight).

## Retained sharp corners

- The four ring-to-barrel groove turns listed above remain.
