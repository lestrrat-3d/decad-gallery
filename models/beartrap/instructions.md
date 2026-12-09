# Bear trap toy instructions

All dimensions are in millimeters. The jaw follows a reference toy; the loop follows the owner's loop with its window
widened, and the spring and base recess follow the owner's design. The pins are plain split rods held by press-fit
sockets, as the owner asked. The trigger is not built yet. Nobody has physically built or tested this model.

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
Round every post root and each lug's outer root R2.

Cut the rods' press-fit sockets, each 0.05 larger in radius than its rod. Along X at Y = 0, Z = 32, cut radius 4.55
right through each outer post (X = 72.75..77.75 and -77.75..-72.75). Cut radius 4.55 into each inner post from its
jaw-side face to a blind floor 2 from its middle-side face: X = 52.25..55.25 and -55.25..-52.25. Along Y on the loop
pin axis, cut radius 4.05 right through the +Y lug (Y = 10..20), and into the -Y lug from its inner face to a blind
floor at Y = -18, 2 inside its outer face. Round each blind floor's rim R0.5.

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

The pins are plain round rods. Each prints as two half-rounds, split by the plane through its axis and Z, as
[Split shafts](../../docs/model-pipeline.md#split-shafts) sets out; build each rod as one body. The split plane's normal
is Y for the jaw rods and X for the loop rod. Each end of a rod sits in a press-fit socket, and the two sockets hold the
halves together.

The +X jaw rod is a radius 4.5 rod along X about (Y, Z) = (0, 32), from X = 52.5 to 77.75: 0.25 short of its blind
socket's floor, and flush with the outer post's outer face. The -X rod is the +X one turned 180 degrees about Z. The
loop rod is a radius 4 rod along Y about (X, Z) = (112.5, 19.5), from Y = -17.75 to 20, flush with the +Y lug's outer
face. Chamfer each rod's inner end 0.5.

Each rod presses into both its sockets with 0.05 radial clearance. The jaws keep 0.5 radial clearance on the jaw rods
(Loose) and the loop 0.35 on its rod (Regular). Each blind floor stops its rod 0.25 further in. Only the press fit
holds a rod from sliding back out.

## Retained sharp corners

- The four ring-to-barrel groove turns listed above remain.
- Each blind socket's R0.5 floor rim, in the two inner posts and the -Y lug, reads R0.5 only in the print section
  through the socket's axis. A section above or below the axis cuts the round obliquely, so it reads as a turn of 50
  to 59 degrees within 0.4 mm. The rod's 0.5 mm tip chamfer clears an R0.5 round but not a larger one, and the corner
  lies at the bottom of a blind hole that carries no load.
