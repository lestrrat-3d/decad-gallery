# Captive mechanical NAND
**Build status:** Not built yet.

![Two NAND gates share a bolted lid. A purple link joins the left output to the right input.](images/hero.png)

Lay the gate flat. Pull a tail out 8 mm to assert it. Keep driving both inputs while reading the tip.
The red rubber strip retracts the output against the farther input. Only two extended tails let the
output retract. A fixed metal key passes through a closed window in each slide. Lifting or turning
the gate over cannot release a slide without breaking that window or removing the key.

| A | B | Output | Nominal projection beyond the bed after seating |
|---|---|---|---|
| 0 | 0 | 1 | 29.5 mm |
| 0 | 1 | 1 | 29.5 mm |
| 1 | 0 | 1 | 29.5 mm |
| 1 | 1 | 0 | 21.5 mm |

Read the centre of the tip. A projection above 25.5 mm means high. The drawings include 0.5 mm of
assembly clearance between the output and the ends of the inputs.

| One left input pulled out | Both left inputs pulled out |
|---|---|
| ![The left output drives the right input out](images/front.png) | ![The left output pulls the right input back in](images/low.png) |

These two views hide the lid and its six screws to show the keys in their windows.
The free right input stays pulled out, so the second gate inverts the first.

## Join two gates

![The short bolts run through the purple bar into the two sliders outside the frame](images/pair.png)

Turn the right bed 180° on the table. Set the centres 40 mm apart with the short edges aligned.
A common lid replaces both single lids and fixes the beds to each other. A separate moving bar bolts
through the left output and right input B. Their hole centres are 32 mm apart. Neither short bolt
touches the frame. The bar transmits both directions of the 8 mm stroke.

Use a stronger strip in the first gate. Its minimum pull must exceed the second strip's maximum pull
plus sliding resistance in both gates. The strip must stay taut with the output retracted.
The CAD checks cover nominal travel, engagement and clearance. Bench tests still need to measure
friction, binding, strip force, adhesive life and how much motion the joints lose under load.

## Parts

![Two beds, three slides and keys per bed, two strips, eight screws and nuts, common lid and coupling bar](images/exploded.png)

| Part | Quantity for a pair | Material |
|---|---:|---|
| ![Bed](images/bed.png) Bed | 2 | Aluminium |
| ![Single lid](images/single.png) Single lid | Use one for a standalone gate | Polycarbonate |
| ![Common lid](images/lid.png) Shared lid | 1 | Polycarbonate |
| ![Input](images/input.png) Plain input | 3 | Aluminium |
| ![Driven](images/driven.png) Input with link bore | 1 | Aluminium |
| ![Output](images/output.png) Plain output | 1 | Aluminium |
| ![Drive](images/drive.png) Output with link bore | 1 | Aluminium |
| ![Small key](images/key.png) Input key | 4 | Aluminium |
| ![Large key](images/wide.png) Output key | 2 | Aluminium |
| ![Band](images/band.png) Elastic strip | 2 | Rubber |
| ![Link](images/link.png) Coupling bar | 1 | Aluminium |
| ![Frame screw](images/long.png) M2 × 16 socket head screw | 6 | Steel |
| ![Link screw](images/short.png) M2 × 10 socket head screw | 2 | Steel |
| ![Nut](images/nut.png) M2 hex nut | 8 | Steel |

## Assembly

1. Machine the [parts](instructions.md) using the [slot and bore dimensions](steps.md).
   Deburr each through window. A standalone gate uses three plain slides. To convert two standalone
   units, replace the two slides that need link bores, or machine those bores and nut seats first.
2. Place the large key inside the output window. Align the key with the bed hole while holding
   the output retracted. Bond a 4 × 2 mm rubber strip with 11 mm relaxed length between the key and
   the far window wall. Allow 0.5 mm adhesive at each end. Keep the strip centred through the
   thickness and let the adhesive cure before cycling. Do not bond a moving slide to the bed.
3. Tape the three M2 nuts into the hex recesses under each bed. Place the beds flat on a board.
   Lay the output and its key on each bed. Drop each input over a small key and align the bores.
   Keep the key sides parallel to the window walls. Centre each key with two removable 0.4 mm shims.
4. Remove the shims and lower the lid over the keys. Insert the long screws from above and tighten in stages.
   The metal keys take the clamp load. Their 6.5 mm height leaves 0.5 mm total play for the
   6 mm slides. Remove the tape and check free travel.
5. For a pair, align the two link bores outside the lid. Support the exposed ends and fit nuts from
   below. Lower the bar onto the slides, insert both short screws from above and tighten.
   The bar clamps directly to the moving ends. Check the stroke before applying removable threadlocker
   to the metal threads. Keep threadlocker away from the polycarbonate and running faces.
6. Mark each input 22 and 30 mm from its tail. Hold each free input at the chosen mark.
   Cycle the four settings and verify that the driven tail follows the first tip without binding.

To separate the modules, support both tails and remove the short screws, nuts and bar.
Restrain the loaded output before removing the frame screws and lid. Lift the output and its bonded
key together. Return each module to its single lid before lifting it by the frame.

See the [build and checks](../../docs/models/mechanicalnand.md).
