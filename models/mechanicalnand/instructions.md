# Modular mechanical NAND

## Materials

No part is printed. Machine the frame and coupling bar from aluminium and the sliders and pads from
acetal. Use adhesive rated for acetal. Use a 0.5 mm bond line throughout. Trim all adhesive within
the footprint of each joint and stop 1 mm short of bed bevels. Fit a preloaded rubber strip per gate.

## Operation

Lay the bed flat. Both inputs and the output travel horizontally. Drive each input independently.
Pulling a tail 6 mm toward −Y asserts that input. The rubber strip pulls the output toward −Y until
the more advanced input supports it. Either unasserted input holds the output high. Two asserted
inputs let it retract. Push either input toward +Y to reset. The driver maintains both input positions.

## Dimensions

All dimensions are mm. A and B are booleans, both false by default. The bed spans X from −14 to 14,
Y from 0 to 46 and Z from −3 to 0. Two 4 × 46 guides border the bed at X = ±9 on their inner faces.
A central 2 × 14 divider starts at Y = 0. All guides span Z from 0.5 to 4.5.
Centre each 7 × 32 input in its lane at X = ±5. A is on the left. Its upper end and B's upper end
each reach Y = 22 when false or 16 when true. Centre the 17 × 34 output across both tracks.
Each slider spans Z from 0.5 to 4.5. Show the output 0.5 above the higher input along Y.
This unloaded pose shows the regular fit with a 0.35 mm minimum. The band closes the axial gap.
Bevel all four edges of both broad faces of the bed and output by 0.5 at 45 degrees.

Bond 6.5 × 46 retaining strips over the guides flush with the outer faces. They span Z from 5 to 7.
Bond two 2 × 6 input pads centred across the inputs, starting 1 mm from the tails. Bond a 5 × 8 output
pad centred across the output, ending 1 mm before its tip. Bond a 2 × 6 anchor on the divider at Y = 2.
The pads and anchor span Z from 5 to 8. Bond the 2 × 0.5 elastic strip along the centreline on top of the
anchor and the first 3 mm of the output pad. It spans Z from 8.5 to 9. Its mounted length varies by 6 mm.

## Coupling

Mount another bed at (40,40,0) turned 180° around Z. Its B pad centre lies at X = 35.
A 39 × 3 × 2 bar attaches across the first output pad and the second B pad. Bond it after seating
the outputs against the inputs. Both ends then move 6 mm together. The reverse orientation makes
extension of the first output pull the next input out. Mirror the layout to drive A instead.
