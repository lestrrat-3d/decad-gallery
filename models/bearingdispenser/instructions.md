# Bearing dispenser construction specification

All sizes are in mm. X runs across with the left lane's centre at 0, Y toward the wall, Z up, the floor's top at Z 0.
The parts mirror about X = 12.85.

## Inputs

| Name | Range | 605 | 608 |
| --- | --- | ---: | ---: |
| Bearing outside diameter D | 14 to 22 | 14 | 22 |
| Bearing width W | 5 to 7 | 5 | 7 |
| Bore (display only) | above 0, below D | 5 | 8 |
| Lever bump B | 0, or 0.1 to 2.0 | 2.0 | 2.0 |

## Derived sizes

| Name | Formula |
| --- | --- |
| Lane pitch | 25.7, the same for both sizes |
| Lane width across the octagon's flats | D + 0.7 |
| Outer face from a lane's centre | lane width / 2 + 2.4 |
| Body front Y | -(lane width / 2 + 2) |
| Pivot | X 7.65 from the lane's centre toward the middle, Y D / 2 + 3.35 |
| Back slot front Y | pivot Y + 13.7 |
| Body back Y | back slot front + 7.4 |
| Underside of the front lips | W + 1.5 |
| Bearings per lane | floor(100 / W) |

## Parts

| Part | Print orientation |
| --- | --- |
| Body, Z 0 to 100 | upside down, on its top |
| Floor, Z -4 to 0, with two bumps and two pivot collars | on its underside |
| Lever, 3.0 thick, two alike | flat; the right one is the left one turned over |
| Wall plate | on its tongue and rails, knobs up |

- The lanes are regular octagons with flats square to X and Y, opened to the front by a slot a quarter of the lane
  width to each side. Outlets from the floor up to the lips' underside open each lane forward.
- The lever level (Z 0 to 3.2) holds both levers, with a post at each outer front corner that stops a lever at 49.4
  degrees and a wall between the lanes.
- Each lever pushes its bearing 6 + B forward. The nose is a 6.0 round; the bump is a second round, of radius
  6 - 1.25 B, that stands B beyond the nose straight ahead at the end of the stroke, with a flat flank back to the
  nose. The bump does not reach the bearing's side of the nose at rest, so the gap to a resting bearing stays.
- The push may lean off the lane's centre line in mid stroke; the lane's walls guide the bearing.
- The rubber band sits in each lever tail's slanted slot, 1.5 wide with a 0.5 mouth.
- Each floor bump is 1.0 high on a rounded 20 degree ramp; the foot round starts 0.05 below the plate top. A finger notch 0.6 D wide opens the floor in front.
- The rubber band loops the two lever tails in a closed bay at Z 0 to 5, behind the lanes.
- The wall plate is 45.2 wide for every bearing size, with a T tongue (31.3 head, 25.8 neck), a 3.8 rail down each
  side and four HSW knobs in two staggered columns (`features/hsw`, margin 0.3).

## Fasteners

Each pivot takes an M2 x 10 socket head cap screw and an M2 nut (`models/fastener`). The head lies flush in a pocket in
the floor's underside. The nut slides into a slot in the body from the back; the wall plate closes the slot. Layered
bridges print the head pocket's floor and the nut slot's roof.

## Fits

| Fit | Gap |
| --- | --- |
| Lane to bearing | 0.35 a side |
| Lever to its slot, in Z | 0.1 a side |
| Lever bore to collar | 0.2 |
| Wall plate to the back slot | 0.35, and 0.2 under the slot's closed end |

The lever gaps are below the gallery's Regular 0.35: the levers are to be guided closely. The floor, collars and body
are clamped faces and touch.

## Retained sharp corners

The bump's ends beside the lane walls, the front lips' undersides, the lever slot's front edges, the post's stop face,
the nut seat, the corners where the bridge steps of the nut slot and the head pocket meet the screw hole, and the meeting faces of body, floor and collars stay sharp. The wall
plate's two back side edges take a 0.3 chamfer, because a knob comes within 0.43 of them.

## Test section

`BuildTestSection` builds the body to Z 30, the floor and both levers, without the wall plate.
