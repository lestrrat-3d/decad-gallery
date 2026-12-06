# Bear trap toy part instructions

All dimensions are in millimeters. The exploratory model contains a jaw, a cup, and a base. It does not
define an assembled toy, a closing force, or a trigger. Nobody has built or tested the parts physically.

## Base

The base occupies X = -32..32, Y = -100..100, Z = 0..6. Eight 12 × 4 × 20 posts have centers at X = ±22,
Y = -90, -70, 70, and 90. Their bottoms overlap the base from Z = 4 to 6; their tops end at Z = 24.
Two 2.6 diameter bores run along Y at X = ±22 and Z = 17. Each crosses all four posts on its side.
The upper and lower outer edges have a 0.5 equal-setback chamfer. The post roots are square and remain a
pending corner issue.

## Jaw

The 7-thick jaw lies in XY at Z = 0..7. Its main outer arc has radius 86 about the origin, from (0,-86)
to (0,86), and its inner arc has radius 74. Semicircular R6 ends centered at (0,-80) and (0,80) join them.
Six rounded teeth have centers on radius 73 at -60, -40, -20, 20, 40, and 60 degrees. Each has an R3
tip and two R3 roots tangent to the tip and inner R74 arc. The central inward extension occupies the gap
between the -20 and 20 degree teeth and ends near X = 16.

The transverse pivot bore is 2.7 diameter along Y through Z = 3.5. An inclined arm starts on the plane
Y = 87.5, centered at X = 0, Z = 3.5. Its capsule is 4 wide, its centerline is `hypot(5.7, 8)` long at
42 degrees in the plane's sketch coordinates, and its extrusion is 3 along the plane normal. The arm's
five-edge concave root chain is rounded R1.5. The tip at (-1.35, 87.50, 3.50) remains a known finding.
The jaw cap edges remain square under the approved omission of their 0.5 mm chamfer.

## Cup

The cup axis is Y. Its C wall extends from Y = 86.5 to 93.5, with radii 6.3 and 8.3, and an R1 inner floor
root. A 0.5 radial toe reaches radius 8.8 at Y = 93.5. The wall spans 254 degrees, starting at -5 degrees
in the XZ plane. Its annular back disk spans Y = 93..95, radius 8.8, with a 2.7 diameter axial bore.

Print the jaw and base with Z vertical and the cup with Y vertical. The base, cup, and jaw are not yet
checked as a fitted assembly.
