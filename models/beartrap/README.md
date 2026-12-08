# Bear trap toy
**Build status:** Not built yet.

![The trap open: two toothed jaws lying open on a base, a closed loop under them and two springs on the loop's pin](images/hero.png)

A desk toy bear trap. Two toothed jaws turn on steel pins in four posts. A flat closed loop lies under both jaws and
turns on a steel pin at the base's +X end. Two torsion springs on that pin push the loop up; as it rises, the edge of
its window pushes both jaws shut until their teeth meet. The trigger that holds the trap set is not built yet.
Nobody has physically built or tested this model.

![The trap sprung: the loop stands up round the closed jaws](images/sprung.png)

![The hinge end: the loop's barrel between the two springs and their hubs, held by the base's lugs](images/hinge.png)

![The trap seen from the -Y side with the jaws open](images/side.png)

![Exploded trap: base, both jaws, loop, two springs, two hubs, two jaw pins and the loop pin](images/exploded.png)

| Part | Quantity | View |
| --- | ---: | --- |
| Printed base | 1 | ![Base](images/base.png) |
| Printed jaw | 2 | ![Jaw](images/jaw.png) |
| Printed loop | 1 | ![Loop](images/loop.png) |
| Printed spring hub | 2 | ![Hub](images/hub.png) |
| Purchased torsion spring, 1.5 mm music wire, one left-hand and one right-hand | 2 | ![Spring](images/spring.png) |
| Purchased steel pin, 9 x 27.5 mm | 2 | ![Jaw pin](images/jaw-pin.png) |
| Purchased steel pin, 8 x 55 mm | 1 | ![Loop pin](images/loop-pin.png) |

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

The trap opens with the loop at 1.20°, where the frame first meets the +Y jaw lying flat. The trigger PR will
hold the trap set in this pose. The -Y jaw meets the
frame at 1.05°, so it rests on the frame 0.66° up. The teeth meet at 33.61°, where the two lifts add up to 151°.

`ContactPair` checks the law on the real loop and jaw bodies at loop 1.7°, 3°, 6°, 10°, 15°, 20°, 25°, 30° and 33°.
At each angle each jaw at the law's lift lies within Decad's 0.14 mm contact band of the frame. Turned 0.5° further
shut it is proven clear, and turned 2° further open it is proven to overlap the frame. So a jaw that lags the loop by
2° is pushed by the frame.

`Document.Verify` proves every pair of bodies apart, set and sprung, except the jaws against the frame, the springs'
inner legs against the frame and, sprung, the two jaws' teeth.

## Spring

Each coil is 1.5 mm music wire, 19.5 mm outside diameter, with 6 body turns, built by the gallery
[torsion spring](../torsionspring/) model. The +Y coil is left-hand and the -Y coil right-hand. Each sits on a printed
hub, 14.8 mm across, on the loop pin between the loop's barrel and a lug. The inner leg, 24 mm long, leaves the coil
at its bottom and passes 0.05 mm under the frame's chamfered bottom edge at |Y| = 11, so it lifts the loop. The outer
leg runs down to a 1.9 mm seat bored into the plate, its tip 2.5 mm above the plate's underside.

Closing the trap winds each coil. With Shigley's rate, E d⁴ / (10.8 D N), and the legs' share of the active turns,
each coil gives 2.39 Nmm per degree. The model sets 380 Nmm from both coils, so each coil is opened 79.7° from its
free shape when set. It still gives 225 Nmm when the teeth meet. The coils are loaded in the unwinding direction,
where winding stresses do not help. The inner fiber reaches 611 MPa (curvature factor 1.066), 29% of the wire's
2085 MPa tensile strength. No cited allowable for unwinding loads has been checked.

## Printing and fit

Print the base on its flat bottom, the loop on its flat underside, the hubs standing on an end and the jaws on their
flat sides. The posts and lugs have R1 vertical edges and R2 roots; the posts' top rims and the plate's edges carry
0.5 mm chamfers. Press the jaw pins through the outer post, both jaw barrels and the inner post: the post bores leave
0.05 mm and the jaw bores 0.5 mm radial clearance. Press the loop pin through one lug, a hub inside its coil, the
loop's barrel, the other hub and coil, and the other lug. The loop and hubs turn on it with 0.35 mm radial clearance,
and 0.5 mm separates each hub from the barrel and from its lug.

The plate is 248 mm long so the lugs' root rounds end on it.

The ring-to-barrel grooves of each jaw keep four 135° inside turns at (X, Y, Z) = (±61, 0, 10) and (±67, 0, 10) mm in
the jaw's own coordinates. A 0.5 mm tangent fillet needs 1.207 mm setback on each face, but the ring land is
1.000 mm. The reference has gentler grooves.
