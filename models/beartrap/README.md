# Bear trap toy fixture
**Build status:** Not built yet.

![Two toothed jaws on a base with pivot pins and a torsion spring](images/hero.png)

This fixture adds a base, stop, purchased pivot hardware and a printed torsion spring to the two reference-sized toy
jaws. It has no latch yet. Nobody has physically built or tested it. The tooth outline approximates a sampled
reference section; the full three-dimensional barrel transition has not been verified.

![The jaws in the set pose](images/set.png)

The closed pose turns one jaw 38° about the pivot; the set pose turns it 50°. A grid of columns through the real
0.05 mm tessellations samples both poses at 0.25 mm and 0.5 mm spacing. At 38°, the sampled minimum opposing rim
column gaps are 9.616 mm and 9.662 mm. The rounded stop and jaw have no sampled overlap; their minimum column gaps
are 0.069 mm and 0.202 mm. At 50°, their sampled gaps are 2.406 mm and 2.483 mm. Column gaps and overlap volumes
are estimates, not minimum-distance proofs or proof of physical contact. The stop stands on the base at
X = 58..62, Y = 13..17 and Z = 4..54.

![Exploded fixture showing the base, two jaws, two pins, four shaft collars, the spring, the spring anchor, its bolt and its nut](images/jaw-top.png)

| Part | Quantity | View |
| --- | ---: | --- |
| Printed base and stop | 1 | ![Base](images/base.png) |
| Printed jaw | 2 | ![Jaw](images/jaw.png) |
| Printed torsion spring | 1 | ![Spring](images/spring.png) |
| Printed spring anchor | 1 | ![Spring anchor](images/anchor.png) |
| Purchased 9 x 50 mm pin | 2 | ![Pin envelope](images/pin.png) |
| Purchased shaft collar | 4 | ![Collar envelope](images/collar.png) |
| Purchased M2 x 10 socket head cap screw | 1 | ![Bolt](images/bolt.png) |
| Purchased M2 hex nut | 1 | ![Nut](images/nut.png) |

The base has four 10 mm pivot bores. The 9 mm pins have 0.5 mm nominal radial clearance; the three axial gaps between
each post and pair of jaw barrels are 0.5 mm. Each pin is held by two purchased 9 mm bore, 18 mm outside diameter, 10
mm wide shaft collars. The modeled collars are envelopes and omit the set screws. The selected [RS PRO CABU09Z
collar](https://assets.rs-online.com/image/upload/v1699616244/Datasheets/ff852a21b4de94ea8e43de843544e926.pdf) uses an
M5 set screw. The pin and collar manufacturer tolerances, grip and assembled fit remain unverified.

Round the posts' vertical edges R1 to remove sharp corners, and round their roots R2. The base perimeter has
0.5 mm chamfers. Print the base on its flat bottom and the jaws on their flat sides. Slide each purchased pin through
the aligned support and jaw bores and secure a collar outside each support, leaving a 0.35 mm nominal axial gap.

The ring-to-barrel grooves retain four known 135° inside turns at (X, Y, Z) = (±61, 0, 10) and (±67, 0, 10) mm in
the jaw's local coordinates. A 0.5 mm tangent fillet needs 1.207 mm setback on each face, but the ring land is
1.000 mm. The reference has gentler grooves.

## Spring and anchor

The spring is the gallery [torsion spring](../torsionspring/) with 1.2 mm wire, 21.1 mm outside diameter, six body
turns, 28 mm legs and a left-hand coil. Its coil starts at X = 79.1 on the pivot axis and wraps the outer collar at
the positive end; its 9.35 mm inner radius leaves 0.35 mm nominal radial clearance round the 9 mm collar. The leg
angle is 150° in the closed pose and 138° in the set pose, so the spring winds by the jaw's extra 12° turn.

The lower leg enters a 5 x 5 x 12 mm seat post on the base at X = 76..81, Y = -25..-20. The post has R1 vertical
edges and an R2 root. Its 2 mm bore runs along the leg and leaves 0.4 mm nominal radial clearance round the wire.

The upper leg passes through a 2.1 mm bore in a removable anchor. The anchor is a 32 x 7 x 3 mm bar on the moving
jaw's ring face and a 6 x 19 x 21 mm stem beyond the barrel end, joined with R1.5 roots. One M2 x 10 bolt clamps the
bar to the ring: its head sinks flush into the bar, and its nut sits in a hex pocket open to the ring's toothed face,
between the teeth at 143.1° and 157.5°. The bolt tip ends inside the nut, 1 mm short of that face. Both jaws are the
same printed part, so the fixed jaw carries an unused bolt hole and nut pocket. Print the anchor standing on the
stem's outer face. Bolt clamping alone stops the anchor turning about its bolt; that has not been tested.

`ContactPair` proves these gaps between whole bodies at both poses. The tests require each lower bound to stay at
or above 0.35 mm, or 0.25 mm for the bolt and 0.1 mm for the nut.

| Pair | Closed | Set |
| --- | ---: | ---: |
| Spring and anchor | 0.449 ± 0.012 mm | 0.409 ± 0.012 mm |
| Spring and base | 0.400 ± 0.024 mm | 0.400 ± 0.024 mm |
| Spring and moving jaw | 6.682 ± 0.054 mm | 6.722 ± 0.054 mm |
| Anchor and base | 16.206 ± 0.015 mm | 15.921 ± 0.015 mm |
| Bolt and moving jaw | 0.297 ± 0.044 mm | 0.297 ± 0.044 mm |
| Nut and moving jaw | 0.173 ± 0.044 mm | 0.173 ± 0.044 mm |

The anchor bar and the ring face form a clamped seam, which Decad reads as a contact band of ± 0.091 mm.
`Document.Verify` reports no interferences in either pose. It leaves seven pairs undecided in both poses: the spring
against the base, the anchor, the outer collar and the pin; the anchor against the moving jaw and the bolt; and the
bolt against the nut. In the closed pose it also leaves the base and the moving jaw undecided. It reports no other
pair. The table above proves the spring's gaps to the base and the anchor separately.

Some fits and the motion are not proven:

- Decad has no gap proof between the spring and the outer collar it wraps, or between the spring and the pin.
  `ContactPair` returns no gap proof and `Document.Verify` leaves both pairs undecided. The 0.35 mm collar clearance
  is the nominal design value only.
- The spring bends, so no rigid motion check covers it. A spring built at every 2° from 38° to 50° keeps at least 0.35
  mm, proven at each step, from the anchor, the moving jaw and the base. The gaps between those steps are not checked.
- The anchor, bolt and nut turn rigidly with the jaw. `Document.VerifyMotion` reports no collisions, and no
  interferences with the base, fixed jaw, pins and collars at the 65 sampled poses, 0.1875° apart. It leaves every
  interval between those poses undecided, so the motion between poses is not certified.
- The spring is printed PLA geometry. Its coils are 0.0012 mm apart at the derived 1.2012 mm pitch. Its force, its
  printability and whether its coils stay separate are not established.