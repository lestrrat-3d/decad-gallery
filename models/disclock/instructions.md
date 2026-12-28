# Disc lock instructions

A three-disc detainer padlock with no springs. All dimensions are in millimetres and degrees. The lock axis is +Z,
from the key face toward the shackle. Angles turn counter-clockwise about +Z, which is clockwise for a user facing
the key. Angle 0 points along +X. The housing splits on Y = 0.

## Inputs

`Params.KeyCuts` holds the key's three station cuts, front to back. Each cut is 75, 100 or 125; any other value is
an error. The default, 75, 100, 125, opens the lock. The discs always carry the default gates, so another key is a
wrong key.

A station cut of `cut` sets its disc `cut - 45` degrees from home by the time the key picks up the carrier: 30, 55
or 80.

## Mechanism

1. At home the key's bit, a 135° sector of radius 6.5, lies in every disc bore and in the carrier's key notch with
   5° of free turn on each side.
2. Turning the key, station i's face at `cut` meets disc i's bore face after `135 - cut + 5` degrees and turns the
   disc. The disc's gate starts at `90 - (cut - 45)` and arrives under the sidebar at 90°.
3. At 95° the key's front band, a 90° face 5° short of the carrier notch's 185° face, picks up the carrier. The
   carrier, the separators and the rear cap turn together from here.
4. The sidebar's outer chamfers meet the housing groove's 45° flanks. As the carrier turns, the flank pushes the bar
   1.9 mm in, into the three aligned gates. The groove gives the bar 0.65 of tangential play first.
5. The carrier turns 47°. The rear cap's cam lobes leave the grooves in both shackle legs, and the shackle lifts
   12 mm until the long leg's groove meets the lobe from below.
6. A wrong disc keeps its rim 0.6 under the bar, so the bar stays in the groove. The carrier stops about 3° after
   the key picks it up, which is far short of freeing the shackle.
7. Turning back, the key's reset face meets disc 3 first. The bar still sits in every gate, so the discs, bar and
   carrier turn back together until the carrier reaches home. Disc 3's gate flank then pushes the bar out into the
   groove, and the reset face picks up discs 2 and 1. At -5° every disc and the carrier sit 1° short of home.
8. The housing keyway's sector matches the key's neck, so the key comes out only within ±4° of home.

## Parts

### Housing

Two halves of a 78.32 × 53.6 × 54.25 block (`bodyHalfX` 39.16, `bodyTop` = 54.25) with 4.0 × 45° chamfers on its
four long edges. Each half prints on its outer face, so these are its bed edges, where a round would need support. The +Y half reaches 27.4 from the seam (`frontHalfY`), 2.0 past the sidebar groove's floor, so 2.0 of housing
takes the bar's push on a wrong code. The -Y half reaches 26.2 (`backHalfY`), 0.1 past the bolts' tips. The block
reaches 2.0 past the head and nut pockets' flats. No housing wall is thinner than 2.0.

- The keyway runs through the 3.0 front wall: a sector from radius 4.85 to 6.85, starting at -5°. Its far side runs
  from radius 4.85 at 140° to radius 6.85 at 138.5°, along 135°, so it leans 45° from vertical as the half prints.
- The bore holds the carrier: radius 23.5 from Z 3.0 to 29.9, with 0.6 rounds at both ends.
- The sidebar groove, in the +Y half only, runs along the bore at 90°. Its floor is at radius 25.4 and 2.7 wide, and
  its sides open at 45°. Its ends close in 45° ramps to a 1.0 half-width flat, 0.35 narrower than the floor, so on every print
  layer a ramp's two turns lie apart instead of making one square corner. Each ramp starts 0.35 past the bar's
  end, so the bar's sideways travel never meets one.
- The column bore, radius 4.4, opens into the bore and ends at Z 51.6 with 0.6 rounds. It leaves 2.25 of housing
  between it and the long leg's hole after both seam chamfers.
- The short leg hole at X 12.5 and the long leg hole at X -12.5 are radius 4.85 and run out through the top. The
  short leg's hole ends 0.6 below the leg, with a 0.6 round, and stops the shackle when it is pushed down. The long
  leg's hole opens into the bore.
- The two cam chambers have a flat floor at Z 41.2, 0.9 under the lowest point of the lobe on the column. Each runs
  from radius 3.5 to 10.0 and up to Z 51.1, with 0.6 rounds at its outer corners. The short chamber spans -25° to 67°
  and the wide chamber 113° to 244°. A floor that followed the lobe's 45° slope would leave a sharp wedge of housing
  where it meets a leg hole.
- Every edge where a cavity meets the seam carries a 0.5 chamfer at 45°.
- Four M5 × 50 bolts at X ±28.9, Z 8 and 46 clamp the halves. Heads sit flush in pockets in the +Y face; nuts sit in
  hex pockets open to the -Y face.
- Each head and nut pocket's floor carries two bridge layers, each 0.4 deep, before the 5.6 bolt hole. First comes a
  slot 5.9 wide that runs along the hex corners to 5.2 from the bolt's axis, past both corners, with round ends. Past
  the corners it starts 0.1 below the floor, so it cuts the floor's round at an angle and leaves no wall edge of zero
  thickness. Then comes a square 5.95 across with 0.6 corner rounds, so its sides rest on the first layer's strips. The
  head or nut bears on the floor either side of the slot.

### Cartridge

- Carrier: a cup of radius 23.0 from Z 3.35 to 29.55, bored 18.5 from Z 6.35. The front wall carries the key notch,
  a sector from radius 2.4 to 7.15 spanning -5° to 185°. The sidebar slot at 90° is 4.7 wide. Two slots at 0° and
  180°, 4.4 wide to radius 20.95, key the separators and the rear cap. Their mouths are chamfered 0.7.
- Discs: radius 18.0, 4.0 thick, at Z 6.85 + 7.6 i. Each bore is a sector from radius 2.4 to 7.15 spanning -5° to
  140°. The gate is 3.4 wide at radius 15.5, and its flanks open at 45° to the rim.
- Separators: rings of radius 18.15, 2.6 thick, bored 7.2, at Z 11.35 + 7.6 k. Two tabs, 4.0 wide to radius 20.6,
  key each ring to the carrier. Two posts on the tabs carry the next ring at one pitch. A 5.0-wide notch from
  radius 15.3 clears the sidebar.
- Rear cap: a plate like a separator from Z 26.55 to 29.55, with no bore. Its key pilot is a 2.4 bore 1.0 deep with
  a 0.5 mouth chamfer, under the column, which backs the cap there.
  A column of radius 4.0 runs to the cam at Z 49.25. The short lobe spans -20° to 20° and the wide lobe 118° to 195°.
  Each lobe reaches radius 9.65 with a flat top 3.0 high and a 45° gusset under it. The top's outer corner is
  rounded 0.25, so it keeps 0.35 to the chamber's 0.6 round.
- Sidebar: 19.5 long from Z 6.7 to 26.2. Its section runs from radius 18.6 to 25.1, 4.0 wide, with 1.0 chamfers on
  all four long edges.

### Key

- The bit is the 135° sector from radius 0.6 to 6.5, from Z -1.3 to Z 26.2, 0.35 short of the rear cap. The relief
  round the axis has a teardrop roof: 45° lines from its 45° and 135° points meet 0.85 above the axis.
- A stub of the last station's section, cut down to radius 2.05, runs on to the tip at Z 27.2 in the rear cap's
  pilot. A 45° chamfer joins it to the bit's tip face. Its radius keeps 0.35 inside the discs' 2.4 relief.
- The neck is a half-round of radius 4.5 through the keyway. It runs from a 0.7 groove in the head to the front band
  at Z 3.8.
- The front band, from Z 3.15 to 6.45, keeps the key to 90°.
- Each station runs 0.3 past both faces of its disc's cell and keeps the key to its cut angle. Station 3 runs out
  through the bit's tip face and the stub, too close above its cell to keep a land.
- The head is 20 × 24 × 5 with a 7.0 finger hole, 0.8 in front of the housing face.

### Shackle

A 9.0 section swept from the short leg's foot at (12.5, 0, 43.6) up to Z 76.25, over a half-circle bow of radius
12.5, and down to the long leg's foot at Z 31.6. The section is round except on its -Y side: a flat 3.18 from the
centre line, 6.36 wide, a chord where the round leans 45°. The shackle prints on that flat. No part of the section
stands outside the round, so the legs keep their 0.35 gap in their holes. The legs keep a
round fit in their holes, and the cam lobes reach only the round part of each leg. Each leg carries a groove where the cam lobe sits. The shackle
lifts but never turns, so the groove takes only what the lobe sweeps: the leg within 10.0 of the cam axis (the lobe's
tip plus 0.35), over 28.6° each side of the leg, top at Z 51.45, with a 0.6 bevel where the top meets the inner face.
The leg's flat stays whole.

## Part clearances

| Fit | Class | Gap |
| --- | --- | ---: |
| Carrier in housing bore, radial | Loose | 0.5 |
| Carrier to housing front wall | Regular | 0.35 |
| Disc rim in carrier bore | Loose | 0.5 |
| Disc faces to separators | Loose | 0.5 |
| Separator and rear cap tabs in carrier slots | Tight | 0.2 |
| Rear cap to housing ceiling | Regular | 0.35 |
| Column in column bore | Regular | 0.4 |
| Cam lobes in their chambers | Regular | 0.35 |
| Shackle's short leg foot to its hole's floor | Regular | 0.6 (0.35 at the round) |
| Key neck in keyway, radial | Regular | 0.35 |
| Key tip stub in rear cap pilot, and the bit's tip face to the cap | Regular | 0.35 |
| Sidebar in carrier slot, each side | Regular | 0.35 |
| Sidebar to groove floor | Tight | 0.3 |
| Shackle legs in their holes | Regular | 0.35 |
| Cam lobe tip to leg groove inner face | Regular | 0.35 |

These parts touch by design: the housing halves at the seam, separator 1 on the carrier's slot floors, each ring on
the posts below it, each bolt head on its pocket floor and each bolt in its nut. The bolts and nuts are nominal
M5 parts from `models/fastener`. Each nut's fit in its hex pocket is the preset's: 0.2 at the corners and 0.17
across the flats.

The tests measure each gap with Decad and require the measured value to reach the fit's class within the
measurement's bound, and the lower bound to stay above zero.

## Look-alike parts

The three discs differ only in their gate angle. Disc 1 carries one 1.5 mm mark hole, disc 2 two and disc 3 three,
on a circle of radius 11 from 200° at 25° steps, through the whole disc. The separators are identical and carry no
marks.

## Print orientation

| Part | Up direction |
| --- | --- |
| Back housing half | +Y (prints on its outer face) |
| Front housing half | -Y (prints on its outer face) |
| Carrier, discs, separators, rear cap | +Z (print on their key-side faces) |
| Sidebar | +X (prints on one side) |
| Key, shackle | +Y (print on their flat sides) |

No part needs support or a print aid. Every surface that faces downward more than 45° from vertical is a bridge
clear of the bed: the pocket roofs' strips, the rear cap pilot's roof and the carrier's sidebar slot roof. Each point
of a bridge lies on a straight strand of 6 mm or less whose two ends rest on walls or on surfaces no steeper than 45°.
A sliver within a 0.4 line width of a free edge, such as where a round meets a straight wall, counts when the
layer's perimeter spans that edge between held ends in 6 mm or less. The keyway's far side, the key bit's relief
and the shackle legs lean no more than 45°, so they need no bridge.

## Retained sharp corners and edges

- The housing halves' hex head and nut pocket corners match the M5 head and nut.
- The disc bores' radial faces keep sharp edges: the key turns and resets the discs on them.
- The carrier notch's radial faces keep sharp edges: the key's front band drives the carrier on them.
- The key head's top edge stays sharp. The neck's groove leaves only two short runs of it, and a chamfer there would
  meet the neck cut.

## Materials

Print every part except the bolts and nuts. Use four M5 × 50 hex bolts and four M5 hex nuts.

## Tests

- Every key code builds, and every sketch verifies fully constrained.
- The right key opens: no two parts overlap at any pose from home to the stop, and the shackle lifts.
- The whole path is clear from 96° to 100°, where the bar enters the gates, and over the shackle's 12 mm lift.
- Each of the six single wrong cuts holds the carrier. Forced 3° past its stop, the bar meets the housing groove if
  it stays out and the wrong disc's rim if it goes in, at every point of its travel.
- The discs reset on the way back, and the key leaves only at home.
- The locked shackle cannot lift 1 mm.
- Corners, edge finishing, containers, disc marks, fasteners and part clearances meet the gallery rules.
- Every printed part prints without support: in its print orientation each downward face steeper than 45° stands
  clear of the bed, and every point of it lies on a strand of 6 mm or less with both ends held, or within a line
  width of a perimeter run of 6 mm or less with both ends held.
- The thinnest walls measure 2.0 or more on the finished sections: behind the sidebar groove, between the column
  bore and the long leg's hole, under the rear cap's pilot and column, outboard of each head pocket and between each lower bolt
  and the bore.
