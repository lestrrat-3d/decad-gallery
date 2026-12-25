# Mechanical NAND gate

All dimensions are in millimeters and angles in degrees. X runs along the signal, Y across it, Z up from the plate's
top face. One module's frame has its centre line at y = 0, input A's lane at y = 13.05 and input B's at y = -13.05.

## Purpose

Build a NAND gate as a module that joins others without tools, a snap link that carries one gate's output to another
gate's input in both directions, and a press-again latch that joins any input the way a gate does. Nothing is bolted,
and no moving joint has hardware. Rubber bands are not modeled.

## Inputs

The parts have no parameters. A pose is the only input:

- `Gate`: the positions of one gate's parts, from `Solve(a, b)`, with each input between `Released` (0.7) and `Pressed`
  (8.7). A linked input runs from 0 to 9.4 less the link's play.
- `Tree`: three gates and two links, from `SolveTree(Inputs)` and moved on by `Tree.Move`.
- `Latch`: the button's travel (0 to 21.1), the finger pin's place across the button, and the slider's travel (0 to
  9.4). `LatchCycle()` returns every step of press, let go, press, let go. `Rest(in)` returns one of the two rests.
- `Latched`: four latches, their links and a `Tree`, from `SolveLatched([4]bool)`.
- `Lane`: `WithA` or `WithB`, the input the output is in line with.

## Motion

- The bar's noses are 13.05 to either side of its bore, and they rest on the input sliders' ribs. The carrier moves by
  the mean of the two inputs.
- The carrier meets the lever's short pin after half its travel (`leverRest` 30.4). The lever's arms are 6.85 and 23.38,
  so 3.3 of carrier travel gives 11.26 of shuttle travel.
- The shuttle pulls the output carriage by a band. The carriage stops after 9.4 on a post in its groove, and the shuttle
  runs on. On the way back the shuttle's end face pushes the carriage.
- The link has 0.35 of play in each slider's window, either way.
- Nothing drives the carrier and the bar back through the dead travel. The return band pushes the carrier only until
  its face leaves the lever's pin at `leverRest`. Below that the carrier can stand anywhere the bar's noses allow, and
  the output is already forward. The poses put it against both ribs.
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
| Base | plate 156.3 × 51.8 × 4, lever post radius 3.2 on a seat 7.6 high |
| Input slider | 57.6 × 16 × 5, with a 3.65 rib |
| Bar | 3 thick, bore radius 3.57, noses of radius 3 |
| Carrier | 5 thick, post radius 3.2, two arms round the lever's post |
| Lever | arm 8.2 × 3, two pins of radius 2 |
| Shuttle | 39.4 × 20 × 5, alike on both faces, with 2 or more round the return band's peg at each face and between its two pockets |
| Output carriage | 31.6 × 16 × 5 |
| Band peg | body radius 2.6, foot radius 3.3 |
| Key | 14.5 × 9.6 × 2 |
| Foot pin | 2 thick, two arms of 1.2 |
| Link | 5 wide, 64.2 between the two sliders' stop lugs |
| Latch base | plate 134 × 25.7 × 4, two posts of radius 2.6, side walls 1.4 thick |
| Latch slider | 47.6 × 10 × 5, pin of radius 2 |
| Crank, finger | 3 thick, bores of radius 2.95, pins of radius 2 |
| Button | 100.5 × 21.8 × 6.25, slots 4 deep |

## Joints

- **Module to module.** Two T-shaped tongues drop into sockets with 0.25 of play. Two sprung arms carry ridges that
  catch 0.5 under the next plate. The ridges slope both ways, so a pull upwards frees them once the link is out.
- **Link.** A hook catches under a 45 degree face in one window, and a tongue pushes and pulls in the other.
- **Lever and bar.** Each turns on a printed post. A flat key passes through the post above the part and springs in
  behind a flat on the post.
- **Sliders.** A foot pin comes up through the plate. Its barbs catch in the slider, and its head runs in a groove under
  the plate.
- **Button.** Four sprung pieces of the side walls reach over the button's edges. The button holds the crank and the
  finger on their posts. The base stops the button at both ends of its travel.

## Fits

- **Regular, 0.35 per side.** Sliders in their lanes, parts that turn on posts, pins in slots, and every other moving
  pair.
- **Tight, 0.2 or more per side.** Foot pins and pegs in their sliders, keys in their posts, and plate to plate.
- **Driving faces** touch while they drive.

## Collars

| Post | Part it carries | Collar |
| --- | --- | --- |
| Lever post | lever | seat of radius 4.5, 7.6 high, in the gap (option 1) |
| Crank post, finger post | crank, finger | seat of radius 4.4, 6.0 high, in the gap (option 1) |
| Carrier post | bar | none |

The bar has no collar. It stands 0.7 above the carrier, and the bar is 3 thick, so neither a 3 mm collar nor a
counterbore for one fits. Raising the bar by 2.3 would raise the lever, the keys and the links with it.

The posts, pins and pegs are part of larger parts or stand on a flat end, so none of them is split.

## Edges

Large faces have 0.5 chamfers: the long sides of both plates, the tops of the large guide walls, both faces of the
input slider and the shuttle, and the top of the button. These long edges stay sharp:

- the plates' ends, where they meet the next plate, and the edges of the slots under the plates, which guide the pins;
- the edges of the button's two slots, which the pins bear on;
- the button's underside edges, so that the walls beside the slots keep 2 mm;
- the tops of the latch's side walls, where a chamfer would leave 0.4 of their 1.4.

## Retained sharp corners

- **Foot pin holes and the ends of the foot pins' slots.** The pin is square, and rounds would take its clearance.
- **Link windows.** The link's hook and tongue are square.
- **Clip pockets and clip ridges.** The ridge and its pocket are the snap's working faces.
- **Barbs of the key and the foot pin.** Their tips are the working contact.
- **Key slots in the two posts.** The key is square, and rounds would take its clearance.
- **The link's tongue.** Its root is rounded by 0.6, less than half its 3 mm section, because a larger round would touch
  the slider's window.

## Look-alike parts

None. The crank, the finger and the bar differ in outline, and the two bases differ in width.

## Forces

These are sums, not measurements. They assume friction of 0.3, drags of 0.3 at the shuttle and 0.1 at the inputs, bands
whose natural length is half their length at rest, a return band of 0.6 N on the last gate and output bands of 0.5 N.

| Loss in one gate | Part that remains |
| --- | --- |
| The lever's short pin is 6.85 to the side of the carrier's middle, over about 30 of guide | 0.86 |
| The lever turns on a post of radius 3.2 | 0.82 |
| The shuttle's pin is 10.3 to the side of its lane, partly balanced by the band | 0.95 (estimate) |
| Together | 0.67 |

| Remaining part of the force | 0.55 | 0.65 | 0.75 | 0.85 |
| --- | --- | --- | --- | --- |
| Force at an input of the last gate | 5.6 N | 4.8 N | 4.2 N | 3.7 N |
| Return band of a gate that drives it, at rest | 6.2 N | 5.4 N | 4.8 N | 4.3 N |
| Force at an input of that gate | 30 N | 22 N | 17 N | 14 N |
| Force on its button | 51 N | 39 N | 31 N | 25 N |

These are the forces at the end of an input's whole stroke. The return band is 56.5 long at rest and stretches by 11.3,
so its force rises by a factor of 1.40. The shuttle runs on 1.86 after the carriage has stopped, which stretches the
13.5 long output band and raises its force by a factor of 1.28. The driving gate's return band must supply the driven
input's force at its own weakest, with the output forward, and 0.6 N of drag besides. An output band of 1 N in the
driven gate would ask 7.1 N of it at 0.65.

The button's sums take the cam's worst ratio, 1.16, with 0.7 of the force remaining and 1.7 N for the button's own band.
A held button puts about 16 N on the side of its slot. Each gate that drives another needs four to five times the force of
the gate it drives, so the model supports two gates in a row and no more. Review the lever's ratio after a first print
has shown the real friction.

## Checks

- Each of the 16 states gives the NAND outputs, however the inputs got there.
- Every pair of parts keeps its fit through every change of one input, and through the latch's whole cycle.
- Driven parts touch their drivers.
- Keys, foot pins, clips, sockets and stops block the movement they are there to block.
- Every sketch is fully constrained, and every part's sections have no sharp corner but the listed ones.
