# Bear trap toy
**Build status:** Not built yet.

![The trap set: two toothed jaws lying open on a base, a closed loop under each end hinged between two round-topped lugs, the round pan between the jaws and the dog reaching over the +Y jaw from the arm](images/hero.png)

A desk toy bear trap. Two toothed jaws turn on plain printed rods in four posts. Two flat closed loops lie under both
jaws, one at each end, and each turns on a plain printed rod between two lugs. The -X loop is the +X loop turned a
half turn about Z, as in the owner's design. Each rod prints as two half-rounds, and press-fit sockets in the base at
both its ends hold the halves together. A small torsion spring in a pocket under each loop's tongue pushes the loop
up; as it rises, the edge of its window pushes both jaws shut until their teeth meet. The springs, their
pockets and the base's leg grooves and recesses follow the owner's original design. The owner's pan, dog and arm make the
trigger: the dog holds the +Y jaw down and the pan holds the dog, until a press on the pan lets the dog go.
Nobody has physically built or tested this model.

![The trap sprung: both loops stand up round the closed jaws, the pan tipped on its stop](images/sprung.png)

![The +X hinge end: the loop's barrel between the base's two lugs, the plate open under it](images/hinge.png)

![The trap seen from the -Y side with the jaws open](images/side.png)

![The trigger set, seen from the -X side: the pan with its carrier on the axle between two collar rings, the dog under the rim and the arm](images/trigger.png)

![The trap from below: the arm in its slot and the leaf spring cut free in the plate](images/underside.png)

![Exploded trap: base, both jaws, both loops, their springs, the two jaw rods, the two loop rods, the pan, its axle and collar rings, the arm and the dog](images/exploded.png)

| Part | Quantity | View |
| --- | ---: | --- |
| Printed base | 1 | ![Base](images/base.png) |
| Printed jaw | 2 | ![Jaw](images/jaw.png) |
| Printed loop | 2 | ![Loop](images/loop.png) |
| Purchased torsion spring, 0.8 mm music wire, 7.5 mm outside diameter, 10 turns, left-hand | 2 | ![Spring](images/spring.png) |
| Printed jaw rod, printed as two half-rounds | 2 | ![Jaw rod](images/jaw-pin.png) |
| Printed loop rod, printed as two half-rounds | 2 | ![Loop rod](images/loop-pin.png) |
| Printed pan with its carrier | 1 | ![Pan](images/pan.png) |
| Printed pan axle, printed as two half-rounds | 1 | ![Pan axle](images/pan-axle.png) |
| Printed collar ring, -X (6 mm bore) and +X (7 mm bore) | 2 | ![Collar rings](images/collars.png) |
| Printed arm | 1 | ![Arm](images/arm.png) |
| Printed dog | 1 | ![Dog](images/dog.png) |

## Closing

The loop follows the owner's loop with its window widened: the window's long inner faces stand at |Y| = 17, so its
side walls are 3.5 mm. The top edge of the window carries a 0.5 mm chamfer, and that edge pushes the jaws. With the
loop turned by an angle, each jaw stands at the lift (degrees up from lying flat) where the edge just touches it.
`JawLift` finds that lift by cutting the jaw and the frame edge at sections across X along the window.

| Loop (°) | -Y jaw lift (°) | +Y jaw lift (°) |
| ---: | ---: | ---: |
| 1.20 (open) | 0.66 | 0.00 |
| 1.97 (set) | 3.58 | 2.46 |
| 5 | 15.74 | 12.62 |
| 10 | 37.29 | 30.91 |
| 15 | 56.70 | 49.21 |
| 20 | 67.35 | 62.35 |
| 25 | 72.30 | 69.32 |
| 30 | 74.95 | 73.06 |
| 31.46 (sprung) | 75.50 | 73.82 |

The table gives the +X loop's law. The -X loop is the +X loop turned a half turn about Z, and so is the jaw pair, so
the -X loop lifts the +Y jaw as the +X loop lifts the -Y jaw, and the other way round. Each jaw stands at the higher
of its two lifts.

The trap opens with the +X loop at 1.20°, where its frame first meets the +Y jaw lying flat. Set, the dog holds the
+Y jaw at 2.46°, and both loops rest on it: the +X loop at 1.97°, which lifts the -Y jaw to 3.58°, and the -X loop at
1.68°. Sprung, both loops stand at 31.46°, where each lifts the jaw across from its own hinge to 75.50°, so the two
lifts add up to 151° and the teeth meet.

`ContactPair` checks the law on the real loop and jaw bodies at both set angles, 1.68° and 1.97°, at 3°, 6°, 10°,
15°, 20°, 25° and 30°, and sprung at 31.46°.
At each angle each jaw at the law's lift lies within Decad's 0.14 mm contact band of the frame. Turned 0.5° further
shut it is proven clear, and turned 2° further open it is proven to overlap the frame. So a jaw that lags the loop by
2° is pushed by the frame.

`Document.Verify` proves every pair of bodies apart, set and sprung, except the jaws against the frames, each spring's
legs against its pocket roof and groove floor, the pan's nose on the base and the arm on its slot's roof. Set, the
rim also rests on the dog and the +Y jaw's tooth on the dog's underside. Sprung, the two jaws' teeth meet and the dog
rests on the pan's axle.

## Spring

Each spring is the owner's: one small bought torsion spring in the pocket under each loop's tongue. The owner's file
holds the pocket and the base's leg grooves but not the spring, so the spring is sized from them. The pocket is
20 mm long (X 91.29 to the hinge bore), 10.3 mm wide and 5 mm deep above the loop's underside. Each leg groove is 1 mm
wide and 2 mm deep. The wire is 0.8 mm music wire, which fits a groove. The coil is 7.5 mm across, so with the loop
set its legs bear on the groove floor and the pocket roof with 0.05 mm left. It has 10 body turns, which fill the
pocket's width, and is built by the gallery [torsion spring](../torsionspring/) model.

The +X coil lies along Y across its pocket, its axis at X 103 and Z 11.84 with the loop set. Its lower leg, 10.4 mm
long, leaves the -Y end of the coil at its bottom and lies in the -Y groove. Its upper leg, 9 mm long, leaves the +Y
end at its top and presses up under the pocket roof. Both legs point at the jaws. The torsion spring model runs each
leg on along the coil's helix, so its lower leg would climb 0.4 mm across Y and leave the 1 mm groove. A bought
spring's legs are bent square to its axis, so the coil is tilted by its helix angle and the lower leg lies straight
in the groove. As the loop rises, the lower leg's tip slides along the groove floor between X 91.84 and 95.11 and
stays inside the groove. The owner's base has a second groove at +Y; this model leaves it empty at the +X end,
because the file does not show whether it held a second leg. The -X spring, turned a half turn about Z with its loop,
lays its lower leg in the -X end's +Y groove.

Setting the trap winds the +X spring 216.0° and the -X spring 216.6° from their free shape, and closing lets each
unwind to 148.3°. The load winds
the coil tighter, not open. Shigley's rate, E d⁴ / (10.8 D Na) per turn with E = 200 GPa and the legs' share of the active turns,
gives 0.291 Nmm per degree. The loop's torque about its pin is the spring's torque times the legs' spread per degree
of loop, about 1.9.

| Loop (°) | Spring torque (Nmm) | Loop torque (Nmm) | Lifting load, solid PLA (Nmm) | Inner fibre stress (MPa) |
| ---: | ---: | ---: | ---: | ---: |
| 1.68 (-X loop set) | 63.0 | 120.8 | 99.4 | 1376 |
| 1.97 (+X loop set) | 62.9 | 120.8 | 100.4 | 1373 |
| 5.57 | 60.8 | 120.7 | 106.5 | 1328 |
| 12.00 | 57.0 | 120.5 | 84.1 | 1244 |
| 20.10 | 51.8 | 120.7 | 22.6 | 1130 |
| 31.46 (sprung) | 43.2 | 130.0 | 6.1 | 943 |

The lifting load is what raising both jaws and the loop takes, printed solid in PLA (1.24 g/cm³), with friction left
out. One loop's torque alone beats it by 13% at its peak, at 5.6°, so either spring closes the trap by itself. With
both, the two loops' torque beats the load of both jaws and both loops by about 120%, taking the two loops at one
angle. `TestSpringCloses` checks both margins. A part printed with infill
weighs less. The inner fibre
stress uses Shigley's curvature factor for torsion springs and stays below the wire's static bending yield, 1781 MPa,
0.78 of its tensile strength (Shigley's Mechanical Engineering Design, 10th ed., table 10-4 and section 10-12).

## Trigger

The trigger is the owner's pan, dog and arm. The pan is the owner's: an R33.33 plate 2 mm thick with a rim. Under it
hangs a carrier, one printed part with the pan: two cheeks at |X| 2.5..5.5 with a hub about P, the pan's pivot along X
at (Y, Z) = (41.45, 20). The carrier turns on a stepped printed axle pressed into two ears of the base, at |X|
8.7..12.7. A printed collar ring on the axle between each cheek and its ear holds the carrier 0.2 mm off the ring and
clear of the ear, as [Arbor collars](../../docs/model-pipeline.md#arbor-collars) asks. A tab carries the plate 19.45
mm past its +Y edge under the ears. The owner's arm lies in a slot through the base's underside, rises outside the +Y
jaw and carries the dog's pivot at (Y, Z) = (95, 43.22) in a clip. The owner's dog reaches back over the +Y jaw, its
end cut back 7.6 mm to Y 31.8, the one change to it.

Set, the +Y jaw's tooth pushes up under the dog, and the rim's outer bottom corner rests on the dog's sloping top
face, 1 mm past the dog's end. P lies on that face's normal through the corner, so the jaw's push on the dog passes
through P and does not turn the pan. A detent holds the pan level. A nose under the -X cheek carries a 45° bump, and
the bump sits on a 45° ridge at the tip of a leaf spring cut free in the plate. The leaf is 1.2 mm thick, 10 mm high
and 25.4 mm long, and bends sideways in the plate.

Every point of the pan's top lies on the -Y side of P, so a press anywhere on it turns the pan -Y side down. The bump
passes the ridge's crest at 1.00° of tilt, and the rim's corner slides down the dog's face and leaves its end at
2.80°. The jaw then throws the dog up and the loop shuts the jaws. The nose's tip lands on its pocket's floor at 4.95°
and stops the pan, with the dog clear by 0.4 mm or more. The dog falls back past the stopped pan and comes to rest on
the pan's axle between the cheeks.

| Load | Value |
| --- | ---: |
| Leaf rate at the ridge (PLA, E = 3500 MPa) | 0.923 N/mm |
| Leaf bend for the bump to pass the crest | 0.7 mm |
| Push on the nose at the crest (45° flanks, friction 0.25) | 1.076 N |
| Leaf root stress at the crest | 6.84 MPa |
| Pan weight, solid PLA | 21.4 g |
| Press at the pan's centre past the detent | 0.909 N (93 g) |
| The same for a pan 50% heavier (32.0 g) | 0.825 N (84 g) |
| Friction where the rim rests on the dog, both springs (hand estimate) | 6.6 g |
| Press that fires it (hand estimate) | about 99 g |
| Press that fires a pan 50% heavier (hand estimate) | about 91 g |

The pan's own weight turns it about P with 6.95 Nmm; the detent's crest holds with 44.62 Nmm. A pan 50% heavier
turns it with 10.43 Nmm. Both loops push the +Y jaw up into the dog: the +X loop with 37.5 Nmm about the jaw's
axis and the -X loop with 31.9 Nmm, the jaws' and loops' weights left out. The dog takes that push and presses up
on the rim with 0.44 N. The rim's corner slides along the dog's face with friction 0.25, which adds 2.69 Nmm about P,
6.6 g at the pan's centre. These friction figures are a hand estimate: no test checks them.

`TestDogCatchesRim` proves the rim rests on the dog without sharing material and P lies on the face's normal.
Decad reads that pair within the pan's mesh bound, 0.037 mm, so the test brackets it: the dog turned 0.02° down
(0.02 mm at the corner) is proven clear. `TestTriggerSetContacts` proves the rim on the dog, the nose on the ridge
and the arm on its slot's roof touch without sharing material. `TestTriggerReleases` checks the snap, release and
stop tilts and that the rim's corner presses into the dog by under 0.05 mm before it lets go. `TestPanDetent` checks
the detent's share of the press for the pan and for one 50% heavier. `TestJawClearsTrigger` proves the +Y jaw, from
lying flat to closed, clears a stand-in for the tab and ears, and the axle, by 5 mm or more. `TestPanTravel` proves
the pan touches the base level and on its stop, and clears it by 0.05 mm or more 0.3° before the stop.
`TestPanClearsJaws` proves the pan clears both jaws set and, on its stop, through their rise. `TestDogSweep` checks
the dog against the stopped pan and the arm at six turns, from 55° up past the set pose to its rest on the axle.
`TestPanCollars` checks each collar ring's length, diameter and bore wall, that it stops on its cone and stands
0.2 mm off its cheek, and that it prints with no overhang; `TestPanFits` proves each ring rests on its ear.
`TestDogPrintsFlat` proves nothing on the dog stands below its bed face and none of its faces leans down more than
45° from vertical.

### Assembly and setting

Hold the 6 mm-bore ring against the -X ear's inner face and the 7 mm-bore ring against the +X ear's, with the
carrier's hub between them. Press the pan's axle, its two half-rounds held seam vertical and its thin end first, in
from the +X ear through the +X ring, the hub and the -X ring into the -X ear, until both its ends lie flush with the
ears' outer faces. Each ring then sits on its cone. The pan turns on the axle with 0.35 mm radial clearance, and the
rings hold its cheeks 0.2 mm off them. The -X ring's bore does not fit the axle's middle, so the rings cannot be
swapped.

Put the arm in from below, 6.4 mm +Y of its place: the rib on its X = 0 face rises through the entry notch at the
+Y end of the groove in the slot's wall. The notch opens to the base's underside, so it is reached at assembly with
the base turned over. Slide the arm 6.4 mm -Y. The rib then lies in the groove, whose floor holds the arm up against
the slot's roof. Slip the dog's axle into the arm's clip. Nothing holds the dog along X but the carrier's cheeks,
0.5 mm off it either side while it is set or fired. During the throw it can slide -X, and 2 mm of slide takes its axle
out of the clip.

To set the trap, push the jaws down flat, swing the dog down over the +Y jaw, and hold the pan level. Tuck the dog
under the rim so the rim's +Y edge rests on the dog's top, 1 mm past its end. Let the jaw rise against the dog.

## Printing and fit

Print the base on its flat bottom, the loops on their flat undersides and the jaws on their flat sides. The posts are the
owner's, 16 mm wide with R8 round tops about the jaw pivot. The posts have R1 edges running up both sides and over the
top, the lugs R1 outer edges running over R7.5 round tops, and every post and each lug's outer side an R2 root. The
plate's edges carry 0.5 mm chamfers.

The pins are plain round rods. Each prints as two half-rounds, split lengthwise on the plane through its axis and Z,
each half lying on its flat face with no support. The gallery builds each rod as one round body, as
[Split shafts](../../docs/model-pipeline.md#split-shafts) asks. Each end of a rod sits in a press-fit socket in the
base, 0.05 mm off the rod all round. The two sockets hold the halves together and hold the rod in. The jaws and the
loop turn on the rods with clearance, and nothing needs a rod to stay still.

| Rod | Diameter (mm) | Length (mm) | Open socket | Blind socket | Turns on it |
| --- | ---: | ---: | --- | --- | --- |
| Jaw rod (2) | 9 | 25.25 | Outer post, right through, 9.1 mm | Inner post, 9.1 mm, from its jaw side, 2 mm floor toward the middle | Both jaws, 0.5 mm radial clearance |
| Loop rod (2) | 8 | 37.75 | At +X the +Y lug, at -X the -Y lug, right through, 8.1 mm | The other lug, 8.1 mm, from its inner side, 2 mm floor at its outer face | Its loop, 0.35 mm radial clearance |

Hold a rod's two halves together with the seam between them vertical, and push it in from outside: a jaw rod through
the outer post and both jaw barrels, a loop rod through its open lug and its loop's barrel. The jaws and the loop push
on the rods mostly up and down, so with the seam vertical the two halves bend side by side and neither slides on the
other. Its inner end goes into the blind socket. Push the rod until its
outer end lies flush with the outer face of the post or lug. The blind socket's floor then lies 0.25 mm past the
rod's inner end and stops it there if it is pushed further. The press fit holds the rod from sliding back out. Only
friction holds it that way. A horizontal hole droops a little at its top as it prints, so a socket may come out too
tight for its rod. Then run a 9.1 mm (jaw socket) or 8.1 mm (loop socket) drill or reamer through it first.

Each blind socket's floor rim is rounded R0.5, and each rod's inner end carries a 0.5 mm chamfer that clears the
round and starts the rod into the sockets. Each socket leaves 2 mm of material behind its floor and 3.45 mm round its
hole at the post's R8 or the lug's R7.5 top. `TestPinFits` measures each rod's press fit and the jaws' and the loop's
clearance on the rods. `TestPinSockets` proves each rod reaches into both its sockets, 2 mm or more, and ends flush.
`TestPinStops` proves each rod meets its blind floor within 0.25 mm. `TestPinSplits` checks each rod's two halves
against Split shafts. `TestSocketFloorCorners` reads the base at each blind socket's axis height, where the floor round reads R0.5.
Sections above and below the axis cut that round obliquely and read it sharper. The instructions list it under
Retained sharp corners.

Lay each spring in its loop's pocket, upper leg against the roof, before putting in the loop rod. Its lower leg drops
into its groove as the loop comes down: the -Y groove at the +X end, the +Y groove at the -X end.

The plate is 10 mm thick, as the owner's, and 248 mm long so the posts' root rounds end on it. Between the lugs the
base is cut away within 18.042 mm of the hinge, where the spring swings, and open right through under the barrel.
The grooves leave R0.5 inside corners. The recess's rims are R1, not the owner's R0.5: they slope, and a print layer
crosses an R0.5 round on a sloping rim as a curve sharper than 0.5 mm.

Print the pan upside down on its top face, the arm on its X = 5 face, the dog on its bar's -X face, the collar rings
on a face and the pan's axle as two half-rounds. The arm's rib stands 1 mm off the arm's X = 0 face, which lies on top
as printed, so the rib prints on that face with no support. The pan's overhangs as printed lean at most 45° from
vertical, and the carrier's bore bridges 5.4 mm.

Each cheek meets the plate's underside along its two sides with an R0.5 round. The pan keeps these edges sharp:

- Each cheek's front corner on the plate, 3 mm long. Decad refuses one round over edges that meet at a corner, and
  the sides take their rounds first. The corner carries at most the nose's friction push, about 0.02 MPa.
- The last 0.24 to 0.63 mm of each cheek's sides, where they leave the plate's flat underside for the rim's round.
- Where each cheek's faces run into the rim's inside round. Decad rounds only straight prisms, sweeps, revolves and
  lofts, and these edges lie on the rim's round after the cheeks join the pan.

The ring-to-barrel grooves of each jaw keep four 135° inside turns at (X, Y, Z) = (±61, 0, 10) and (±67, 0, 10) mm in
the jaw's own coordinates. A 0.5 mm tangent fillet needs 1.207 mm setback on each face, but the ring land is
1.000 mm. The reference has gentler grooves.
