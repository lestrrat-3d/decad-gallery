# Hip-roof corner with T-shaped eaves beams

## Source and extent

This model represents the first variant of 仕口 12 in 住吉寅七 and 松井源吾,
『木造の継手と仕口』 (鹿島出版会, 1989), pp. 86–91. The four assembly photos show
two eaves beams locked with a wedge, a hip rafter and one jack rafter on each roof face.

## Materials

The six members are timber. No part is printed.

## Retained sharp corners

The exposed edges and all mating corners of the two eaves beams, hip and two
jack rafters retain their cut outlines. Decad refuses the shared-corner
chamfers at the beam A shoulder and on the sloped members. The owner approved
a one-time exception to surface edge finishing for the Yosemune model.

## Demonstrator inputs

The book gives the stock sections, principal joint dimensions and pitches. It leaves
the following dimensions open. These defaults define the gallery demonstrator.

| Input | Default (mm) | Measurement |
| --- | ---: | --- |
| `BeamALength` | 230 | From A's shoulder to its inboard end. Estimated from step 1. |
| `BeamBInboard` | 230 | From the eaves centerline crossing to B's inboard end. Estimated from the 180 mm outboard run in step 2. |
| `HipDepth` | 90 | H, normal to the underside through the crown flat. Estimated from step 4 and deep enough for the underside V. |
| `HipBackingDrop` | 6 | b, drop in the normal section from the crown to a side edge. Estimated from the end grain in step 4. |
| `HipOutboard` | 290 | From the ramp to the plumb outer cutoff, along the hip underside. Estimated from step 4. |
| `HipInboard` | 240 | From the ramp to the inboard end, along the hip axis. Estimated from step 4. |
| `EndRafterOutboard` | 185 | From the outer-face bearing reference to the end cutoff, along the rafter axis. Estimated from step 4. |
| `SideRafterOutboard` | 125 | Same measurement on the side jack rafter. Estimated from step 4. |
| `SideRafterStation` | 26.14 | Along beam B from the crossing. The low-X edge meets the hip band at the outside face, as in steps 1 and 4. |
| `WedgeLength` | 60 | Total run along the insertion direction. Estimated from steps 1 and 2. |
| `WedgeInsertion` | 20 | Distance from B's outside face to the inserted tip. Estimated from the drawn kerf and step 2. |
| `CommonRafterDrop` | 20 | f, from the top down to the common-rafter bearing trace on the outside face. |
| `BeamHousingInset` | 15 | Depth of the 120 mm housing on beam B's inside face. |
| `PostMortiseDepth` | 40 | Depth of the 80 × 30 mm opening from beam B's underside. |
| `FitClearance` | 0.25 | Minimum clearance at the matched faces. |

All inputs are positive and finite. Beam A's length exceeds the housing inset
so its inboard end extends beyond beam B's inner face. The common-rafter drop keeps the two layout
points within the inside edges before the housing cuts. The side-rafter seat
lies between the crossing and the inboard end. The stock must extend beyond
the steps and cover all four vertices of each rafter head. The clearance
must be at least 0.2 mm and under 1 mm. The underside mortise stops below
the eaves tenon. The housing inset is greater than the clearance and less
than half the tenon's 115 mm length. The uncut hip underside must also
clear A's protruding tenon. The allowed hip depth therefore depends on the
backing, roof datum, housing inset and clearance.

The side rafter can also use a caller-selected station farther along B. Keep
its nominal low-X edge on or beyond the hip's intersection with B's outside
face and keep the full strip inside the B stock.

## Reference planes

Put the crossing of the eaves beam axes at X = Y = 0. Positive X and Y run
inboard and Z is up from the beam bottoms. Beam B runs along X. Beam A runs
along Y. Their uncut sections are 120 mm wide by 160 mm deep. Their roof
faces rise at 1:2, one along X and one along Y.

The horizontal hip coordinate u is (X + Y)/√2 and the transverse coordinate
v is (Y − X)/√2. The hip axis has rise/run 1/(2√2). Its unit vector in
world coordinates is (2/3, 2/3, 1/3). The horizontal transverse unit
vector is (−1/√2, 1/√2, 0). The upward normal in the section perpendicular
to the hip axis is (−1/(3√2), −1/(3√2), 2√2/3).

Each roof face changes height by 1/(2√2) per transverse unit in a vertical
plane. Its change in the normal section is 1/3 per transverse unit. To
derive this, hold the coordinate along the hip axis fixed. A displacement
b in the section's upward direction changes world height by b·2√2/3
and each horizontal coordinate by −b/(3√2). The change in height above
either roof plane is therefore b·3/(2√2). Equating this magnitude to
3b/(2√2), the change from a transverse displacement of 3b, gives the
book's 1:3 backing.

## Hip stock

Use a 90 mm width and full section depth H. Measure H normal to the hip
axis from the planar underside to the flat at the crown. Each crown bevel
starts 3b in from a side and drops b to that side. This leaves a flat
of width 90 − 6b. Use 0 < b < 15 so the two bevels have a flat between
them, and H > b so both side faces have positive height. Give the
member positive run in both directions from the chosen stock reference.
The input lengths are along the inclined hip axis. Cut the outside face
vertically across the hip width at the outboard underside station. Step 4
shows the end-grain face dropping vertically from the backed crown.

For an independent check, the uncut section has area 90H − 3b², because
each removed triangle has area (3b)·b/2. Its uncut solid volume is
(90H − 3b²) times the sum of the two stock runs.

## Eaves beam A

The tenon is centered vertically at 80 mm and its thickness is 30 mm.
The end extends 115 mm from the beam end. The small shoulder extends
15 mm from the beam end and is 105 mm across. The main tenon measures
75 mm across between the 15 and 60 mm marks. The tenon projects through B.
The oblique line beside its offset edge marks the kerf that receives the
wedge in steps 1 and 2.

Drive the wedge inward along the centerline of the kerf, 9 mm toward +X for
every 60 mm toward +Y, with its tall faces vertical. Its centerline
runs from 6 mm inside the low-X tenon edge at the exposed head to 15 mm
inside that edge at the buried tip. The two ends are 10 and 2 mm wide in
plan. Those widths and lateral offsets are estimates from the photographs
and the tenon plan. The wedge occupies the 30 mm tenon height less
one fit gap on each horizontal face. Open the kerf by the fit clearance
normal to each tapered flank and past the tip. Leave material between the
kerf and the low-X tenon edge.

## Eaves beam B and roof seats

The outboard end of B is 180 mm from the crossing center. Its relief
across the branch is 120 mm wide. Its underside has an 80 × 30 mm
opening. Transfer pitch marks along each eaves beam to define its
bearing plane for the jack rafters.

In the plan, the run parallel to the hip has a factor 2√2/3 relative to
the length along the board because that is the cosine of the hip pitch.
The d and e callouts multiply the board lengths by that factor. The
side view of the hip places c along a line at the hip pitch relative to
the stock axis. Its installed direction is horizontal, so c transfers
to plan without that factor. The layout drop f (or ℓ) is half the common
pitch run from the outer face to the top intercept. The caller supplies
the drop because the source gives the pitch and omits the numerical
height of the layout reference. The hip shifts along its section normal
until its horizontal ramp clears the beam tops by the fit clearance.
The pitched seat gap is then the fit clearance divided by `2√2/3`.

## Layout of the crossing

Let f be the drop to the bearing plane at the exterior beam face. The
two top layout lines are X = −60 + 2f and Y = −60 + 2f. They meet the
unrecessed inner faces Y = 60 and X = 60 at the points G and H.
The two sides of the centered 90 mm hip meet the corresponding top
lines at J′ and K′. At both points the sum of the plan coordinates is
`s = −120 + 4f + 45√2`. The bearing plane through them is
`Z = 160 + (X + Y − s)/4`. Its face traces are at half pitch.

The stepped seat is at normal distance
`Q = H − b − 55√10/3` above the hip underside. The second subtraction
is the drop from the hip side's upper edge to the rafter depth mark.
Choose H and b so Q is positive. The flat seat starts at the outside
face of B, across the hip width. There is a clearance at that shoulder.
The two shoulder stations on the left and right sides of the hip
differ by `90·3/(2√2)` along the hip axis.

The seat ends where its plane meets the horizontal top of the eaves
beams. In the side view the ramp from the seat to the uncut underside
follows that horizontal plane. Stop the relief where it passes both inner
side faces at X = 60 and Y = 60, opening the resulting V by the fit
clearance. Figure (e) on page 91 transfers those faces to the hip
underside. The length c to the uncut underside on the side view is `3Q`,
since the ramp's drop
normal to the axis is Q and `sin(hip pitch) = 1/3`. Set t = 0 at
the start of this ramp, as in the side view, and let Y₀ be the
world Y coordinate of the underside at t = 0 and v = 0. At height Q,
the nominal outer shoulder solves
`Y₀ + 2t/3 + v/√2 − Q/(3√2) = −60`. The positive distances
from those two intersections to t = 0 are e and d. Their plan
lengths are `e·2√2/3` and `d·2√2/3`. Substituting the seat center and
the two half-width offsets gives `d = 3f` and `e = 3f + 135/√2`.

Use a single housing on the inside face of B over the 120 mm crossing.
The underside and top plans on page 87 show its step on that face and
a straight outside edge. The housing inset is a caller input. The tenon of A extends from its shoulder, which clears
the inner housing face. B has a 30 mm high socket with the 75 mm
through width and a shallow 105 mm counter-recess for the shoulder.
Keep the center of the socket at Z = 80. Put the 80 × 30 mm
underside mortise on the two eaves-beam axes. Its depth is a
caller input because the drawing specifies its opening.

The outboard roof line for the A-side rafter crosses the end of beam B.
Bevel that end to the roof top from the 5-sun line. The 55 mm
rafter section gives the common vertical difference `55√5/2`
between the top and underside planes. The book shows a centered
45 mm opening for the seat at that end. Put the B-side rafter at
its caller-supplied station and seat it in the top of B. In the photographed
assembly the common-pitch seat on the right meets the hip seat at B's outside
edge. Set the side rafter's low-X edge to `−60+45√2` at that face.

## Jack rafters

Use 45 mm across and 55 mm normal to the underside. The rafter on beam B
rises in +Y. Its underside passes through (S, −60, 160−f) on the beam's
outer face. S is the selected center station along beam B. The other
rafter swaps X and Y and has its own station. The outboard ends are
planes normal to the rafter axes at the caller's stock cutoffs.

Write w for the transverse coordinate, q for height in the rafter
section, and t for the stock-axis coordinate from the bearing
reference. On beam B, X = S+w and Y = −60 + (2t−q)/√5. Its head
matches the hip side plane X−Y = 45√2. For the chosen face clearance
g measured normal to that plane, stop the rafter at

```text
t = (√5/2)(S + w + 60 − (45+g)√2) + q/2.
```

For beam A use Y−X in place of X−Y. Thus the head advances by
`45√5/2` along the axis going across the 45 mm rafter and by
`55/2` going from the underside to the top. The first ratio is the
book's GI/IJ in Fig. (d). Validate the cut by comparing all four
head vertices to the hip side plane. The open face takes a Tight
clearance. The parameter must be at least 0.2 mm and test cases
allow additional margin for the geometry check.

## Verification

Check the default and a deeper hip with a changed backing and roof
layout drop. Verify every construction sketch, tessellate each body
with VerifyAll, and measure all fifteen pairwise gaps. Confirm that the
hip and rafters retain their stated pitches, that the named containers
hold all bodies, and that a stock cutoff before a rafter head fails
validation.
