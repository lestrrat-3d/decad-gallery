# Decad construction for the T-shaped hip-roof corner

## Frame and uncut hip blank

1. Put the origin of the hip frame at the selected reference on the
   underside and subtract the outboard stock run along the hip axis.
   Set sketch U to the horizontal transverse unit vector and V to
   the upward section normal from the construction contract.
2. Make the section in this frame. Start on the lower left corner
   (−45, 0), then draw to (45, 0), (45, H−b), (45−3b, H),
   (−45+3b, H) and (−45, H−b) and close. Dimension the first
   corner from the section origin. Constrain the bottom and crown to
   be horizontal, the sides to be vertical, and each bevel to have
   a run of 3b and a rise or drop of b. Dimension the bottom
   width and the right side height. Use the actual closing edge for
   the left vertical constraint.
3. Solve and verify the sketch. Select its single valid closed
   profile without holes. Extrude it along the frame normal for the
   sum of the stock runs. Return the stock body and verified sketch.
4. Check the section width and volume. Inspect the two end profiles
   and the crown faces to check the hip pitch and the 1:3 backing.
   Leave extra blank at the outer end. Cut it away with a rectangular
   prism extruded down from an XY frame at the final outer underside
   station. Align one rectangle axis across the hip, the other inward.
   Check the finished nose plane is plumb and runs across the hip.

## Jack rafters

1. Set the reference at the rafter underside on the beam's exterior face.
   The section axes are transverse and up in the plane normal to the
   5-sun rafter axis. Move the section to the outboard cutoff.
2. Make a centered rectangle from (−22.5, 0) to (22.5, 55). Locate the
   lower left from the section origin and dimension its width and height.
   Solve and verify its constraints before extruding along the rafter.
   The extrusion ends beyond the furthest of the four head vertices.
3. Cut the rafter's head with a vertical tool whose cutting face is the
   hip side plane offset by the fit clearance. Its other faces extend
   past the stock. Use a rectangular XY profile with U along the hip
   and V normal to the side. Dimension and verify its rectangle before
   extruding it up through the stock. Cut the rafter stock by that tool.
4. Check the four head vertices for plan clearance and the four
   long edges for the common pitch. Verify the solid under tessellation.

## Mating cuts

1. Use rectangular sketches and extrusions for eaves beam stock, the inside
   face housing, the through socket, the shallow counter-recess and the
   underside mortise. Cut beam B. Join the offset 105 mm shoulder
   and 75 mm tenon to A, using continuation stock at the joined faces.
   Cut the angled wedge kerf using a trapezoid extruded in +Z through
   the tenon. Build the matching wedge as a separate trapezoid prism.
   Give the trapezoids horizontal end lines and locate their four X
   coordinates and two Y stations from the sketch origin. Verify both
   sketches. Verify the wedge flank, tip and face gaps after fitting.
2. Cut the low end of B to the upper roof plane. Cut both jack seats
   with pitch-oriented rectangular prisms, assembled in their respective
   stock frames with the chosen surface clearances. Put the side strip
   at the hip strip's outer intersection for the default station.
3. Compute the hip station where the seat plane crosses Z = 160. Put
   the hip stock axis through the reference beneath this point at
   section depth Q. Move the hip along its section normal until its
   horizontal ramp clears the beam tops by the fit clearance.
4. Cut the underside of the hip with a transverse extrusion of the
   seat-and-ramp section. Intersect the tool with the half-space inward
   of B's outboard face and remove the open quadrant beyond both inner beam
   faces. The cut gives the stepped shoulder, pitched bearing face and
   horizontal ramp with the V marked in the underside view.
5. Cut the hip band into both eaves beams with a tool following the
   hip axis whose bottom lies on the bearing plane. Add side clearance
   to the tool as it extends beyond the width of the hip. Check the
   assembled fits without interference.
6. Keep the edges from the construction cuts under the model's
   one-time exception in [Retained sharp corners](instructions.md#retained-sharp-corners).
7. Put the two beams in Eaves Beams, the wedge in Locking Wedge, the hip
   in Hip Rafter, and both jack rafters in Jack Rafters. Check all six meshes
   and the fifteen pairwise distances. Verify that the hip stock reaches the end of
   both rafter heads.

## Exploded view

Start at beam B. Slide A through the socket, then drive the wedge along the
kerf at the exposed end. Lower the hip and then both jack rafters onto their
cut seats. See the [assembly views](README.md#assembly) for the two sides of the
tenon joint and the rafter seats beside the seated hip.
