# Mechanical NAND
**Build status:** Not built yet.

![The left input is down, but the right input still supports the green output.](images/hero.png)

Pull both orange tails down 6 mm to drop the green slide. Push either tail back up to raise it.
The inputs use pull-down logic. Read the centre of the output tip. A projection over 7 mm means high.

| A | B | Output | Projection beyond the bed under gravity |
|---|---|---|---|
| 0 | 0 | 1 | 10 mm |
| 0 | 1 | 1 | 10 mm |
| 1 | 0 | 1 | 10 mm |
| 1 | 1 | 0 | 4 mm |

| Both inputs up | Both inputs down |
|---|---|
| ![Both tails support the output](images/front.png) | ![The green slide drops 6 mm](images/low.png) |

## Assembly

![Bed, two side guides, centre divider, two inputs and output in assembly order](images/exploded.png)

| Part | Quantity | Material |
|---|---:|---|
| ![Bed](images/bed.png) Bed | 1 | Aluminium |
| ![Guide](images/guide.png) Side guide | 2 | Aluminium |
| ![Divider](images/divider.png) Divider | 1 | Aluminium |
| ![Input](images/input.png) Input | 2 | Acetal |
| ![Output](images/output.png) Output | 1 | Acetal |

Bond the guides along the long edges, 1 mm in from each edge. Centre the divider at the lower end.
Use a 0.5 mm bond line. Stop the adhesive 1 mm short of each guide end to clear the bed bevel. Leave both 8 mm lanes clear. Once the bond cures, place the sliders on the bed.
Mark each tail 10 and 16 mm from its lower end. Align the chosen marks with the lower bed edge.

Prop the bed face up at 60° above horizontal. Hold both tails at their marks as you read the output.
Your hands supply the input forces continuously. There are no detents or stops to store a setting.
The slides are loose and can fall out if you turn the bed over. The drawings show a 0.5 mm gap
between the output and its supports. Gravity closes the gap in use. The table gives nominal positions.
A single support can tilt the output slightly within the guide clearance.

See the [dimensions](instructions.md) and [build and checks](../../docs/models/mechanicalnand.md).
