# Mechanical NAND gate Decad steps

Follow `instructions.md` for the dimensions, the fits and the checks. Every constant named here is declared, with its
value, in the file that owns it.

| File | Owns |
| --- | --- |
| `base.go` | the lanes, heights and joint constants, `Base`, the socket, clip and pocket tools, the guide walls |
| `moving.go` | `Lever`, `Bar`, `Carrier` |
| `carriage.go` | `OutputCarriage` |
| `link.go` | `Link`, `InputSlider`, the link's windows |
| `footpin.go`, `key.go` | `FootPin`, `Key`, and the holes and slots they need |
| `pivot.go`, `post.go` | the lever's post, turned sections, `BandPin` and its slot |
| `latch.go`, `latchmotion.go` | the latch's five parts, its cam, its track and its cycle |
| `motion.go`, `assembly.go` | the poses, and where each part stands in them |
| `sketch.go`, `edges.go` | outlines, prisms and chamfers |

## Sketches

- **Outline.** `drawOutline` draws a closed loop of vertices, each with an optional round. A sharp vertex is a point
  dimensioned from the origin. A round is an arc whose centre and start are dimensioned from the origin, whose radius
  follows from them, and whose end is dimensioned along the one direction the radius leaves free.
- **Turned section.** `section` draws a closed loop of lines and arcs in the plane through the axis the same way.
- Solve each sketch, require `sketchcheck.VerifyFullyConstrained`, and take the one valid profile with the expected
  number of holes.

## Features

`prism` extrudes an outline between two heights. `sidePrism` extrudes an X-Z outline across Y, and `quarterTurn` turns
that body to lie along Y. `turned` revolves a section about an upright axis.

## Order

1. **Base.** Extrude the plate with its tongues, its clip arms and the slits beside them as one outline. Cut the clip
   pockets with one comb-shaped tool, the bevels of the long sides, the foot pins' slots and the sockets. Join the clips'
   ridges, the rail, the guide walls (each chamfered first), and the lever's post. Cut the band pins' slots last.
2. **Sliders.** Extrude the outline with the link's windows as holes. Cut the hook's 45 degree face. Chamfer. Join the
   rib, pin or post. Cut the foot pin's hole.
3. **Output carriage.** The same, with one tool for the hook's faces on both sides and one for the foot pin's hole and its
   pocket in each face.
4. **Lever, bar, crank, finger.** Extrude the arm. Join the bosses and the pins. Cut the bore last.
5. **Carrier.** Extrude the block. Revolve the post, cut its flat and its slot, and join it.
6. **Link, key, foot pin.** One extrusion each.
   **Band pin.** Revolve the round part, extrude the blade 0.15 into it, and join them.
7. **Latch base.** Extrude the plate. Cut the clip slits and join the clips' ridges while the plate has no other
   features. Then cut the bevels of the long sides, join the posts, walls and button clips, and cut the socket, the
   slider's slot and the band pin's slot.
8. **Button.** Extrude, chamfer the top face, intersect with a roof shape for the bevels under the clips, cut the cam
   slot, cut the track as a ring round the heart, and join the band post.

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
- the lever's outer pins are trimmed 0.1 short of the arm's end;
- the tools that cut the latch's clip slits run past the clips' ends.

Decad holds a plate too coarsely for a small cut once a chamfer or many cuts have met there. So the side bevels of both
plates are plain wedge cuts, cuts that meet are made with one tool, and the latch base takes its ridges first.

## No embedded hardware

The model has no bolts and no nuts.
