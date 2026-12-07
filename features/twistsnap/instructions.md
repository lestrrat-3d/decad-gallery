# Twist-snap construction contract

Twist-snap joins two caller-owned parts. Two opposed lugs carry axial load under rigid keepers. A separate spring
and cam resist reverse rotation. The locked position leaves the spring unloaded.

## Inputs and host stock

Dimensions below are in millimeters at scale 1. Angles are in degrees. Multiply all dimensions by `Scale`.
`Scale` is 1 to 1.25, inclusive, and defaults to 1. `SnapInterference` is 0.25 to 0.40 mm before scaling and
defaults to 0.35 mm. Reject non-finite or out-of-range parameters.

The input frame locates the receiver face at Z = 0. Its U, V and N directions are the joint's X, Y and Z.
Looking at that face from +Z, align the rotor lugs with ±X and turn counterclockwise to lock. The receiver
host provides a solid disk of stock of radius 26 from Z = −4 to 0. The rotor host provides a solid disk of
stock of radius 13 from Z = 11 to 12. The remaining receiver stock lies below Z = 0. The remaining rotor stock
lies above Z = 11 and clears the receiver throughout assembly. Host shape outside those regions is up to the
caller. The demo uses chamfered round blanks of radius 27 and 14, respectively, each 4 mm thick.

## Pilot and retaining lugs

- Cut a blind circular pilot seat in the receiver. The wall is at radius 9.5 down to Z = −2.5. A 0.5 mm
  mouth chamfer opens toward Z = 0. A 0.5 mm floor round opens into the seat.
- Add the rotor pilot and neck on the axis. The pilot has radius 9, with its chamfered tip at Z = −2.
  It meets the underside of the neck at Z = 0.5 with a 0.5 mm root chamfer. The radius 12 neck runs to Z = 11.5.
- At Z = 0.5 to 3.5 the radius 12.5 flange extends in plan to form the two lugs. Each lug has straight sides at Y = ±3 and
  a semicircular end of radius 3 about (±17, 0). A radius 1.5 plan fillet joins each side to the neck's
  flange. A 45° ramp joins the flange to the neck between Z = 3.5 and 4.
- At each of ±Y add a rigid keeper to the receiver. The +Y keeper spans X = −5 to 7.5. The wall stands
  outside Y = 20.5 and the capture shelf runs inward to Y = 13. The shelf spans Z = 4 to 7. Its
  underside meets the wall with a 0.375 mm 45° chamfer. Mirror the layout by a half-turn, so both lugs
  travel through an open entry and go beneath a shelf as the assembly turns.
- Add stop walls on the trailing sides of both entries and beyond both capture shelves. At +X the entry
  stop has its working face at Y = −3.5 for X from 14 to 22. At +Y the lock stop has its working face
  at X = −3.5 for Y from 14 to 20. Each stop rises to Z = 3.5, and its working face meets the receiver
  with a 0.375 mm 45° root chamfer. Repeat the stops by a half-turn. Both chamfers stay 0.375 mm so the
  lug corners keep more than the 0.35 mm fit from them across the 0.5 mm axial and radial play.

## Detent

The rotor carries one straight cantilever in the X′Y′ plane at Z = 8 to 11.5. In that plane +Y′ points 60°
from +X and +X′ points 30° clockwise from +X. The beam runs from its mounting arm toward X′ = −3. Its
straight section lies between Y′ = 21 and 22.6. The pad ramps in from (−3, 21) to (−1, 19), crosses
to (1, 19) and ramps back to (3, 21). Draw the mounting arm in the same outline. The straight inner
edge runs to (17, 21), down to (17, 11), across to (4, 11), down to (4, −11) inside the neck, out to
(22, 3) and up to (22, 22.6), then closes at (−3, 22.6). Round the two inside corners at X′ = 17 with
radii 0.8 and 1.75. The arm's root edges meet the neck and the rotor stock at less than 40°, so the
mounting arm leaves no sharp inside corner where it joins the rotor.

The receiver cam is round with radius 2.5 and rises to Z = 10.5. Its centre lies at polar angle 138°
and at radius `19 - 2.5 + SnapInterference`. Its foot flares into the receiver with a root round of
radius 2. The cam runs over the inner face of the spring pad. The remainder of the beam clears it.
The spring has space to move outward and return after the pad passes the cam.

## Motion and fit

1. At 0°, push straight in from +Z with the lugs in the open entries. At the nominal insertion depth the
   neck face sits 0.5 mm above the receiver and the pilot tip sits 0.5 mm above the floor. The pilot guides the turn.
2. Turn to 90° at that depth. Each lug advances below a shelf with 0.5 mm axial clearance. The lugs and shelves
   block withdrawal after that axial play. The stops limit the nominal 0° and 90° positions to a few degrees of
   overtravel so the assembled parts have clearance at both poses.
3. The spring flexes outward as the pad reaches the cam near 78°. The pad clears the cam by 90°. Reverse torque
   drives the pad back across the same cam, then the rotor pulls straight out at 0°.

Use a Regular fit (0.35 mm minimum) at the nominal entry and seated poses. The stop faces and shelf undersides
make working contact at the ends of their play. The pad and cam intentionally interfere during snap travel.
The pilot locates the axis in the analytical movement checks. Applied load and surface finish affect friction
and the effort needed to lock and release.

## Printing and strain

Print both parts with the joint axis normal to the bed and their blank back faces on the bed. Use removable
supports under the receiver shelves and the overhanging regions of the rotor. Remove all support from the
spring and the lug paths. Print the spring with continuous perimeter lines along its length.

Use PETG or another material and check that a sample made with the chosen settings can sustain at least
1% reversible strain along the printed lines. The straight beam estimate is
`3 * thickness * deflection / (2 * length²)`, from the root curvature of a
cantilever under a tip load. With a 13.2 mm minimum lever arm, a 1.6 mm blade and 0.65 mm outward travel
(maximum nominal interference plus 0.25 mm for print variation), the root strain estimate is about 0.90%.
Scaling all three dimensions leaves this estimate unchanged. A printed coupon or demo is needed to measure
release torque and fatigue life.

## Retained sharp corners

The flat stop faces and shelf edges are engagement surfaces. The matching lug shoulders and the pilot
and socket faces locate the assembly. Round stressed roots within their working clearance envelopes.
