# Mechanical NAND gate

All dimensions are in millimeters and angles in degrees. X runs along the signal, Y across it, Z up from the plate's
top face. One module's frame has its centre line at y = 0, input A's lane at y = 13.05 and input B's at y = -13.05.

## Purpose

Build a NAND gate as a module that joins others without tools, a snap link that carries one gate's output to another
gate's input in both directions, and a press-again latch that joins any input the way a gate does. Nothing is bolted,
and no moving joint has hardware. Rubber bands are not modeled.

## Inputs

The parts have no parameters. A pose is the only input:

- `Gate`: the positions of one gate's parts, from `Solve(a, b)`, with each input between `Released` (0.4) and `Pressed`
  (9.0). A linked input follows the output that drives it, less the link's play.
- `Tree`: three gates and two links, from `SolveTree(Inputs)` and moved on by `Tree.Move`.
- `Latch`: the button's travel (0 to 21.1), the finger pin's place across the button, and the slider's travel (0 to
  9.4). `LatchCycle()` returns every step of press, let go, press, let go. `Rest(in)` returns one of the two rests.
- `Latched`: four latches, their links and a `Tree`, from `SolveLatched([4]bool)`.
- `Lane`: `WithA` or `WithB`, the input the output is in line with.

## Motion

- The bar's noses are 13.05 to either side of its bore, and they rest on the input sliders' ribs. The carrier moves by
  the mean of the two inputs.
- The carrier meets the lever's short pin after a mean input of 4.75 (`leverRest` 21.75). The lever's arms are 7.8 and
  23, so the 3.3 of carrier travel up to the output's 0 becomes about 9.7 at the long pin.
- The long pin stands in the output carriage's slot with 0.7 of play and drives it both ways. Forward, the carriage
  stops on the base after 9.4, and the return band holds it there through the lever. Back, it has no stop: it runs to
  about -2.5 with both inputs pressed, and to -3.7 (`overrun`) with every play gone. This spare travel makes up for the
  play in the links and for print errors.
- The link has 0.2 of play in each slider's window, either way.
- Nothing drives the carrier and the bar back through the dead travel. The return band pushes the carrier only until
  its face leaves the lever's pin at `leverRest`. Below that the carrier can stand anywhere the bar's noses allow, and
  the output is already forward. The poses put it against both ribs, or against the base's front walls when linked
  inputs have been pulled back past 0.
- The latch's crank carries a pin 12.5 from its post in the button's cam slot, and a window 8 from its post that
  moves the slider's pin. The slot drives the slider through its whole 9.4 while the button moves 12.6. From there the
  slot is straight, so the button moves and the crank does not.
- The finger's pin runs round a heart in the button's track. After a full press the button comes back to 13.2 and rests
  on the pin. After the next full press the pin leaves on the other side and the button comes out.
- The base stops the button on both presses, 0.15 past its travel. The track leaves the finger's pin 0.35 or more beyond
  that stop on both sides of the heart, and the cam slot leaves the crank's pin 0.5.

Representative cases: all 16 input states and every change of one input between them; every step of the latch's cycle;
the output on either lane.

## Parts

| Part | Main dimensions |
| --- | --- |
| Base | plate 72.6 × 51.8 × 4, lever post radius 3.2 on a seat 7.6 high |
| Input slider | 33.5 × 13 × 5, with a 3.65 rib |
| Bar | 3 thick, bore radius 3.57, noses of radius 3 |
| Carrier | 38.2 × 17.8 × 5, post radius 3.2, a fork round the lever's post, a groove 3.7 × 2.4 on the plate's rail |
| Lever | arm 8.2 × 3, 5.4 wide where a link passes, two driving pins of radius 2.4, a band pin of radius 2 |
| Output carriage | 35.4 × 15.5 × 5, alike on both faces, 1.9 of wall or more beside the link's windows |
| Key | 14.4 across, 2 thick, two arms of 1.22 or more inside its round outline |
| Foot pin | 2 thick, two arms of 1.2 |
| Band pin | shaft radius 2, head radius 3, shoulder radius 2.7, straight shaft 3.1 high, blade 5 × 1.8 and 4.95 deep |
| Link | 4.5 wide, 19.8 between the two hooks, tongues 2.3 thick |
| Latch base | plate 111.5 × 25.7 × 4, two posts of radius 2.6, side walls 1.4 thick |
| Latch slider | 42.3 × 10 × 5, pin of radius 2 |
| Crank, finger | 3 thick, bores of radius 2.95, pins of radius 2 |
| Button | 78.5 × 21.8 × 6.25, slots 4 deep, bevels of 1.7 along its wide part for the clips |

## Joints

- **Module to module.** Two T-shaped tongues drop into sockets with 0.25 of play. Two sprung arms carry ridges that
  catch 0.5 under the next plate. The ridges slope both ways, so a pull upwards frees them once the link is out.
- **Link.** A hook catches under a 45 degree face in one window, and a tongue pushes and pulls in the other.
- **Lever and bar.** Each turns on a printed post. A flat key passes through the post above the part and springs in
  behind a flat on the post.
- **Sliders.** A foot pin comes up through the plate. Its barbs catch in the slider, and its head runs in a groove under
  the plate.
- **Band pin.** Its blade is pressed into a slot in the base, on the pad in the button's base and on the outer walls in the
  gate's base. The blade is long in the direction the band pulls. The slot keeps 2 mm of wall all round.
- **Button.** Four sprung pieces of the side walls reach over the button's edges. The button holds the crank and the
  finger on their posts. The base stops the button at both ends of its travel.

## Fits

- **Regular, 0.35 per side.** Sliders in their lanes, parts that turn on posts, pins in slots, and every other moving
  pair.
- **Tight, 0.2 or more per side.** Foot pins in their sliders, keys in their posts, and plate to plate.
- **Press fit, 0.05 per side.** Band pins in the bases.
- **Driving faces** touch while they drive.

## Collars

| Post | Part it carries | Collar |
| --- | --- | --- |
| Lever post | lever | seat of radius 4.5, 7.6 high, in the gap (option 1) |
| Crank post, finger post | crank, finger | seat of radius 4.4, 6.0 high, in the gap (option 1) |
| Carrier post | bar | none |

The bar has no collar. It stands 0.7 above the carrier, and the bar is 3 thick, so neither a 3 mm collar nor a
counterbore for one fits. Raising the bar by 2.3 would raise the lever, the keys and the links with it.

The posts and pins that parts turn on belong to larger parts, so none of them is split. The band pin prints whole, standing
on its head.

## Edges

Large faces have 0.5 chamfers: the long sides of both plates, the tops of the large guide walls, both faces of the
input slider and the output carriage, and the top of the button. These long edges stay sharp:

- the plates' ends, where they meet the next plate, and the edges of the slots under the plates, which guide the pins;
- the edges of the button's two slots, which the pins bear on;
- the button's underside edges, so that the walls beside the slots keep 2 mm;
- the tops of the latch's side walls, where a chamfer would leave 0.4 of their 1.4.

## Retained sharp corners

- **Foot pin holes and the ends of the foot pins' slots.** The pin is square, and rounds would take its clearance.
- **Link windows.** The link's hook and tongue are square.
- **Clip pockets and clip ridges.** The ridge and its pocket are the snap's working faces.
- **Ends of the side bevels under the button's base.** They stop at the clips' arms, 0.5 deep at most.
- **Barbs of the key and the foot pin.** Their tips are the working contact.
- **Key slots in the two posts.** The key is square, and rounds would take its clearance.
- **The link's tongue.** Its root is rounded by 0.6, less than half its 3 mm section, because a larger round would touch
  the slider's window.

## Look-alike parts

None. The crank, the finger and the bar differ in outline, and the two bases differ in width.

## Forces

These are sums, not measurements. They take a friction of 0.3 or 0.5, a drag of 0.6 N at the output and 0.3 N at the
carrier, 0.1 N at each input, and a return band whose natural length is half its length at rest. A slider pushed to the
side of its middle loses 2 × friction × offset / guide length. A part on a post loses friction × post radius × the load on
the post, taken at the long arm. At friction 0.3:

| Loss in one gate | Part that remains |
| --- | --- |
| The lever's short pin is 7.8 to the side of the carrier's middle, over 32 of channel and rail | 0.85 |
| The lever turns on a post of radius 3.2, with the band and the output on opposite arms | 0.92 |
| The lever's long pin is 9.6 to the side of the output carriage's lane, over 34 of guide | 0.83 |

| | Friction 0.3 | Friction 0.5 |
| --- | --- | --- |
| Return band of the last gate, at rest | 0.8 N | 1.0 N |
| Force at an input of the last gate | 3.1 N | 4.4 N |
| Force on the last gate's button | 7 N | 12 N |
| Return band of a gate that drives it, at rest | 4.9 N | 8.1 N |
| Force at an input of that gate | 16 N | 31 N |
| Force on that gate's button | 28 N | 73 N |

These are the forces at the end of an input's whole stroke. The return band is 38.5 long at rest and stretches by 12.3,
so its force rises by a factor of 1.64. The driving gate's return band must supply the driven input's force at its own
weakest, with the output forward, and the drag besides. The slider jams only above a friction of about 1.8.

The button's sums take the cam's worst ratio, 1.16, with 0.7 of the force remaining at friction 0.3 and 0.5 at friction
0.5, and 1.7 N for the button's own band. Each gate that drives another needs about five times the force of the gate it
drives, so the model supports two gates in a row and no more. Review the lever's ratio after a first print has shown the
real friction.

At friction 0.5 the driving gate's band pulls a band pin with at most 13 N, 2.75 above the base. That puts 4.8 MPa into
the blade and about 11 MPa onto the slot's wall. The pin can lean 1.2 degrees within its fit. The band pulls sideways and
presses the blade against the slot's two ends, and the friction there holds the pin down: about as much as the band's own
pull, at friction 0.3. Without a band only the press fit holds it.

If the output is blocked, 60 N on a button puts at most 27 MPa into a part, in a tongue of the link, and 100 N puts 46 MPa
there.

## Checks

- Each of the 16 states gives the NAND outputs, however the inputs got there.
- Every output makes its whole stroke, also behind another gate.
- Every pair of parts keeps its fit through every change of one input, with the inputs against their stops, and through the
  latch's whole cycle.
- Driven parts touch their drivers.
- A seated band pin cannot shift, sink or tip, and both ends of the return band have room for two bands of 1.1.
- Keys, foot pins, clips, sockets and stops block the movement they are there to block.
- Every sketch is fully constrained, and every part's sections have no sharp corner but the listed ones.
