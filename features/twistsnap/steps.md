# Twist-snap Decad steps

The dimensions and acceptance conditions come from [the contract](instructions.md). Build in the caller's frame.
Scale sketch coordinates, placement offsets and extrusion distances with `Params.Scale`. Leave frame directions
and angles unchanged.

## API

- `DefaultParams()` supplies scale 1 and interference 0.35. `Params.Validate()` enforces the closed ranges
  from the contract.
- `Apply(ctx, doc, p, f, receiver, rotor)` returns `Joint{Receiver, Rotor, Sketches}` at the insertion pose.
  Require distinct live hosts in the supplied document and a valid frame. The host stock specified in the
  contract is a caller precondition. Each operation consumes its inputs as Decad normally does.
- `BuildDemo(ctx, doc, p)` builds the two chamfered blanks in the world frame, calls `Apply`, turns the rotor
  by `LockAngle` about the axis through the frame origin, and puts the finished bodies in `Receivers` and
  `Rotors` containers. Return `Demo{Joint, Frame}`, with the blank sketches included in `Joint.Sketches`.

## Sketch and solid operations

Create each sketch on its own plane. Constrain straight edges with horizontal or vertical constraints and
dimensions from the sketch origin. Constrain diagonal lines with a signed angle and a dimension for the
coordinate their preceding leg leaves free. Where a polygon corner is rounded, trim the adjacent lines,
draw the tangent arc with a radius dimension, and constrain the endpoint radii perpendicular to the lines.
Verify every sketch before
consuming its one valid outer profile. Return contextual errors at each operation boundary.

1. **Pilot seat.** On the XZ meridian, draw the closed cutter loop with (radius, height) points
   (0, −2.5), (9.5, −2.5), (9.5, −0.5), (10, 0), (10, 0.5), (0, 0.5).
   Round the cutter's floor-wall corner by 0.5. Revolve one full turn around Z and cut the receiver.
2. **Keeper pair.** In the YZ plane at X = −5, draw (21, −0.5), (24, −0.5), (24, 7),
   (13, 7), (13, 4), (20.125, 4), (20.5, 3.625), (20.5, 0.5), (21, 0). Extrude 12.5 along +X.
   Repeat this construction in a frame turned 180°. Add both to the receiver.
3. **Stops.** In the YZ plane at X = 14, draw (−7.5, −0.5), (−3.125, −0.5), (−3.125, 0),
   (−3.5, 0.375), (−3.5, 3.5), (−7.5, 3.5). Extrude 8 along +X for the entry stop.
   Put the same outline in the XZ plane at Y = 20 and extrude 6 along −Y for the +Y lock stop.
   Repeat both frames at 180°. Add each stop to the receiver.
4. **Cam.** Draw the axisymmetric profile around the cam axis from (0, −0.5) out to (5, −0.5), up to
   (5, 0) and in to (4.5, 0), then along a concave quarter arc to (2.5, 2) with centre (4.5, 2). Continue to (2.5, 10.5),
   then back to the axis and close. Revolve and add to the receiver.
5. **Pilot and neck.** Revolve the pilot meridian (0, −2), (8.5, −2), (9, −1.5), (9, 0),
   (9.5, 0.5), (9.5, 0.75), (0, 0.75). Revolve the neck meridian (0, 3), (12.5, 3),
   (12.5, 3.5), (12, 4), (12, 11.5), (0, 11.5). Add the neck to the rotor host.
6. **Flange.** Use X and Y at Z = 0.5. The top and bottom arcs have radius 12.5 around the origin.
   Each concave fillet centre is at (±√(14² − 4.5²), ±4.5). Its tangent to the central arc lies
   at the centre coordinates multiplied by 12.5/14. Its other tangent has the same X as its centre
   and Y = ±3. Join the tangent to (±17, ±3) by a horizontal line, then join the upper and lower
   sides by the outward semicircle. Dimension the central arc radii and the fillet centres, constrain
   the shared tangent points by height, and dimension each line-to-fillet tangent by X.
   Let the lug end arcs centre on the midline by equal endpoint radii and an X dimension. Extrude to
   Z = 3.5, join to the neck, then join in the pilot.
7. **Spring.** Draw the contract polygon in its rotated plane at Z = 8. Round the two marked root
   corners as specified. Extrude to Z = 11.5 and join the mounting arm to the rotor host.
8. **Demo blanks.** Revolve the two disk meridians about the same axis. In each meridian chamfer the
   two outer corners with 0.5 mm setbacks. The lower blank spans Z = −4 to 0, and the upper blank spans
   Z = 11 to 15. Return the finished solid pair after applying the feature.

## Checks

Verify the sketches, solid bounds, containers, assembled clearance and the corner conditions from the contract.
Use the real shapes to follow the entry, quarter-turn, snap window, axial capture and both stop limits.
