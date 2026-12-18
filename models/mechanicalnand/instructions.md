# Captive mechanical NAND

## Materials

No part is printed. Machine the slides, bed, spacer keys and link from aluminium. Use a clear polycarbonate
lid and M2 socket cap screws with M2 nuts. Wire-cut the rectangular through slots. Deburr all running faces.

## Motion

Drive each input 8 mm outward to assert it. Maintain the position with the external driver. A stretched rubber
strip retracts the output against the farther input. Both tails must extend before the output can retract.
The stroke runs parallel to the bed. All dimensions are mm. Both input booleans default to false.
The model shows running gaps before seating. Allow 0.5 mm for the output to seat along Y.

## Capture

The bed spans X ±16, Y 0 to 60, Z −5.6 to 0. The lid has the same plan at Z 7 to 13.1.
M2 × 16 screws through three spacer keys clamp the plates to a 6.5 mm separation.
Each input is 12 wide, 50 long and 6 thick, centred at X ±8, ending at Y 28 or 20.
The output is 28 wide, 61.5 long and 6 thick, centred at X 0. It starts 0.5 beyond the farther input.
All three slides span Z 0.5 to 6.5. No slot opens to a slide edge. Every key passes through
a closed slot and each screw passes through both plates and its key. The key ends have 0.25 mm
assembly allowance at each face before tightening. The final sliding clearance totals 0.5 mm.

Use the dimensions in steps.md for slot and fastener locations. Bond a 4 × 2 rubber strip between the
output key and the far slot wall with 0.5 mm rubber-compatible adhesive at each end.
Use an 11 mm relaxed span. The rubber supplies force only. It retains no rigid part.

## Modules

A double-width lid replaces the two single lids to join the frames. The second bed rotates half a turn
in the plane about (20,30). The moving link attaches to the first output and second B with two M2 × 10
bolts through aligned bores. The link, output and B translate together as one rigid carriage.
Both fasteners clamp only that carriage. The second input A is independent and defaults to false.
