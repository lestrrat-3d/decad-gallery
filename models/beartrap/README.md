# Bear trap toy fixture
**Build status:** Not built yet.

![Two toothed jaws on a base with pivot pins](images/hero.png)

This fixture adds a base, stop and purchased pivot hardware to the two reference-sized toy jaws. It has no spring
or latch yet. Nobody has physically built or tested it. The tooth outline approximates a sampled reference section;
the full three-dimensional barrel transition has not been verified.

![The jaws in the set pose](images/set.png)

The closed pose turns one jaw 38° about the pivot; the set pose turns it 50°. A grid of columns through the real
0.05 mm tessellations samples both poses at 0.25 mm and 0.5 mm spacing. At 38°, the sampled minimum opposing rim
column gaps are 9.616 mm and 9.662 mm. The rounded stop and jaw have no sampled overlap; their minimum column gaps
are 0.069 mm and 0.202 mm. At 50°, their sampled gaps are 2.406 mm and 2.483 mm. Column gaps and overlap volumes
are estimates, not minimum-distance proofs or proof of physical contact. The stop stands on the base at
X = 58..62, Y = 13..17 and Z = 4..54.

![Exploded fixture showing the base, jaws, pins and shaft collars](images/jaw-top.png)

| Part | Quantity | View |
| --- | ---: | --- |
| Printed base and stop | 1 | ![Base](images/base.png) |
| Printed jaw | 2 | ![Jaw](images/jaw.png) |
| Purchased 9 x 50 mm pin | 2 | ![Pin envelope](images/pin.png) |
| Purchased shaft collar | 4 | ![Collar envelope](images/collar.png) |

The base has four 10 mm pivot bores. The 9 mm pins have 0.5 mm nominal radial clearance; the three axial gaps
between each post and pair of jaw barrels are 0.5 mm. Each pin is held by two purchased 9 mm bore, 18 mm outside
diameter, 10 mm wide shaft collars. The modeled collars are envelopes and omit the set screws. The selected
[RS PRO CABU09Z collar](https://assets.rs-online.com/image/upload/v1699616244/Datasheets/ff852a21b4de94ea8e43de843544e926.pdf)
uses an M5 set screw. The pin and collar manufacturer tolerances, grip and assembled fit remain unverified.

Round the posts' vertical edges R1 to remove sharp corners, and round their roots R2. The base perimeter has
0.5 mm chamfers. Print the base on its flat bottom and the jaws on their flat sides. Slide each purchased pin through
the aligned support and jaw bores and secure a collar outside each support, leaving a 0.35 mm nominal axial gap.

The ring-to-barrel grooves retain four known 135° inside turns at (X, Y, Z) = (±61, 0, 10) and (±67, 0, 10) mm in
the jaw's local coordinates. A 0.5 mm tangent fillet needs 1.207 mm setback on each face, but the ring land is
1.000 mm. The reference has gentler grooves.
