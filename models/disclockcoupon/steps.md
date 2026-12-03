# Decad steps for the disc lock coupons

## Disc and sidebar

1. Create a sketch on the disc's lower face, centred on the disc axis.
   Draw an R18 circle, the concentric R3.30 pilot bore, the drive slot
   and the marks at R7.50 starting at 135°, spaced 25° apart. Verify Sketch and select the profile with the complete
   hole count. Extrude 4 mm along +Z. Chamfer the long face boundaries
   with 0.50 mm setbacks.
2. Sketch the gate tool 1 mm below the disc. Use the gate direction as U,
   and its perpendicular as V. Create two R0.60 arcs at the inner
   corners, two parallel working faces, and two 45° lead segments.
   Start the lead at `sqrt(18² − 4.20²) − GateLead` along the gate ray.
   Dimension the tangent arcs, working-face separation and lead angle.
   Verify Sketch. Cut with a 6 mm distance along Z.
   Verify that the Ø36 disc has material through its thickness outside the one gate.
3. Sketch the runner and sidebar as one T-profile on XZ at Y1.60. Put the
   foot at X8.30–31.40 and Z1.45–4.45. Put the stem at X19.10–26.00, up
   from the foot to 6.00 above the dial. Round both T roots with tangent
   R0.50 arcs. Dimension every straight run from the datum and verify
   Sketch. Extrude 3.20 along −Y.
4. Subtract 4.00 from X for the release pose. Verify that the actual
   runner, stops, set discs and timing dial admit the sidebar. Rotate a
   disc 25° from set and try the same translation. Check pitched poses
   at the grip, with an axial lift, against the runner groove and cover.

## Fixture

1. Draw the Ø66 base, stops, guides and separators as XY profiles.
   Locate Ø4.40 alignment bores at X−23 and Y±8. The base is 5.00 high.
   The runner cover and top stop are 1.60 and 3.00 high. Open the stops
   and separator bores to R9.20. Set each guide to R18 plus its radial fit
   and height 4.00 plus both face gaps. The separator fills the pitch to
   7.60. Chamfer long rims by 0.50 before transverse cuts.
2. Use rounded slot tools with R0.60 corners. Cut guides and separators
   from X14.50 past the housing diameter. Cut closed stops from X15.08
   to X26.02. Make all these slots 3.20 plus both sidebar gaps wide.
   Cut the runner pocket from Z1.10 to above the base, X4.00–31.70,
   and width 4.80. Cut the Ø5.10 pilot pocket from Z2 to above the base.
3. Draw the code discs with the pilot and a second hole bounded by four
   arcs, two concentric around the origin and a semicircle at each end.
   The two semicircle centres are on radial construction lines.
   Dimension the first ray's radius and the angle between the rays.
   Put the four endpoints on the rays and dimension the first cap's radius.
   The four implicit arc radius equalities position the second cap.
   Offset both ends by the angular clearance of the working pin.
4. Draw the R18.40, 3.00-high dials with a Ø5.40 pilot bore and a Ø3.40
   drive hole on R6.50. Put the right and wrong drive holes at 0° and
   25° respectively. Mark the dials on R12 from 125° in 25° steps. Cut
   each notch at −90°, from R14.50 and at the guide slot width. Draw
   the washer between the dial and the stop with height 1.20 and radius
   10.80. Copy the pilot and right drive bores into its sketch.
5. Place the guides and separators in an alternating stack above the
   runner cover. Centre each disc in its guide. Place the top stop,
   thrust washer and timing dial in order. Build the Ø5 pilot from
   Z2 to 5.00 above the dial and the Ø3 drive pin from 0.10 above the
   cover to the same upper level. Group all bodies by kind. Check a
   Ø8.50 envelope for the fitted 4.00-long pilot sleeve 0.20 above the
   dial against the drive pin over the dial's sweep.

## Build and checks

Use `Build(ctx, NewDocument(), params)`. The declared chain tolerance is
0.01 mm and every curved-cut result retains its certified bound. Check
the actual guide clearance and pilot clearance with verified meshes and
prove separation with an intersection check. Test both ends of the
sidebar stroke. Check mark holes with a pin that crosses each tested body.
