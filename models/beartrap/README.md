# Bear trap toy
**Build status:** Not built yet.

![The trap open: two toothed jaws lying open on a base, a closed loop under them and its barrel between two round-topped lugs](images/hero.png)

A desk toy bear trap. Two toothed jaws turn on plain printed rods in four posts. A flat closed loop lies under both
jaws and turns on a plain printed rod at the base's +X end. Each rod prints as two half-rounds, and press-fit sockets
in the base at both its ends hold the halves together. A small torsion spring in a pocket under the loop's tongue
pushes the loop up; as it rises, the edge of its window pushes both jaws shut until their teeth meet. The spring, its
pocket and the base's leg grooves and recess follow the owner's original design. The trigger that holds the trap set is not built yet.
Nobody has physically built or tested this model.

![The trap sprung: the loop stands up round the closed jaws](images/sprung.png)

![The hinge end: the loop's barrel between the base's two lugs, the plate open under it](images/hinge.png)

![The trap seen from the -Y side with the jaws open](images/side.png)

![Exploded trap: base, both jaws, loop, the spring, the two jaw rods and the loop rod](images/exploded.png)

| Part | Quantity | View |
| --- | ---: | --- |
| Printed base | 1 | ![Base](images/base.png) |
| Printed jaw | 2 | ![Jaw](images/jaw.png) |
| Printed loop | 1 | ![Loop](images/loop.png) |
| Purchased torsion spring, 0.8 mm music wire, 7.5 mm outside diameter, 10 turns, left-hand | 1 | ![Spring](images/spring.png) |
| Printed jaw rod, printed as two half-rounds | 2 | ![Jaw rod](images/jaw-pin.png) |
| Printed loop rod, printed as two half-rounds | 1 | ![Loop rod](images/loop-pin.png) |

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

`Document.Verify` proves every pair of bodies apart, set and sprung, except the jaws against the frame, the spring's
legs against the pocket roof and the groove floor and, sprung, the two jaws' teeth.

## Spring

The spring is the owner's: one small bought torsion spring in the pocket under the loop's tongue. The owner's file
holds the pocket and the base's leg grooves but not the spring, so the spring is sized from them. The pocket is
20 mm long (X 91.29 to the hinge bore), 10.3 mm wide and 5 mm deep above the loop's underside. Each leg groove is 1 mm
wide and 2 mm deep. The wire is 0.8 mm music wire, which fits a groove. The coil is 7.5 mm across, so with the loop
set its legs bear on the groove floor and the pocket roof with 0.05 mm left. It has 10 body turns, which fill the
pocket's width, and is built by the gallery [torsion spring](../torsionspring/) model.

The coil lies along Y across the pocket, its axis at X 103 and Z 11.84 with the loop set. Its lower leg, 10.4 mm
long, leaves the -Y end of the coil at its bottom and lies in the -Y groove. Its upper leg, 9 mm long, leaves the +Y
end at its top and presses up under the pocket roof. Both legs point at the jaws. The torsion spring model runs each
leg on along the coil's helix, so its lower leg would climb 0.4 mm across Y and leave the 1 mm groove. A bought
spring's legs are bent square to its axis, so the coil is tilted by its helix angle and the lower leg lies straight
in the groove. As the loop rises, the lower leg's tip slides along the groove floor between X 91.84 and 95.11 and
stays inside the groove. The owner's base has a second
groove at +Y; this model leaves it empty, because the file does not show whether it held a second leg.

Setting the trap winds the spring 217.5° from its free shape, and closing lets it unwind to 141.6°. The load winds
the coil tighter, not open. Shigley's rate, E d⁴ / (10.8 D Na) per turn with E = 200 GPa and the legs' share of the active turns,
gives 0.291 Nmm per degree. The loop's torque about its pin is the spring's torque times the legs' spread per degree
of loop, about 1.9.

| Loop (°) | Spring torque (Nmm) | Loop torque (Nmm) | Lifting load, solid PLA (Nmm) | Inner fibre stress (MPa) |
| ---: | ---: | ---: | ---: | ---: |
| 1.20 (set) | 63.3 | 120.7 | 69.0 | 1382 |
| 5.57 | 60.8 | 120.7 | 106.5 | 1328 |
| 12.00 | 57.0 | 120.5 | 84.1 | 1244 |
| 20.10 | 51.8 | 120.7 | 22.6 | 1130 |
| 33.61 (sprung) | 41.2 | 136.9 | 5.6 | 900 |

The lifting load is what raising both jaws and the loop takes, printed solid in PLA (1.24 g/cm³), with friction left
out. The loop's torque beats it by 13% at its peak, at 5.6°; a part printed with infill weighs less. The inner fibre
stress uses Shigley's curvature factor for torsion springs and stays below the wire's static bending yield, 1781 MPa,
0.78 of its tensile strength (Shigley's Mechanical Engineering Design, 10th ed., table 10-4 and section 10-12).

## Printing and fit

Print the base on its flat bottom, the loop on its flat underside and the jaws on their flat sides. The posts are the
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
| Loop rod | 8 | 37.75 | +Y lug, right through, 8.1 mm | -Y lug, 8.1 mm, from its inner side, 2 mm floor at its outer face | The loop, 0.35 mm radial clearance |

Hold a rod's two halves together with the seam between them vertical, and push it in from outside: a jaw rod through
the outer post and both jaw barrels, the loop rod through the +Y lug and the loop's barrel. The jaws and the loop push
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

Lay the spring in the loop's pocket, upper leg against the roof, before putting in the loop rod. Its lower leg drops into
the -Y groove as the loop comes down.

The plate is 10 mm thick, as the owner's, and 248 mm long so the posts' root rounds end on it. Between the lugs the
base is cut away within 18.042 mm of the hinge, where the spring swings, and open right through under the barrel.
The grooves leave R0.5 inside corners. The recess's rims are R1, not the owner's R0.5: they slope, and a print layer
crosses an R0.5 round on a sloping rim as a curve sharper than 0.5 mm.

The ring-to-barrel grooves of each jaw keep four 135° inside turns at (X, Y, Z) = (±61, 0, 10) and (±67, 0, 10) mm in
the jaw's own coordinates. A 0.5 mm tangent fillet needs 1.207 mm setback on each face, but the ring land is
1.000 mm. The reference has gentler grooves.
