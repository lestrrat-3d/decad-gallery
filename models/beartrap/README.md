# Bear trap toy jaw
**Build status:** Not built yet.

![Reference-sized jaw with two barrels and teeth](images/hero.png)

Each of two identical jaws has a semicircular ring, two pivot barrels, and eleven teeth on one face. Each tooth
uses a rounded trapezoid approximated from a sampled reference section. The barrels follow the reference's
middle-cut profile; their full three-dimensional transition has not been verified. Spring placement and
assembly fit are not established.

The reference mirrored pose has 8.5 mm barrel spacing, but its teeth overlap. A 0.25 mm
independent mesh grid estimated 1613 mm³ overlap in the reference and 1483 mm³ in this model.
The observed pose shown opens one jaw 10.5° about the shared pivot. The grid finds no overlap
and a 0.256 mm tooth-axis gap; Decad bounds the pair gap at 0.190 ± 0.088 mm. The closed
limit is not proven.

![Exploded view of both jaws from above](images/jaw-top.png)

| Part | Quantity | View |
| --- | --- | --- |
| Identical jaw | 2 | ![Jaw pair](images/index.png) |

The ring-to-barrel grooves have four known 135-degree inside turns at (X, Y, Z) =
(±61, 0, 10) and (±67, 0, 10) mm. A 0.5 mm tangent fillet needs 1.207 mm setback
on each face, but only 1.000 mm of ring land is available. The reference has gentler grooves.
