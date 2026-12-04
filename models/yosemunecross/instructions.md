# Hip-roof corner with a cross-shaped eaves joint

Construction contract for the second variant of 仕口 12 in 住吉寅七 and 松井源吾,
『木造の継手と仕口』 (鹿島出版会, 1989), pp. 92–98. The separate roof members make
this a gallery model. All members are timber.

## Parts and frame

Beam A runs through the crossing along X. Beam B stops at the crossing from +Y.
The short nose beam (鼻桁) projects along −Y. Beam B and the nose engage opposite
dovetail sockets in A. Their four arms give the assembly its cross-shaped plan.
Set Z = 0 at the bottoms of the three eaves beams. The main roof planes rise
in +X and +Y at 1:2. The center of the hip follows the 45° bisector.

The parts photo identifies beam A, beam B, the nose, the hip and two jack rafters.
Beam A already carries a short centered projection in that photo. The finished
photo shows the matching projection on the nose beam. The demonstrator models
the two projections as part of their beams. The photographs leave the exact
attachment and the visible fasteners undimensioned.

## Fixed stock and dovetails

| Member | Book dimensions |
| --- | --- |
| Beam A | 120 × 160 section. Its outer end is 180 from the crossing. The crossing spans 120 along A. The underside opening is 80 × 30, centered at the crossing. |
| Beam B | 120 × 160 section. Dovetail head 45 across and neck 30 across. The axial tongue length is 30. Its upper rafter seat is 45 along the beam. |
| Nose beam | 120 × 160 section. The end is 120 from its marked junction line. Its tongue extends by 30 from the shoulder. The end rafter slot is centered and 45 across. |
| Hip | 90 across, with two 45 halves. At the nose the virtual ridge is 15 above the side edges in the stock section. The side mark advances by `90√2/3`. |
| Jack rafters | 45 across and 55 deep normal to the underside. The end cuts are compound and mirror across the hip. |

Beam A's plan chain reads `ℓ + 30 + 15 + 15 + 30 + ℓ = 120`.
It gives ℓ = 15 at the equal face setbacks. Match each dovetail head to
the socket on its own face. The 45 and 30 widths give 7.5 mm on each
flank over its 30 mm run. Keep the just-cut working planes coincident
in the nominal construction and open the sockets by the selected Tight
clearance normal to the mating planes. A rise-line shoulder at the top
clears the seat in the recipient. Apply the 45 mm common-rafter seat
and the corresponding marks to B and the nose before placing the hip.

The reference for the nose's 120 mm is the marked junction line on
page 94, with ℓ between that line and the nose's shoulder. The 120
is therefore a datum-to-end span. Measure the tongue and stock cutoffs
from their own references when verifying the body.

## Roof and seat geometry

The open circle marks common pitch 1:2, the solid circle marks hip pitch
`1:(2√2)`, and the triangle marks half pitch 1:4. The 1:4 line is the
trace of the hip seat on a vertical eaves-beam face. In an inclined
normal section the hip backing has slope 1:3. Given crown drop b,
each backing spans 3b and the top flat is `90−6b`. Keep
`0 < b < 15` and the normal stock depth H larger than b.

In beam A, the common rafter plane cuts the outside face k below
the top and meets the top at run 2k from that face. Transfer the top
lines to the two unrelieved inner beam edges to establish the hip
seat layout. On the centered hip strip, locate consecutive shoulder
planes by intersecting the hip side planes, eaves faces and the stated
pitch planes. A run parallel to the hip in world plan changes
height by that run divided by `2√2`. Use that relationship for the
`a₁/(2√2)`, `a₂/(2√2)`, `e/(2√2)` and `f/(2√2)`
callouts; apply each once to the span bearing the same letter.
The hip uses the difference e−f where the nose and main beam seat
overlap in elevation. The drawings show a separate lower bearing
over the nose. The demonstrator lowers that bearing by an estimated
8 mm normal to the seat. The hip retains a matching foot inside
the nose beam's sides and short of its shoulder with A.
The side elevations on page 94 show a sloping upper edge on the
nose tongue and a flatter top on B's tongue. They leave the
finished tongue heights undimensioned.

Place each jack-rafter end in the compound housing on its hip cheek.
The vertical inner wall of each housing is parallel to that cheek.
Fit the rafter between the walls and clear its head and underside
by the selected normal clearance. The visible rafter top stops at
the cheek. Reduce the inserted head by an estimated 10 mm at its top and cap the
housing above that reduced section. This leaves wood above both
housings and keeps the heads below the backed edges as in the
finished photo. For a 45 mm width
the station difference along the 5-sun rafter is `45√5/2`.
The mark through the 55 mm depth in the hip side view is
`55√10/3 ≈ 57.9751`. For the end rafter pockets in the nose and
A the two common-pitch surfaces are separated by 55 mm normal to
their slope. Bevel the stock to the upper plane. At each end keep a
45 mm projection with its cutoff square to the slope. The beam A
projection meets the upper plane. The nose projection steps down
an estimated 10 mm normal to that plane at the shoulder. Both projections are
35 mm deep normal to the top and join
the thick part of the beam at its outboard datum. The section depth
and exposed length are estimates from the finished photo.

The hip's nose is for a fascia square to the rafters' slope.
In the side layout of Fig. (f), let the auxiliary step OP be j.
Then OS = 3j and OQ = 5j, so the 3:5 relation gives the
longitudinal mark from the length assigned to the associated cut.
A perpendicular section for hip width W gives a half-run W/2
and an auxiliary rise W/6. Its slanted length is W√10/6.
Multiplying by 2/√5 gives the called-out advance `W√2/3`,
or `30√2` at W = 90. Locate the two fascia planes through the
virtual ridge point, at section height `H+15−b`.
They are perpendicular to the common-rafter directions. In hip coordinates
t along the axis, v across and n up in the normal section, either fascia
plane gives a change in nose station of `6(|v| + (H+15−b−n)/3)/(5√2)`.
At a side edge v = ±45 and n = H−b, this is `30√2`. The
15 mm is the vertical difference in the normal section.

## Caller inputs and unresolved layout marks

The book does not assign numerical values to the inputs below.
The demonstrator estimates the undimensioned lengths from the finished photo.

| Input | Meaning and bounds |
| --- | --- |
| `HipDepth`, `HipBackingDrop` | Normal stock depth H and backing drop b. Require positive side height and a positive crown flat. The hip-side rafter housings leave positive material beyond their 55√10/3 layout depths. |
| `CommonRafterDrop` | k, the drop to the outer 口わき線. A positive k puts the top trace 2k from the outside. Both traces must cross their respective beam tops. |
| `BeamAInboard`, `BeamBInboard`, `HipOutboard`, `HipInboard` | Stock cutoffs at the broken views. Each member extends beyond every joint made into it. Keep A's 180 mm outboard datum and the nose's 120 mm datum span. |
| `BeamARafterStation`, `BeamBRafterStation`, `SideRafterOutboard` | Position and extend the long rafters on each plane, through the eaves seat and into the hip cheek. |
| `EndRafterOutboard` | Squared outer cutoff of each 45 mm beam extension, measured along the pitch from the bearing reference. |
| `RafterHousingDepth` | From the outside hip cheek to the vertical inner wall. Leave both pockets below the crown flat. |
| `PostMortiseDepth` | Depth of A's 80 × 30 underside opening. Keep stock between its top and the lowest planned roof bearing or socket above it. |
| `DovetailDepth` | Tongue height measured from the uncut beam top. Both necks must retain material below their roof bearings. The lower nose bearing trims the nose tongue below B's tongue. |
| `FitClearance` | Gallery allowance normal to each mating plane. The Tight class needs a measured lower bound of 0.2 mm. |

The supplied views leave the exact endpoints of a, a₁, a₂, c, d, e, f, g, m and o
open. The demonstrator derives the cuts from a shared pitched bearing plane, the
named roof datum and the eaves faces. It derives the upper terminations of the
dovetails from those cuts and uses the named dovetail depth for the lower ones.
The lettered marks identify layout checks once their endpoints can be confirmed.

The demonstrator chooses 240 and 275 for the inboard eaves
cutoffs, a dovetail height of 78, an underside mortise depth of 40,
H = 96.5, b = 12.5 and k = 20. The narrower crown flat at the nose is
an estimate from the finished photo and keeps the 1:3 backing.
The virtual ridge nose cutoff and rear hip
cutoff are 340 and 390 along the axis. Place the long jack rafters at
stations 175 and 165. The long tails run 160 mm outboard from their
bearing references. The projection cutoff is 210 mm from its reference,
which gives an exposed length of about 72–92 mm in plan through the
inclined sections. Each hip housing reaches 12 mm into its cheek.
Use 0.25 mm normal clearance. The
unspecified dovetail height and the chosen bearing planes are
demonstrator inputs.

## Verification and assembly

1. Install beam B into beam A and the decorative nose into the opposite
   socket. Check the tenon and socket head widths, neck widths, lengths
   and perimeter clearance. Both sockets open upward for vertical insertion.
2. Fit the hip across the through beam and nose. Check its 45° plan
   axis, slope `1/(2√2)`, paired 1:3 bevels and the as-built
   nose-cut advance.
3. Seat the rafters on both slopes. Measure 45 × 55 stock in each local
   section and verify the compound cuts and bearing gaps from built bodies.
4. Verify every Sketch before its geometry is consumed, and check all
   placed bodies with VerifyAll tessellation and pairwise gaps. Group
   the eaves beams, hip and rafters in the document by role.

The demonstrator covers the photographed members and keeps the lettered
seat endpoints and intermediate assembly details open for confirmation.

## Materials

No part is printed. All six members represent cut timber. The owner approved
retaining the sharp cut edges as a one-time exception for Yosemune.
