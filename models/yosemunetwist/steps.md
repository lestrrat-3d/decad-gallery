# Decad steps for the twisted-lap corner

## First assembly checkpoint

1. Build two 120 × 160 rectangular beam solids in their perpendicular
   plan frames. Build the post from a 105 × 105 rectangle extending
   down from the beam bottoms.
2. Build a tilted half-space tool whose boundary is
   `Z = 80 + (X+Y)/4`, offset up and down by half the normal
   clearance. Intersect each with a rectangular window along the
   appropriate beam's centerline. Each window is 120 mm plus the
   shoulder clearances. Cut A from above and B from below.
3. Cut A's 80 × 30 socket from bottom to lap and B's 30 × 30 opening
   through the upper lap. Use vertical tools with normal clearances.
4. Build the post's wide 80 × 30 stage above its 105 square shoulder.
   Cut the wide stage above the lap plane using the full clearance.
   Join it to the stock and the centered 30 × 30 tip, leaving
   continuation stock at both joins.
5. Verify the three placed bodies. In the centered 120 × 120 crossing,
   measure the loss from each beam before the post sockets. Check the
   post and lap clearances after those sockets.

## First hip fit

Build and verify the crossing from steps 3–4 and the hip passage
from step 7 before connecting the other roof timbers.

1. In `hip.go`, define `hipParams` with the five `float64` fields
   `depth`, `backingDrop`, `outboard`, `inboard` and `rafterDrop`.
   Define `frameWithHip` by embedding `frameMembers` and adding
   `hip *decad.Body` and `hipUnderside r3.Frame` fields. Expose the package helper
   `(*builder).buildFrameWithHip(lapParams, hipParams) (frameWithHip, error)`.
   Validate the shared hip stock, the finite rafter drop in
   `(0, 60−45/√2)` and positive Q before building the frame.
2. Call `b.buildFrame`. Obtain the seat using `yosemune.HipFrame`
   through `(C,C,160)`. Cut the bearings in both beams using
   `yosemune.CutHipBearing` with the fit gap. Carry the verified
   cutter sketches to the builder's sketch list.
3. Let U, V, N be the seat's transverse, upward and axial units.
   Put the underside origin at the seat origin plus
   `V * (clearance/V.Z − Q)`. Build the 90 mm backed hip with
   `yosemune.BuildHipStock` at this origin. Make the shoulder
   tool with `yosemune.HipShoulderTool`, the underside frame,
   the outboard length and Q. Set `reach = outboard + inboard + H + 160`.
   Build `outer = b.box(-reach, -reach, -reach, reach-60-clearance,
   reach-60-clearance, 2*reach)` and
   `inner = b.box(60+clearance, 60+clearance, -reach, reach, reach, 2*reach)`.
   Cut the unused outer region from the shoulder tool with
   `decad.Cut(shoulder, outer).Do(ctx)`. Cut the inner region
   from that remaining shoulder tool. Cut the hip once with
   the resulting tool.
4. Use a vertical square prism from `−15−clearance` to
   `15+clearance` in X and Y, extending beyond the entire
   hip in Z. Cut the through passage. Keep the original corner
   mortises and both post stages as built by the frame checkpoint.
5. Trim the corner-post tip with one V-shaped tool.
   Let `O` be the underside origin and `H` the normal depth.
   For each sign s in {−1,+1}, the flank passes through
   `O+V*H` with normal parallel to `V+s*U/3`, moved down by
   the fit gap along that normal. The two flanks meet on the
   ridge through `O+V*(H−sqrt(10)*gap/3)` along N. Put a frame
   with axes U and V on that line, `reach` behind the ridge
   point along N. Draw the pentagon
   `(−reach,−reach/3)`, `(0,0)`, `(reach,−reach/3)`,
   `(reach,reach)`, `(−reach,reach)`, extrude it `2*reach` and
   cut the post once. Never cut the flanks one at a time: they
   meet on the post's side face, where the second cut would
   pass through the corner the first one left, which Decad
   cannot decide.
6. Return the two cut beams, trimmed post, fitted hip and its underside frame.
   Append every verified sketch made by the shared helpers.
   The geometry check calls the complete entry with the real
   frame and checks four solids, the six minimum gaps, the
   vertical walls and the top of the tenon. The comparison
   render uses the frame and the real hip at the step 7 view.

## Three-post frame

1. In `outer_posts.go`, define `outerPostParams` with
   `endSetback`, `tenonHeight`, `firstSeat`, `secondSeat`
   and `rafterDrop` as float64. Define `supportedFrame` by embedding
   `frameMembers` and adding `outerA, outerB *decad.Body`.
   The package helper
   `(*builder).fitOuterPosts(frameMembers, lapParams, outerPostParams) (supportedFrame, error)`
   fits the furnished frame. The caller may supply the frame of
   the first hip fit. Keep its corner post and any existing hip cut.
2. Validate finite positive dimensions. Require the setback to
   exceed half the 105 mm post width. The posts and both seats
   must lie within their inboard runs, outside the crossing.
   Keep the two seats clear of each other by at least 45 mm plus
   twice the clearance. Keep the short tenons under the lowest
   outside-face bearing height, with at least one gap.
3. For A set the outer post center to `(0, AInboard−endSetback)`.
   For B set it to `(BInboard−endSetback, 0)`. Build both base
   solids with `b.box`, 105 mm square, between
   `−postBelow−gap` and `−gap`. Join a centered 30 mm square
   tenon to each base, from `−gap−1` to `tenonHeight−gap`.
   Cut the matching socket in each beam up from below, with
   half-width `15+gap` and top at `tenonHeight`.
4. Use `yosemune.CutRafterBearing` to bevel each beam end at station
   zero with height 55, half-width 61 and zero clearance.
   Use `RisesX: false` on A and `RisesX: true` on B. Cut the
   centered pocket beneath this bevel with a pitched prism whose
   floor has normal clearance below the 5-sun bearing plane.
   Use half-width `22.5+gap`. Intersect the tool with a box
   from outside the end face to `18+gap` mm behind it in plan.
   Cut away the intersected tool from the beveled beam. For each
   inboard station call `yosemune.CutRafterBearing` with
   `RisesX: true` on A and `RisesX: false` on B. Both calls
   use height zero, half-width `22.5+gap` and the fit gap.
   Pass the common rafter drop to each cut and record its verified
   sketches.
5. Return both cut beams, the supplied corner post and the
   two end posts. Check their common base plane, tenon fits,
   unchanged hip passage and all pairwise gaps. For the
   private step comparisons display all three posts first,
   A next, and the joined beams before displaying the hip.

## Diagonal brace

1. In `brace.go`, define `bracedFrame` with embedded `supportedFrame`
   and a `brace *decad.Body` field. Implement
   `(*builder).fitBrace(supportedFrame, lapParams, float64) (bracedFrame, error)`
   where the last input is station S. Pass through the three posts
   and replace both beams with their fitted forms. Require finite
   inputs and room for both complete housings, clear of the crossing
   and inside the inboard cutoffs. With `edge = (52.5+gap)*√2`,
   the widest shoulder bands span from `S−edge` to
   `S+15+gap+edge` along each beam.
2. Place a plan frame at `((S+60)/2,(S+60)/2,55)`,
   with U along `(1,−1,0)/√2` and V along `(1,1,0)/√2`.
   Extrude the centered 105 mm wide rectangular stock from Z = 55
   to Z = 160. Span both eaves beams with extra length before trimming.
   Intersect with a plan box keeping X and Y at or above 45 to obtain
   both recessed shoulders. For each beam use the same strip and box
   as the housing tool, with half-width `52.5+gap`, lower Z
   `55−gap`, upper Z above the beam, and X and Y at least `45−gap`.
3. Place the dovetail plan frames at `(45,S+15)` on A and
   `(S+15,45)` on B. On A set the width and depth axes to
   +Y and −X. On B set them to −X and −Y. Draw a centered trapezoid
   with half-width `15+d/4` at depth d. Anchor a vertex to the
   sketch origin with horizontal and vertical dimensions.
   Give both widths and the depth explicit constraints and
   constrain the long edges of constant depth horizontally.
   Extrude the tenons from Z = 107.5 to Z = 160 with d spanning
   −1 to 30 to overlap the brace stock. Join them to the brace.
   Cut the beam receivers using the same shapes with d from
   −1 to `30+gap`, widened by `gap*√(1+1/16)` on each side.
   Start each receiver at `107.5−gap` and extend it above the top.
   Verify and record each sketch before consuming its profile.
4. Verify the top and the two 105 mm landings, the 52.5 mm upper
   tongues, the 30-to-45 mm plans and both minimum clearances.
   Compare the six-body frame and brace beside step 5.

## Short hip support

1. In `hip_support.go`, define `hipSupportFit` with
   `support, hip *decad.Body`. Implement
   `(*builder).fitHipSupport(frameWithHip, hipParams, float64, float64) (hipSupportFit, error)`
   where the last inputs are the brace station S and fit gap.
   Use the underside frame U, V, N and its origin O from the
   completed hip fit. Put the post center at X = Y = `(S+60)/2`.
   Find the underside height Z0 at that center using the plane
   through O with normal V. The braced frame already has a
   horizontal top at 160 at this station.
2. Build a 70 mm square box from `160+gap` to `Z0+40`.
   Cut away everything above the underside plane moved down
   by the normal gap. Make the half-space by extruding a
   generous rectangle from the plane with axes N and `V×N`
   and normal V. Require the lowest shoulder corner to clear
   the post base. Use reach `S+400` for the generous dimensions.
3. Union a centered 25 mm square peg from `Z0−20` to
   `Z0−gap/V.Z+20` with the sloped stock. Open a matching socket
   under the hip using a vertical box from `Z0−20` to
   `Z0−gap/V.Z+20+gap` with width `25+2*gap`. Check before
   building that the box fits between both the hip's side faces
   and its outboard and inboard cutoffs. At the socket's eight
   corners use the projections on U and N to check the widths and
   runs, and verify the upper corners clear the crown by the gap.
   Cut the socket once and return the post and altered hip.
4. Verify the vertical socket, the shoulder pitch and both mating
   clearances with the post and the cut hip present. In the
   step 6 render show the post, brace and frame with the hip hidden.

## Hip and short arms

1. In `hip_end.go`, implement
   `(*builder).shapeHipTongue(*decad.Body, r3.Frame, hipParams, float64, float64) (*decad.Body, error)`.
   Pass the fitted hip, its underside frame, the hip dimensions,
   the planned center C of the inner post and the gap. Work
   from the 105 mm post entry faces. Form a vertical quadrant
   cutter for X ≥ `C−52.5+15` and Y ≥ `C−52.5+15`, extending
   outside the whole hip in Z and inboard. Protect the 30 mm
   wide tongue between normal heights 20 and 80 by building
   a prism in the hip's U,V order extruded along N. Start
   well before the entry planes and end beyond the hip cutoff.
   Subtract the protective prism from the quadrant and cut
   the hip with the remaining tool. The fitted hip remains a
   single solid. Verify the planned post entry at both cheeks,
   the normal section of the tongue and its protrusion. Require
   enough axial stock to extend at least 20 mm past the far
   post corner at tongue height 80, where that corner's plane
   meets the hip axis. Require the tongue to fit inside the
   hip stock depth and width.
2. In `hip_arms.go`, define `hipArmFit` with a `hip *decad.Body`
   and `arms [2]*decad.Body`. Implement
   `(*builder).fitHipArms(hip *decad.Body, rafterDrop, gap, station, outboard float64) (hipArmFit, error)`.
   Build each arm with `yosemune.BuildJackRafter` using its station,
   square tail run and clearance. Record both sketches per arm.
   Return the same hip and the X- and Y-rising arms.
3. Reuse this cheek geometry in the subsequent rafter steps.
   The outward plan normal D is `(−1,1,0)/√2` for an X-rising
   rafter and `(1,−1,0)/√2` for a Y-rising rafter. The hip side
   is `D·p = 45`. For a tool on the `D·p ≥ limit` side,
   place the prism at `D*limit` with its Z below the stock and
   its section axes `D×Z` and D. Use stock and tool bounds to
   span the whole intersection.
4. The arm heads butt against the nominal cheeks and need nails
   or pins. Place the timber bodies with the fit gap and leave the
   hardware unspecified.
5. Verify the short arms and the shaped hip with the frame,
   brace and short support. Compare stage 7 with both short
   arms and the projecting keyed-end tongue visible.

## Keyed interior post

1. In `inner_post.go`, define `innerPostFit` with
   `hip, post, key *decad.Body`. Implement
   `(*builder).fitInnerPost(*decad.Body, r3.Frame, hipParams, outerPostParams, float64, float64) (innerPostFit, error)`.
   Pass the hip after its arms are fitted, its underside frame,
   the hip dimensions, the rafter stations, and the same inner post center C used for
   `shapeHipTongue`, and the fit gap.
2. Form the 105 mm square axis-aligned post at (C,C). Use the
   underside plane evaluated at X = Y = `C−52.5`, minus 80,
   for the base. The top is 180 mm above the plane at (C,C)
   shifted up by the hip depth along its normal.
3. Make the broad receiver from an expanded backed hip section
   along the N axis. Let `F=45−3b`, with b the backing drop.
   Its six vertices in U,V coords use side half-width
   `45+gap`, bottom `−gap`, side top
   `H−b+(√10−1)*gap/3`, crown half-width
   `F+(√10−3)*gap` and crown top `H+gap`.
   Start the prism a millimeter before the hip stock and extend
   it past the inboard end. Anchor the first vertex with dimensions
   from the sketch origin. Constrain the top and bottom horizontal,
   the two side walls vertical, the width and depth, and the run
   and rise of the backed edges. Solve and verify the six-sided
   sketch with the common section extruder and record it.
   Cut away its part in the quadrant with
   `X,Y ≥ C−52.5+15+gap`. Relieve the upper cheeks of both the
   shaped hip and the receiver tool before cutting the post.
   For an X-rising rafter intersect the tool with the half-spaces
   `Y ≥ secondSeat−22.5−gap` and `D·p ≥ 30`. Swap X and Y
   for the opposite rafter. Give the tool a pitched floor one
   fit gap below the rafter and extend the cut above the roof
   and through the whole keyed end. On the receiver use the
   nominal floor, raise the station limit by two fit gaps, and
   use `D·p ≥ 30+gap`. These allowances preserve clearance
   between the hip and the matching stepped receiver. Cut the
   post with the shaped receiver.
4. Open the narrower through passage within `±(15+gap)`
   in U and from `20−gap` to `80+gap` in V.
   Build it with the same hip axes and axial reach and cut
   it from the post. Keep the result a single solid.
5. Let `P = O+V*(42.5−gap)` and `F = C+52.5`. Put the
   post seat's stop plane at axial station
   `(F−P.X−21/√2)/N.X`. This keeps material on both sides
   of the tongue at the low edge of the seat. Set the key
   center at that station plus `gap+4.5`, at V = 50.
   Place the key with a 9 by 15 rectangular section in the N,V
   order and extrude 80 mm along −U from U = 50 to U = −30.
   Leave the fitted axial and normal coordinates unchanged.
   Cut the hip with the same passage enlarged
   by gap on all four section faces and spanning the full
   tongue width along −U. For the post use the same section
   enlarged vertically by gap. Its axial range begins at the
   stop plane and extends beyond both far post faces. Extrude
   past the ends of the key in −U so both seat pockets open on
   the far faces. Require the key passage to stay within the
   retained tongue. Check the stop distance against the key
   on both sides of the real post. Cut the two rafter seats from the post
   as specified below. Verify the placed hip, post and key
   along with every earlier part. Compare them with step 8.

## Loose rafters

1. In `roof_rafters.go`, define `roofRafterFit` with embedded
   `innerPostFit` and `rafters [6]*decad.Body`. Implement
   `(*builder).fitRoofRafters(innerPostFit, lapParams, outerPostParams, float64, float64) (roofRafterFit, error)`.
   The final arguments are the inner post center C and tail run.
   Use the fit gap and A's outboard run from the lap, and the
   two inboard stations and common-rafter drop already used for
   the beam cuts. Use the fixed outboard run of 180 for B.
2. Build the 45 × 55 rafter in its 5-sun frame. Reference the
   station and Z = `160−k` at the outside face −60. Use U across
   the rafter, V normal to the pitch, and N along the slope.
   Extrude from the square tail and clip at the vertical head
   plane for a square stop in plan. For an expanded tool,
   move the stop inboard by the gap, move all four long faces
   out by the gap, and extend the start 1 mm behind the tail.
3. For the first pair use station zero and a vertical stop at
   `−AOutboard+18` for the Y-rising rafter and `−180+18` for
   the X-rising rafter. Each fits the existing end pocket.
4. For each middle rafter advance its cheek-cut head 24 mm
   by building with `24√(5/2)` more outboard length and
   translating along N by that amount. Take the V ≥ 27.5
   band out behind `D·p = 45+gap` for the upper shoulder.
   Make a cutter from the same frame, with V spanning
   `−gap` to `27.5+gap`. Keep the part where `D·p ≥ 45−24`.
   Use one tapered vertical side plane on the tenon and
   cutter. Measure w along +Y for an X-rising rafter and +X
   for a Y-rising rafter. At the mouth use `w = station ± 22.5`.
   Keep the lower-w edge parallel to the rafter. Retreat the
   keyed-side edge 10 mm at `D·p = 45−24`. Move both tool
   side planes outward by the normal fit gap. Cut the hip. Measure the wall above
   both mortises along the rafter normal.
5. For the final pair use the second inboard station, a
   relieved cheek plane at `D·p = 30+gap` and a vertical stop at
   `C−52.5+12`. Retain the half outside the cheek and the
   half before the stop. Both cuts leave the square tip
   that enters the post. In stage 8 cut the post with the
   expanded rafter tool limited to `D·p ≥ 30`. This joins the
   seat to the matching hip receiver. Extend the tool to the
   stop plus the gap and raise its ceiling 5 mm. Check that the tip reaches the stop
   and the seat leaves outside post stock on both sides.
6. Return the hip with its two blind mortises, the seated
   post, the unchanged key, and the six rafters ordered by
   station, X first. Verify all placed fits and show four
   rafter tails per side in the step 9 comparison.

## Face boards

1. In `face_boards.go`, implement
   `(*builder).buildFaceBoards(outerPostParams, float64) ([4]*decad.Body, error)`.
   The last input is the fit gap. On each side the inner
   board starts at `firstSeat+22.5+gap` and stops at
   `secondSeat−22.5−gap`. Start the front board from station
   zero and end at `firstSeat−22.5−gap` before trimming the
   end to the hip plane.
2. Use a vertical 14 mm stock section between upslope
   coordinates −56 and −42, with bottom at `160+gap`.
   Start its uncut top above the 5-sun roof line. In each
   occupied bay the roof line is
   `Z = 160−k + (upslope+60)/2 + (55−gap)*√5/2`.
   Use a half-space cutter above this line. Its normal is the
   common rafter section up axis. Use the reference at the outside
   beam face from the rafter construction. Cut only the board.
   For each front board, keep the half-space
   `D·p ≥ 45+gap` to meet the hip cheek, using the outward
   plan normal D from the hip arm construction.
3. Return the two X-rising bay boards first and the two Y-rising
   bay boards second. Verify section, clearance from each beam
   and both neighboring rafters, and the pitched top. Compare all
   four visible boards with step 10.

## Eaves boards

1. In `eaves_boards.go`, implement
   `(*builder).buildEavesBoards(drop, outboard, gap float64) ([2]*decad.Body, error)`.
   Return the X-rising board first. Use the common rafter
   reference R at the outside beam face and the section axes
   along, across and up. The first hip fit lifts the backed
   flank above the common roof plane by `gap*√(81/80)`
   measured along up. Put the board bottom on the plane
   through `R+up*(55+gap+gap*√(81/80))` to clear the higher
   surface by one fit gap.
2. Make the plan frame with axes along and across, so the
   extrusion is along up. From along coordinate
   `−outboard+16` use 105 mm of width along the slope. Extrude
   the board 18 mm along up. For the X-rising board use
   across coordinates −520 to 585. For the Y-rising board
   use −585 to 520 since its across axis points toward −X.
   These form the stocks before the miter cuts.
3. With the outward plan normal D from the hip arm construction,
   retain `D·p ≥ gap/2` for each board. The two vertical miter
   faces must clear each other by exactly the fit gap and carry
   across their full section. Verify the clearance above all
   four rafters per slope and leave the hip nose projecting.
   Compare the completed assembly with page 108.

## Gallery build

1. In `build.go`, expose `Params` with four float64 fields
   `BeamAInboard, BeamBInboard, PostHeight, FitClearance`.
   `DefaultParams() Params` sets 690, 700, 105 and 0.25
   respectively. Before any operations, require a non-nil
   context and document, finite inputs, positive PostHeight,
   a fit gap between 0.2 (inclusive) and 1 (exclusive), and
   both inboard lengths greater than
   `590+15+gap+(52.5+gap)*√2`.
2. `Build(ctx context.Context, doc *decad.Document, p Params) (*Assembly, error)`
   starts the hip fit and three-post frame. Set A's outboard
   run 180, `postAbove` 100, and outer post setback and tenon
   height 60 and 25. Use rafter drop 20, stations 207 and 414,
   hip depth and backing 105 and 9, and hip runs 720 and 720.
   Apply the brace and support at 590 and the shaped tongue at
   inner post center 415. Add the short arms at −207 with
   run 410. Fit the inner post and key at the
   same center and cut its two rear rafter seats. Fit the six
   loose rafters with tail run 410, the four face boards and
   both eaves boards.
   Carry forward the current hip and eaves beams at each step.
3. Return a named `Assembly` containing `BeamA, BeamB, CornerPost,
   OuterPostA, OuterPostB, Brace, HipSupport, Hip, InnerPost, Key`
   as `*decad.Body`, `ShortArms [2]*decad.Body`,
   `Rafters [6]*decad.Body`, `FaceBoards [4]*decad.Body`,
   `EavesBoards [2]*decad.Body`
   and `Sketches []*sketch.Sketch`. Preserve construction order
   for each array. Use root child containers `Eaves Beams`,
   `Base Posts`, `Diagonal Brace`, `Hip Supports` (the short
   and tall posts), `Hip Rafter`, `Hip Key`, `Common Rafters`
   (arms and loose rafters), `Face Boards` and `Eaves Boards`. Assign every
   live part with `Container.AddBody` and return contextual
   errors from construction or organization. Test the entry
   with the default and a second set of inputs, all containers
   and sketches, and clearances between the placed solids.

## Exploded assembly views

Use the [stage views](README.md#assembly) to follow the photographed assembly
sequence. Each guide runs from a timber's separated position to its seat.
The hip carries both short arms as it lowers. The inner post slides along the
hip axis before the transverse key enters the tongue. The end rafters lower
into the beam pockets, and the middle and inboard rafters slide upslope.
The views assume the face boards lower into the bays between the rafters.
Lower the eaves boards onto the rafter crowns.
