# Cube puzzle

**Build status:** Not built yet.

![A 3 x 3 twisty cube puzzle with its top layer turned 30 degrees](images/hero.png)

A 3 × 3 twisty cube puzzle, 57 mm across (19 mm per layer), printed in PLA. Eight corner pieces, twelve edge pieces and
six center pieces turn on a concentric spherical shell around one printed core. Fifty-four colored tiles press into
pockets in the faces. The only metal is M2 bolts and nuts from [`models/fastener`](../fastener/): six M2 × 18 bolts and
six nuts hold the centers, and a sphere core adds two M2 × 25 bolts and two nuts. There are no springs and no glue.

The model keeps the proportions of an existing printed cube: flat-sided blocks, R3 rounds on the visible faces,
R5 inner rounds on corners and edges, R6 on centers, and concentric spherical bearing shells. It fixes what that cube
got wrong: an asymmetric corner foot that hit a center stem in a layer turn, a mushroom center head that could not
pass the tongue opening, about 1.4 mm of radial slop with no inward stop, no assembly order, and loose tiles.

**Clearance adjustment:** Mixed. Radial and side clearances are parameters (0.45 mm by default, a Regular fit). The
center fits use 0.25 mm by default (a Tight fit). The tiles press into their pockets with 0.05 mm per side. The bolts and nuts keep
their nominal size.

## How it works

![The cube from the front](images/assembled-front.png)

Every piece is a block with a spherical underside. The corner has a foot that reaches in under the layer, and the edge
has a tongue arm. The feet and arms form a shell from 21.0 to 23.05 mm radius. Its inner face runs 0.45 mm above the core's
20.55 mm bearing sphere, and the block undersides, at 23.5 mm, run 0.45 mm above its outer face. So the neighbouring pieces
hold each piece outward (a corner is held by the edges' lobes, an edge by the center's cap), and with the K core the
sphere stops every foot and tongue inward. The centers sit on sleeves that bolt to the core, and each center turns on its
sleeve. The moves X, Y and Z each turn one outer layer, and a middle slice is the same as turning the whole cube and then
both outer layers back.

![The cube from above](images/assembled-top.png)

![The cube from below](images/assembled-bottom.png)

The top layer turned 30° (the hero image above) and the right layer turned 45° show the feet and tongues passing the
neighbouring pieces. The tests turn each layer through a full quarter and check that no two pieces come closer than 0.30 mm at any
angle, and that a turning center keeps 0.20 mm from its own stack and the core.

![The right layer turned 45 degrees](images/turn.png)

A cut through the Z and X axes shows the core, the sleeves, bolts and nuts, and the feet and tongues on the shell.

![The cube cut through the Z and X axes](images/section.png)

## Exploded

From the core outward: the two core halves, split along the seam; along each of the six axes the M2 nut, the sleeve, the
center, the center's tile and the M2 × 18 bolt; the 8 corners and the 12 edges, each with its tiles pushed further out;
the two location keys; and the two M2 × 25 joint bolts and their nuts. The picture shows the parts apart, not the order of
assembly; the assembly steps below give the order.

![The cube pulled apart, in assembly order: the lower and upper core halves, the two keys, the two M2 × 25 joint nuts and bolts, along each of the six axes an M2 nut, a sleeve, a center and an M2 × 18 bolt, then the 8 corners and 12 edges, and last the 54 tiles](images/exploded.png)

Some parts hide behind the core and the pieces from this side, so the same layout from the opposite octant shows them: the
bottom stack, the left and rear centers with their tiles and bolts, the lower key and the first joint nut.

![The cube pulled apart as above, seen from below, behind and to the left: the bottom stack of nut, sleeve, center, tile and M2 × 18 bolt, the left and rear centers with their tiles, sleeves and bolts, the lower key, the joint nuts, and the corners and edges with their tiles](images/exploded-back.png)

## Parts

| Image | Name | Count | Print orientation | Supports |
| --- | --- | ---: | --- | --- |
| ![Corner](images/parts/corner.png) | Corner piece | 8 | One visible face on the bed | Build plate only, under the foot's outer sphere |
| ![Edge](images/parts/edge.png) | Edge piece | 12 | One visible face on the bed | Build plate only, under the arm's outer sphere |
| ![Center](images/parts/center.png) | Center piece | 6 | Visible face on the bed | None |
| ![Tile](images/parts/tile.png) | Tile | 54 | Visible face on the bed | None |
| ![Sleeve](images/parts/sleeve.png) | Center sleeve | 6 | Flange top on the bed | None |
| ![Upper half](images/parts/upper-hemisphere.png) | Core half, upper (K core) | 1 | Seam face on the bed | None |
| ![Lower half](images/parts/lower-hemisphere.png) | Core half, lower (K core) | 1 | Seam face on the bed | None |
| ![Key](images/parts/key.png) | Location key (K core) | 2 | Standing on its 6 × 3 face | None |
| ![Spider](images/parts/spider.png) | Spider (S core, instead of the halves and keys) | 1 | Lower seat on the bed | None |
| ![M2 × 18 bolt](images/parts/m2x18.png) | M2 × 18 socket head cap screw ([`models/fastener`](../fastener/)) | 6 | Bought | |
| ![M2 × 25 bolt](images/parts/m2x25.png) | M2 × 25 socket head cap screw (K core) | 2 | Bought | |
| ![M2 nut](images/parts/m2-nut.png) | M2 hex nut | 8 (K) or 6 (S) | Bought | |

![One of each printed part in its print orientation](images/print.png)

## Bill of materials

- 6 × M2 × 18 socket head cap screw and 6 × M2 hex nut for the centers.
- K core only: 2 × M2 × 25 socket head cap screw and 2 × M2 hex nut for the joint, so 8 of each nut in all.
- Printed: 8 corners, 12 edges, 6 centers, 54 tiles, 6 sleeves, and either 2 core halves with 2 keys (K) or 1 spider (S).

## Printing

- Material PLA, nozzle 0.4 mm. Print the core halves and every piece with a spherical face at 0.08 to 0.10 mm layers.
- Supports only on the foot and arm outer spheres of corners and edges, from the build plate; nothing else needs any.
  The sphere faces that slide against each other (the underside of every piece and the inner face of the feet and arms)
  face up and print without support.
- Core halves, K core: pause the print after the last layer whose top lies at 12.72 to 12.8 mm above the bed and drop the
  ±Z nut into its cavity, then resume. The cavity is enclosed on every side but the bolt hole, so the nut cannot be added
  later. The roof's R0.5 round narrows each hex flat by 0.10 mm at 12.8 mm (opening 4.147 mm across flats) and by 0.20 mm at
  12.9 mm (3.947 mm, under the nut's 4.0 mm), so the nut would no longer fit; that is why the pause is not at the 13.0 mm
  roof. The nut rests about 0.12 mm up on the floor round, so its top sits at about 12.72 mm, and a layer paused below
  12.72 mm would leave the nut standing proud of the print.
- The tiles are a press fit: each has a snap bead that clicks into a groove in its pocket. Pry a tile out at the small V
  groove between its chamfer and the pocket wall.

## Assembly

**K core (default).**

1. Print both halves. At each print pause, drop that half's ±Z nut into its cavity.
2. Drop the ±X and ±Y nuts into the lower half's seam grooves, and the two keys into the lower half's pockets.
3. Close the halves. Fit both joint nuts in the lower counterbore pockets, pass both M2 × 25 bolts from the upper side
   and tighten them snug. Do this before any stack, because the joint bolts' axis passes through the ±Z center's space.
4. Mount all six stacks backed out 5.5 mm: fit a center on its sleeve, pass an M2 × 18 through the sleeve and thread it
   about 4 turns into the nut.
5. Place all 8 corners, each straight in along its diagonal.
6. Place all 12 edges, each straight in along its bisector.
7. Drive each stack home, straight in by 5.5 mm, and tighten snug. The sleeve stops the bolt, and the center keeps 0.50 mm
   of axial play.
8. Press in the 54 tiles.

**S core.** Slide the six nuts into the spider's keyhole slots, then do steps 4 to 8.

![The spider core with its six stacks](images/spider.png)

## Disassembly

Disassembly is the reverse of steps 4 to 8.

1. Pry out the six center tiles at their chamfer grooves.
2. Back out all six stacks: unscrew each center bolt 5.5 mm (about 14 turns, with about 4 left in the nut) and pull its
   center out until the sleeve meets the bolt head.
3. Remove all 12 edges, each straight out along its bisector.
4. Remove all 8 corners, each straight out along its diagonal.
5. Unscrew the six bolts fully and lift off the stacks. With the K core, every nut stays captured in the closed core.

**S core nut shake-out.** Unscrew an S center bolt fully only after step 4 of the disassembly, with the spider held with
the slot up over a tray, so the freed nut stays in its slot or drops onto the tray. If a nut comes loose with the pieces
in place, lift out that face's stack, turn the open face down and shake the cube until the nut falls out through the
opening. Refit it in its slot by taking the cube apart as above.

## Tuning

- **Radial play.** `RadialClearance` sets both the gap between a piece's feet or arms and the core and the gap between a
  piece's underside and the shell below it. With the K core the radial play is twice that, 0.9 mm by default and 1.2 mm
  at most. Reprint the core and the pieces at a larger value to loosen the whole cube.
- **Center tension, one face.** Print that face's sleeve with `BuildSleeve` at a negative trim, from -0.1 to -0.4 mm. It
  shortens the center's axial play by that much and tightens the face. To change one face's sleeve, lift that stack out
  straight (single-face service). With the K core, unscrew its bolt fully and its nut stays captured. With the S core, back
  the bolt out 5.5 mm only, because unscrewing it fully frees the nut (see the shake-out step).
- **Center fits.** `CenterRadialGap` and `CenterAxialGap` set the center's gaps on its sleeve (0.25 to 0.40 mm).
- **Tile grip.** `TileBead` sets the height of the snap bead, 0.12 mm by default; 0 gives a plain press fit.

## Core choice

`Core` is `CoreSphere` (the K core, default) or `CoreSpider` (the S core). K is two printed halves joined by two bolts, a
bearing sphere that the feet and tongues slide over and that stops every piece inward; its nuts stay captured in the closed
core. S is one printed bicone with flats that seat the sleeves, printed on one face with no pause. It leaves 4.2 mm between
the spider and the pieces, so it does not stop them inward, and its nuts are loose in open slots, so take the care in the
shake-out step above. The pieces, the stacks and the tiles are the same for both.

## Junction rounds not built yet

The three concave junctions where the corner's column rises from its foot, where the edge's tongue meets its lobe and where
the tongue meets its arm are sharp in this version, and each is listed in `instructions.md` under "Retained sharp
corners". A later version rounds them (0.5, 0.5 and 0.85 mm) when Decad can fillet those edges.

## Parameters

| Parameter | Default | Range | Meaning |
| --- | ---: | --- | --- |
| `Core` | `CoreSphere` | `CoreSphere`, `CoreSpider` | The core: sphere bearing core K or printed spider S. |
| `RadialClearance` | 0.45 mm | 0.45 to 0.60 | Gap between pieces and the core, and between a piece's underside and the shell below it. |
| `SideClearance` | 0.45 mm | 0.45 to 0.60 | Gap between a foot and a tongue at their sides. |
| `FaceRound` | 3.0 mm | 2.5 to 3.0 | R of the visible-face rounds. |
| `InnerRound` | 5.0 mm | 5.0 to 6.0, or `FaceRound` + 3 if smaller | R of the corner and edge inner rounds. |
| `CenterInnerRound` | 6.0 mm | `FaceRound` + 1 to `FaceRound` + 3 | R of the center's plan rounds. |
| `CenterRadialGap` | 0.25 mm | 0.25 to 0.40 | Radial gap between a center's bore and its sleeve. |
| `CenterAxialGap` | 0.25 mm | 0.25 to 0.40 | Axial gap at each end of a center on its sleeve. |
| `TileBead` | 0.12 mm | 0 to 0.20 | Height of the tile's snap bead; 0 is a plain press fit. |

Build fails with an error that names the parameter when a value is outside its range.

See [instructions.md](instructions.md) for the construction, [steps.md](steps.md) for the Decad steps and
[docs/models/cubepuzzle.md](../../docs/models/cubepuzzle.md) for the Go API and the checks.
