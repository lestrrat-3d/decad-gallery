# Bear trap toy
**Build status:** Not built yet.

![The trap set: two toothed jaws lying open on a base, a closed loop under them, two springs on the loop's pin, and the pan, dog and arm of the trigger at the +Y side](images/hero.png)

A desk toy bear trap. Two toothed jaws turn on steel pins in four posts. A flat closed loop lies under both jaws and
turns on a steel pin at the base's +X end. Two torsion springs on that pin push the loop up; as it rises, the edge of
its window pushes both jaws shut until their teeth meet. A trigger holds the trap set: a dog lies across the +Y jaw,
and the lip of a pan lever holds the dog's tip down. Pressing the pan frees the dog. Nobody has physically built or
tested this model.

![The trap sprung: the loop stands up round the closed jaws](images/sprung.png)

![The hinge end: the loop's barrel between the two springs and their hubs, held by the base's lugs](images/hinge.png)

![The trap seen from the -Y side with the jaws open](images/side.png)

![The trigger set: the dog across the +Y jaw, its tip under the lip of the pan lever between the base's cheeks](images/trigger.png)

![Exploded trap: base, both jaws, loop, two springs, two hubs, two jaw pins, the loop pin, the pan lever and disc, the dog, its arm, five bolts and five nuts](images/exploded.png)

| Part | Quantity | View |
| --- | ---: | --- |
| Printed base | 1 | ![Base](images/base.png) |
| Printed jaw | 2 | ![Jaw](images/jaw.png) |
| Printed loop | 1 | ![Loop](images/loop.png) |
| Printed spring hub | 2 | ![Hub](images/hub.png) |
| Purchased torsion spring, 1.5 mm music wire, one left-hand and one right-hand | 2 | ![Spring](images/spring.png) |
| Purchased steel pin, 9 x 27.5 mm | 2 | ![Jaw pin](images/jaw-pin.png) |
| Purchased steel pin, 8 x 55 mm | 1 | ![Loop pin](images/loop-pin.png) |
| Printed pan lever | 1 | ![Pan lever](images/lever.png) |
| Printed pan disc | 1 | ![Pan disc](images/disc.png) |
| Printed dog | 1 | ![Dog](images/dog.png) |
| Printed dog arm | 1 | ![Dog arm](images/arm.png) |
| M2 socket head bolt: 16 mm (pan pivot), 10 mm (dog pivot), 3 × 6 mm (disc, arm foot) | 5 | ![The M2 × 16 pan pivot bolt](images/bolts.png) |
| M2 hex nut | 5 | ![An M2 hex nut](images/nuts.png) |

## Closing

The loop follows the owner's loop with its window widened: the window's long inner faces stand at |Y| = 17, so its
side walls are 3.5 mm. The top edge of the window carries a 0.5 mm chamfer, and that edge pushes the jaws. With the
loop turned by an angle, each jaw stands at the lift (degrees up from lying flat) where the edge just touches it.
`JawLift` finds that lift by cutting the jaw and the frame edge at sections across X along the window.

| Loop (°) | -Y jaw lift (°) | +Y jaw lift (°) |
| ---: | ---: | ---: |
| 1.20 (open) | 0.66 | 0.00 |
| 5 | 15.74 | 12.62 |
| 10 | 37.29 | 30.91 |
| 15 | 56.70 | 49.21 |
| 20 | 67.35 | 62.35 |
| 25 | 72.30 | 69.32 |
| 30 | 74.95 | 73.06 |
| 33.61 (sprung) | 76.23 | 74.77 |

The trap opens with the loop at 1.20°, where the frame first meets the +Y jaw lying flat. The trigger holds the trap
set in this pose. The -Y jaw meets the frame at 1.05°, so it rests on the frame 0.66° up. The teeth meet at 33.61°, where the two lifts add up to 151°.

`ContactPair` checks the law on the real loop and jaw bodies at loop 1.7°, 3°, 6°, 10°, 15°, 20°, 25°, 30° and 33°.
At each angle each jaw at the law's lift lies within Decad's 0.14 mm contact band of the frame. Turned 0.5° further
shut it is proven clear, and turned 2° further open it is proven to overlap the frame. So a jaw that lags the loop by
2° is pushed by the frame.

`Document.Verify` proves every pair of bodies apart, set and sprung, except the pairs that bear on each other. These
are the jaws and the springs' inner legs on the frame, the pan lever on the base and the disc on the lever, the arm's
foot in its slot, and each bolt head on its pocket floor. Set, they also include the dog on the +Y jaw and the lip on
the dog. Sprung, they include the two jaws' teeth.

## Trigger

The trigger works like a real trap's pan and dog. The dog is a 4 mm bar that turns on an M2 bolt in the fork of an
arm at Y = 92. Set, it lies across the +Y jaw: its nose bears on the jaw's rim at Y = 72 and its tip reaches the pan
lever at Y = 30.75. The loop's springs push the +Y jaw up, so the jaw pushes the dog's nose up. The lever's lip holds
the dog's tip down.

The pan is a printed disc, R30 about the trap's middle, bolted to the top of a lever. The lever turns on an M2 bolt
through the base's cheeks at Y = 35, Z = 18. Its +Y face rests on the stop wall between the cheeks. A printed leaf at
its foot reaches 1.17 mm into the plate and so presses the lever onto the stop with about 11.5 Nmm.

The underside of the lip is the tangent, at the dog's tip corner, to the circle about the lever's pivot. So the dog
pushes the lip straight at the pivot and gives the pan no torque. Pressing the disc turns the lever, and the lip
slides off the dog's tip after about 4.8°. The dog is then free. The jaw throws it up, and the loop shuts the jaws.

The leaf is the lever's only spring, and it has no adjusting screw. The leaf is 25 mm long, 1.0 mm thick and 8 mm
wide. With PLA at E = 3500 MPa it gives 0.45 N/mm, so the torque grows from 11.5 Nmm set to about 30 Nmm at release,
and the leaf's root reaches about 25 MPa. A weight at the disc's middle, 35 mm from the pivot, starts the pan at about
34 g and fires it at about 86 g. At the disc's far rim, 65 mm from the pivot, about 47 g fires it. These numbers
leave out friction at the lip and the pivot, and the pan's own weight. Printed solid, the disc and lever weigh about
14 g and add about 3.7 Nmm toward firing, so the leaf still holds the pan on its stop, and about 76 g at the disc's
middle fires it. A sparser infill puts the firing weight between those two figures.

The tests prove these points with `ContactPair` on the real bodies:

- The dog's nose touches the +Y jaw when set, stands clear half a degree up, and overlaps it half a degree down.
- The lip touches the dog's tip when set. With the pan turned 0°, 2° or 4°, the dog cannot rise half a degree. With
  the pan turned 5.5°, the dog is clear at 0°, 0.5° and 5° up.
- The lever without its leaf touches the stop when set and stands clear of the base with the pan pressed 3° and
  5.5°. The leaf alone overlaps the plate when lifted 1.12 mm and is clear when lifted 1.22 mm.
- With the pan pressed 5.5°, the dog thrown up 1°, 15°, 45°, 90° and 120° is clear of the lever, the disc, the arm
  and the base.
- Each bolt has a standard length, its head is flush with the face its pocket opens to, its tip ends inside the far
  face, and its nut sits inside its cavity.

## Spring

Each coil is 1.5 mm music wire, 19.5 mm outside diameter, with 6 body turns, built by the gallery
[torsion spring](../torsionspring/) model. The +Y coil is left-hand and the -Y coil right-hand. Each sits on a printed
hub, 14.8 mm across, on the loop pin between the loop's barrel and a lug. The inner leg, 24 mm long, leaves the coil
at its bottom and passes 0.05 mm under the frame's chamfered bottom edge at |Y| = 11, so it lifts the loop. The outer
leg runs down to a 1.9 mm seat bored into the plate, its tip 2.5 mm above the plate's underside.

Setting the trap opens (unwinds) each coil. With Shigley's rate, E d⁴ / (10.8 D N), and the legs' share of the
active turns, each coil gives 2.39 Nmm per degree. The model sets 380 Nmm from both coils, so each coil is opened
79.7° from its free shape when set. It still gives 225 Nmm when the teeth meet. The coils are loaded in the unwinding direction,
where winding stresses do not help. The inner fiber reaches 611 MPa (curvature factor 1.066), 29% of the wire's
2085 MPa tensile strength. No cited allowable for unwinding loads has been checked.

## Printing and fit

Print the base on its flat bottom, the loop on its flat underside, the hubs standing on an end and the jaws on their
flat sides. Print the pan lever, the dog and the arm on their flat sides, and the disc on its flat underside. The posts and lugs have R1 vertical edges and R2 roots; the posts' top rims and the plate's edges carry
0.5 mm chamfers. Press the jaw pins through the outer post, both jaw barrels and the inner post: the post bores leave
0.05 mm and the jaw bores 0.5 mm radial clearance. Press the loop pin through one lug, a hub inside its coil, the
loop's barrel, the other hub and coil, and the other lug. The loop and hubs turn on it with 0.35 mm radial clearance,
and 0.5 mm separates each hub from the barrel and from its lug.

The plate is 248 mm long so the lugs' root rounds end on it.

The arm's foot slides into a slot under the base's +Y tab with 0.35 mm on each side. Two M2 × 6 bolts rise through
the foot into nuts in hex pockets that open on the tops of two bosses on the plate. The pan pivot bolt's head sits in
a pocket in the +X cheek and its nut in a hex pocket in the -X cheek. The dog pivot bolt runs through the arm's fork
the same way. The disc bolt's head sits in a pocket in the disc's top, and its nut in a hex pocket that opens on the
underside of the lever's seat.

Tighten every M2 bolt snug, not tight. The floors under the disc bolt's head, under both foot bolts' heads and
between the dog pivot's nut and the fork slot are 1 mm thick, and a hard pull on the bolt can crack them.

The ring-to-barrel grooves of each jaw keep four 135° inside turns at (X, Y, Z) = (±61, 0, 10) and (±67, 0, 10) mm in
the jaw's own coordinates. A 0.5 mm tangent fillet needs 1.207 mm setback on each face, but the ring land is
1.000 mm. The reference has gentler grooves.

The 12 corners of the two foot nut pockets in the base stay sharp, as each matches the nut's own corners.
