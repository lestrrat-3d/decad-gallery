# Disc lock steps

Every sketch is verified fully constrained before its profile is used. `sketchAt(origin, angle)` is a plane normal
to Z through `origin`, its X axis at `angle`. `meridianAt(angle)` is the plane through the Z axis at `angle`, with
(radius, Z) coordinates. Rounded outlines draw each corner as a tangent arc and keep it constrained to the corner it
replaces.

## Housing half (side -1 and +1)

1. Sketch the half's outline at Z 0: the rectangle from the seam to Y = 27.4 (+Y half) or -26.2 (-Y half), X ±39.16,
   with 4.0 × 45° chamfers on its outer corners and its two seam corners bevelled 0.5. Extrude it 54.25.
2. Chamfer the outline of both end faces by 0.5 (`edgefinish.Chamfer`, all loops).
3. Cut the keyway: the sector from radius 4.85 to 6.85 from -5°, closed by the line from radius 4.85 at 140° to
   radius 6.85 at 138.5°, from Z -1 through 5.0.
4. Cut the bore: revolve the meridian outline (0, 3.0), (23.5, 3.0), (23.5, 29.9), (0, 29.9), with 0.6 rounds at its
   two outer corners.
5. In the +Y half, cut the sidebar groove. Extrude its V section at 90° (radius 23.0 to 25.4, floor 2.7 wide) along
   Z, and intersect it with the end outline: an octagon on the plane Y = 22.5 whose ends run at 45° from half-width 3.55 to a
   1.0 flat, from Z 3.8 to 29.1.
6. Revolve-cut the column bore: the meridian outline (0, 28.9), (4.4, 28.9), (4.4, 51.6), (0, 51.6), with a 0.6
   round at (4.4, 51.6). Revolve-cut the short leg hole about X 12.5: (0, 43.0), (4.85, 43.0), (4.85, 55.25),
   (0, 55.25), with a 0.6 round at its floor. Cut the long leg hole at X -12.5, radius 4.85, from Z 28.9 through the
   top.
7. Cut the two cam chambers: revolve the section (3.5, 41.2), (10.0, 41.2), (10.0, 51.1), (3.5, 51.1), with 0.6
   rounds at its two outer corners, over -25° to 67° and 113° to 244°. Union each chamber with its seam chamfer tool
   (step 8) and cut them as one, which keeps each tool's chain within Decad's depth limit.
8. After each cavity in steps 3 to 7, cut its seam chamfer tool (`seam.go`). The tool is the cavity's section on
   Y = 0, grown by 1.0 with mitred corners, sketched 0.5 outside the seam and extruded 1.5 into the half with a 45°
   taper. The bore, column, short leg and chamber tools draw their corners as arcs of radius 1.625 at the sketch
   plane.
9. Cut each bolt's clearance hole with `m5fastener.HoleTool`. In the +Y half cut the head pocket
   (`m5fastener.HeadPocketTool`) at the head's depth. In the -Y half cut the nut pocket
   (`m5fastener.NutPocketTool`), 5.1 deep from the -Y face.
10. Cut the bridges over each pocket's floor, on a sketch whose U axis runs along the hex corners. Cut the slot, a
    stadium 5.9 wide to 5.2 from the axis, from 0.4 past the floor back to 0.1 below the floor. Then cut the
    square, 5.95 across with 0.6 rounds, from 0.8 past the floor back 0.6, into the slot.

## Carrier

1. Extrude a cylinder of radius 23.0 from Z 3.35 to 29.55 and cut the bore, radius 18.5, from Z 6.35.
2. Chamfer both rims' long runs by 0.5.
3. Cut the key notch: the rounded sector from radius 2.4 to 7.15, -5° to 185°, with 0.6 corner rounds.
4. Cut the sidebar slot at 90°, 4.7 wide from radius 18.0 to 24.0, from Z 6.35 to 26.55.
5. Cut the two tab slots at 0° and 180° from Z 11.35: 4.4 wide to radius 20.95, rounded 0.6 at the floor, with a
   0.7 mouth chamfer on the bore.

## Disc i

1. Sketch the circle of radius 18.0 with the rounded bore sector (radius 2.4 to 7.15, -5° to 140°, rounds 0.6) at
   Z 6.85 + 7.6 i and extrude it 4.0.
2. Chamfer the rim's long runs by 0.5.
3. Cut i + 1 mark holes, each from its own sketch: diameter 1.5 at radius 11, angle 200° + 25° k.
4. Cut the gate at `90 - (cut - 45)`: the trapezoid from radius 15.5, 3.4 wide, opening at 45° to radius 19.5.

## Separator k and rear cap

1. Sketch the plate outline at Z 11.35 + 7.6 k: a circle of radius 18.15 with two 4.0 tabs to radius 20.6 at 0° and
   180°, tab roots rounded 1.0 and tips rounded 1.0, and the 7.2 bore. Extrude it 2.6. Chamfer its long runs by 0.5.
2. Add two posts on the tabs, 0.6 inside the tab outline, up to the next ring, and union them.
3. Cut the 5.0 sidebar notch at 90° from radius 15.3.
4. The rear cap uses the same outline from Z 26.55 to 29.55 with no bore, then chamfers it. Revolve-cut the key
   pilot (radius 2.4, 1.0 deep, with a 0.5 mouth chamfer in the tool). Union the column (radius 4.0 from Z 29.05 to
   50.75) and both lobes, each the revolved section (4.5, 42.6), (9.65, 47.75), (9.65, 50.75), (4.5, 50.75), with a
   0.25 round at (9.65, 50.75).

## Sidebar

Sketch the 4.0 × 6.5 section at 90°, from radius 18.6 to 25.1, with 1.0 chamfers on its corners, and extrude it from
Z 6.7 to 26.2.

## Key

1. Extrude the bit, the sector from radius 0.6 to 6.5 over 0° to 135°, its relief closed by the lines from
   (0.42, 0.42) and (-0.42, 0.42) to (0, 0.85), from Z -1.3 to 27.2.
2. Extrude the half-round blank, radius 5.5 on the +Y side, from Z -1.3 to 3.3.
3. Extrude the head on the plane Y = 0 along +Y: 20 × 24, 5.0 thick, with a 7.0 finger hole 6 from its end. Chamfer
   its outer loop by 0.5, except the top edge at Z -0.8, then the finger hole. Union bit, blank and head.
4. Revolve-cut the neck over 190° from -5°: the meridian outline from (4.5, -1.5) to (7.5, -1.5) to (7.5, 3.8) to
   (4.5, 3.8), corners rounded 0.6, leaves a half-round neck of radius 4.5.
5. Cut the front band at 90°, from Z 3.15 to 6.45, with an undercut round of 0.6 at its foot (and its top when
   station 1's cut is past 90°).
6. Cut each station at its cut angle over its cell plus 0.3 on each side, with 0.6 rounds at the corners it leaves.
   Station 3 runs on out through the tip.
7. Revolve-cut the tip down to the stub: the meridian outline (2.05, 28.2), (2.05, 26.55), (2.4, 26.2), (7.5, 26.2),
   (7.5, 28.2). It leaves the bit's tip face at Z 26.2 and the stub of radius 2.05 to Z 27.2, joined by a 45°
   chamfer.

## Shackle

1. Sketch the section at the short leg's foot (12.5, 0, 43.6), normal to Z, with U along +X and V along +Y: the arc
   of radius 4.5 counter-clockwise from (3.18, -3.18) to (-3.18, -3.18), and the flat back along the chord.
2. Sweep it along the path: up to Z 76.25, a half-circle of radius 12.5 about (0, 0, 76.25) to X -12.5, and down to
   Z 31.6.
3. Revolve-cut each leg's groove about the cam axis, 28.6° each side of the leg: the polygon from radius 10.0 in to
   7.5, top at Z 51.45, with a 0.6 bevel at radius 10.0.

## Assembly

Each body goes in its own container: Housing, Carrier, Discs, Separators, Rear cap, Sidebar, Key, Shackle, Bolts and
Nuts. The first bolt and nut are built with `m5fastener.PlaceBolt` and `PlaceNut`, and the other three of each are
copies moved to their sites.
