# Modular mechanical NAND
**Build status:** Not built yet.

![The red strip pulls the green output toward two orange inputs](images/hero.png)

Lay the bed flat. All three sliders move sideways, parallel to the table. A stretched rubber strip
retracts the output, so the gate needs no downhill slope. Pull either orange tail out 6 mm to set it
to 1. Only pulling both tails out lets the green output retract. Push either tail back in to reset.

| A | B | Output | Nominal output projection beyond the bed |
|---|---|---|---|
| 0 | 0 | 1 | 10 mm |
| 0 | 1 | 1 | 10 mm |
| 1 | 0 | 1 | 10 mm |
| 1 | 1 | 0 | 4 mm |

| Both inputs pushed in | Both inputs pulled out |
|---|---|
| ![The output extends](images/front.png) | ![The output retracts by 6 mm](images/low.png) |

## Connect two gates

![The purple bar connects the left output to input B on the reversed right gate](images/pair.png)

Turn the second gate half a turn on the table. Fix both beds to a common board with their centrelines
40 mm apart. Set the input edge of the right bed 40 mm along the left bed from its input edge.
Pull both left inputs out and push the right B input in. Seat both outputs against their inputs.
Bond the purple bar across the outer 3 mm of the left output pad and the right B pad with a 0.5 mm
bond line. Leave a gap between the bar and the rubber. The bar moves both pads 6 mm together.
As the left output extends, it pulls the right input out. Place the second gate on the left to drive A.

Use a stronger strip on the first gate. Its minimum pull must exceed the second strip's maximum pull
plus sliding resistance in both gates. With the second free input pulled out, cycle the first gate
and check both strokes before use. The CAD checks cover contact and travel. Strip force, friction,
binding and bond strength still need bench tests.

## Assembly

![Bed, two guides, divider, two inputs, output, two retainers, three small pads, output pad, rubber strip and connecting bar](images/exploded.png)

| Part | Quantity per gate | Material |
|---|---:|---|
| ![Bed](images/bed.png) Bed | 1 | Aluminium |
| ![Guide](images/guide.png) Side guide | 2 | Aluminium |
| ![Divider](images/divider.png) Divider | 1 | Aluminium |
| ![Input](images/input.png) Input | 2 | Acetal |
| ![Output](images/output.png) Output | 1 | Acetal |
| ![Retainer](images/cap.png) Retainer | 2 | Aluminium |
| ![Small pad](images/pad.png) Two input pads and one fixed anchor | 3 | Acetal |
| ![Output pad](images/head.png) Output pad | 1 | Acetal |
| ![Strip](images/band.png) Return strip | 1 | Rubber |
| ![Link](images/link.png) Connecting bar | 1 per connection | Aluminium |

Use adhesives compatible with each pair of materials. Keep the 0.5 mm bond lines within the joint
footprints. Bond the guides 1 mm in from each long edge. Centre the divider at the input end.
Stop adhesive 1 mm short of each bed bevel and keep both 8 mm tracks clear.

Bond the pads and anchor as shown in the [dimensions](instructions.md). Place the sliders on the bed.
Bond the retainers over the guides. Each overlaps the sliders by 2 mm. Keep adhesive out of their paths.

Use a 2 mm wide, 0.5 mm thick strip. Leave 30 mm of relaxed rubber between the 6 mm and 3 mm bonding
areas. Bond the longer end to the anchor. With both inputs pulled out, stretch the free span to 33 mm
and bond the other end to the inner end of the output pad. The free span reaches 39 mm at full extension.

Mark both tails 10 and 16 mm from their ends. Hold each unlinked input at its mark as you read the
output. There are no detents. Read a centre projection over 7 mm as high. The drawings show 0.5 mm
clearance at the contact faces before the strip seats the output.

See the [build and checks](../../docs/models/mechanicalnand.md).
