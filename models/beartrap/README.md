# Bear trap toy
**Build status:** Not built yet.

![The trap open: two toothed jaws lying open on a base, a closed loop under them and its barrel between two round-topped lugs](images/hero.png)

A desk toy bear trap. Two toothed jaws turn on printed pins in four posts. A flat closed loop lies under both jaws and
turns on a printed pin at the base's +X end. The pins are the owner's keyed pins, which cannot turn. A small torsion
spring in a pocket under the loop's tongue pushes the loop up; as it rises, the edge of its window pushes both jaws shut until their teeth meet. The spring, its pocket and the
base's leg grooves and recess follow the owner's original design. The trigger that holds the trap set is not built yet.
Nobody has physically built or tested this model.

![The trap sprung: the loop stands up round the closed jaws](images/sprung.png)

![The hinge end: the loop's barrel between the base's two lugs, the plate open under it](images/hinge.png)

![The trap seen from the -Y side with the jaws open](images/side.png)

![Exploded trap: base, both jaws, loop, the spring, two jaw pins with their keys and the loop pin](images/exploded.png)

| Part | Quantity | View |
| --- | ---: | --- |
| Printed base | 1 | ![Base](images/base.png) |
| Printed jaw | 2 | ![Jaw](images/jaw.png) |
| Printed loop | 1 | ![Loop](images/loop.png) |
| Purchased torsion spring, 0.8 mm music wire, 7.5 mm outside diameter, 10 turns, left-hand | 1 | ![Spring](images/spring.png) |
| Printed jaw pin | 2 | ![Jaw pin](images/jaw-pin.png) |
| Printed jaw key | 2 | ![Jaw key](images/jaw-key.png) |
| Printed loop pin | 1 | ![Loop pin](images/loop-pin.png) |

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

The pins are the owner's keyed pins and print lying on their flats with no support. Each jaw pin is 9 mm across with
a flat on one side, a foot under its inner end and a slot across its outer end. Push it in from the trap's middle,
outer end first, through the inner post, both jaw barrels and the outer post. The foot follows it into the inner
post's keyway and stops at the keyway's blind end, so the pin cannot slide outward. Then press a jaw key into the outer
post's keyway and on into the pin's slot until it lies flush with the post's outer face. Hold the pin out against its
stop meanwhile, or the key drags it toward the middle. The key stops the pin turning, and its press fit holds the pin from sliding
back toward the middle. Only friction holds it that way. The posts' bores are 10 mm across, so the pin and the jaws
turn with 0.5 mm radial clearance. The foot keeps 0.25 mm or more to its keyway, and the key presses in with 0.05 mm
on its sides. The -X pin and key are the +X ones turned a half turn.

The loop pin is 8 mm across with a flat. A head plate on its -Y end lies against the -Y lug, and a key under the pin
presses into that lug's blind keyway with 0.05 mm on its sides. The head plate and the keyway's end stop the pin
sliding toward +Y, and the key's press fit holds it the other way by friction. The lugs' bores are 9 mm across, and the
loop turns on the pin with 0.35 mm radial clearance. `TestPinFits` measures every pin, key and keyway gap, and
`TestPinStops` proves each pin meets its stop within 0.25 mm.

These pin details differ from the owner's, so that the pins print on their flats with no support:

- The jaw pin's flat lies 3 mm off its axis, not 4 mm, and the foot's +Y side lies in the flat's plane instead of
  sloping like a dovetail. On the owner's flat the foot would stand 1 mm off the bed.
- The jaw pin's slot has a roof that climbs at 45 degrees from the key's -Y side, not the owner's dovetail, so the
  key's -Y side above its waist climbs at 45 degrees too. The key stops 2.5 mm above its waist, not 5 mm.
- The owner's loop pin head plate reaches 4 mm past the flat and its key 0.5 mm. Here both stop at the flat's plane,
  and the key's -X side lies in that plane instead of sloping.
- The owner's head plate reaches the base's bottom. This one stops 3.6 mm above the plate, clear of the lug's root
  round, because this base is one wide plate.
- The owner's loop key sits on the plate with no gap on its sides. This one keeps the 0.05 mm press-fit clearance and
  stops 0.25 mm above its keyway's floor.
- The inner posts' keyways end blind 0.25 mm past the feet, so the jaw pins stop going outward.
- Each blind keyway's end corners are rounded R1, and the feet and keys carry 1 mm bevels on their matching end
  edges, so they print on the pins' flats.

Lay the spring in the loop's pocket, upper leg against the roof, before pinning the loop. Its lower leg drops into
the -Y groove as the loop comes down.

The plate is 10 mm thick, as the owner's, and 248 mm long so the posts' root rounds end on it. Between the lugs the
base is cut away within 18.042 mm of the hinge, where the spring swings, and open right through under the barrel.
The grooves leave R0.5 inside corners. The recess's rims are R1, not the owner's R0.5: they slope, and a print layer
crosses an R0.5 round on a sloping rim as a curve sharper than 0.5 mm.

The ring-to-barrel grooves of each jaw keep four 135° inside turns at (X, Y, Z) = (±61, 0, 10) and (±67, 0, 10) mm in
the jaw's own coordinates. A 0.5 mm tangent fillet needs 1.207 mm setback on each face, but the ring land is
1.000 mm. The reference has gentler grooves.
