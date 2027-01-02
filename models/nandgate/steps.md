# Mechanical NAND gate Decad steps

Follow `instructions.md` for the dimensions, the fits and the checks. Every constant named here is declared, with its
value, in the file that owns it.

| File | Owns |
| --- | --- |
| `base.go` | the lanes, heights and joint constants, `Base`, the sockets, clips and pockets, the guide walls |
| `moving.go` | `Lever`, `Bar`, `Carrier` |
| `carriage.go` | `OutputCarriage` |
| `link.go` | `Link`, `InputSlider`, the link's windows |
| `footpin.go`, `key.go` | `FootPin`, `Key`, and the holes and slots they need |
| `pivot.go`, `post.go` | the lever's post, `BandPin` and its slot |
| `latch.go`, `latchmotion.go` | the latch's five parts, its cam, its track and its cycle |
| `motion.go`, `assembly.go` | the poses, and where each part stands in them |
| `sketch.go`, `edges.go` | outlines, extrusions, turned parts and chamfers |

## Sketches

- **Plane.** Draw every extrusion on an origin plane and start it at an offset: on XY for heights, on YZ for what runs
  along X, on XZ for what runs along Y. A turned part is drawn on a plane through its axis.
- **Outline.** `rounded` turns a closed loop of corners, each with an optional round, into lines and arcs, and
  `drawSteps` draws them. A point after a line is dimensioned from the origin. An arc's centre and start are dimensioned
  from the origin, its radius follows from them, and its end is dimensioned along the one direction the radius leaves
  free. Two rounds about one centre, as at the end of a slot, are one arc, so no very short line stands between them.
- **Together.** Outlines that are extruded between the same two places share one sketch and one feature.
- Solve each sketch, require `sketchcheck.VerifyFullyConstrained`, and take the region inside each outline.

## Features

A `shape` is one sketch with the two places it is extruded between. `join` adds it to a body, and `cut` cuts it straight
from the sketch with `CutExtrude`. A `turned` is a section spun about an upright axis, with the same two uses.

## Order

Each item in a list is one sketch and one feature.

1. **Base.** Extrude the plate with its tongues, its clip arms and the slits beside them. Cut the arms' tops, the clip
   pockets (one comb), the bevels of both long sides, the foot pins' tracks (one each for the inputs, the carrier and the
   carriage), and both sockets. Join both clip ridges, the rail, and all the walls. Cut both curbs down. Turn the lever's
   post and join it. Cut its flat and its slot, and last both band pin slots.
2. **Input slider.** Extrude the outline with the link's windows as holes. Cut the hook's 45 degree face. Join the rib.
   Cut the foot pin's hole.
3. **Output carriage.** The same without the rib. One cut makes the hook's faces on both sides, and one the foot pin's
   hole and its pocket in each face.
4. **Lever.** Extrude the arm. Turn and join the hub with the boss, then each of the three pins. Cut both ends of the arm
   with the outer pins' roots, then the bore.
5. **Bar.** Extrude the beam, join the three bosses, cut the bore.
6. **Carrier.** Extrude the block. Join both pads, cut the groove, turn and join the post, and cut its flat, its slot and
   the foot pin's hole.
7. **Link, key, foot pin.** One extrusion each.
   **Band pin.** Turn the round part and join the blade, which reaches 0.15 into it.
8. **Latch base.** Extrude the plate with the arms and the slits. Cut the arms' tops, join the clips' ridges and cut the
   side bevels while the plate has no other features. Join the two posts, the slider's guides with the stop, the band
   pin's pad, the side walls, the ledges, and the button clips at each of their two places. Cut the socket, the band
   pin's slot and the slider's track.
9. **Latch slider.** As the input slider, with a pin in place of the rib.
10. **Crank, finger.** Extrude the arm. Join the boss and the tip, then the pin. Cut the crank's fork, then the bore.
11. **Button.** Extrude, chamfer the top face, and cut the bevels under the clips. Cut the cam slot and the track, a ring
    round the heart, from one sketch. Join the band post.

## The cam slot

The middle line of the slot is three pieces: a straight run from the pin's place with the button out, a bend of radius
3.5, and a straight run along X. The last run is at the height the crank's pin has once the slider has moved the whole
9.4. `cam` finds the tangent point on the bend, and `camSlot` offsets the line by the pin's radius and 0.35. `slideAt`
inverts the same line for the pose, so the drawn slot and the motion cannot differ.

## The track

`heart` and `track` list the island's and the wall's corners. `grown` moves both 0.5 toward the pin's path and rounds
their corners. `push` moves the button in steps of 0.05 and moves the finger only when the track leaves it no room, so
the finger's branch at each notch follows from the outline and is not assumed.

## Decad notes

Decad does not decide a Boolean in which a curved face only grazes another face. The parts avoid that:

- the root of each post on the latch base is a cone that goes on 0.2 into the plate;
- the outer walls stand 0.1 inside the plate's edge, and the latch's walls 0.2;
- one cut trims the lever's arm and its outer pins' roots together, so no face of the cut lies on a face of the arm.

Decad holds a plate too coarsely for a small cut once a chamfer or many cuts have met there. So the side bevels of both
plates are plain wedge cuts, cuts that meet are made with one tool, and the latch base takes its ridges first.

## No embedded hardware

The model has no bolts and no nuts.
