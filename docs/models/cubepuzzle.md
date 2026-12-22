# Cube puzzle

The model in `models/cubepuzzle` constructs a 3 × 3 twisty cube puzzle, 57 mm across: 8 corner, 12 edge and 6 center
pieces that turn on a spherical shell, a printed core (a two-half sphere K, or a spider S), six center stacks of a sleeve
and an M2 bolt and nut, and 54 tiles.

## Construction and API

`Params` holds `Core` (`CoreSphere` or `CoreSpider`), `RadialClearance`, `SideClearance`, `FaceRound`, `InnerRound`,
`CenterInnerRound`, `CenterRadialGap`, `CenterAxialGap` and `TileBead`. `DefaultParams()` returns the defaults of the
README's parameters table. `Params.Validate()` rejects NaN, out-of-range values and an unknown `Core`, and `Params.Derive()`
returns `Dimensions`: the derived radii (`Rout`, `RK`), the tongue half width, the center bore and tube values, the pocket
and tile levels, the joint tilt and blunting radius, the junction margin, the fastener `Sites` of the six centers and two
joints and the placement tables (corner signs, edge directions, center axes). Every error starts with `cubepuzzle: ` and
names the field.

`Build(ctx, doc, params)` returns a `Model` with the 8 `Corners`, 12 `Edges` and 6 `Centers` (each a `Piece` with its
body, its tiles and its direction), six `Stacks` (sleeve, M2 × 18 `Bolt` and `Nut` from `models/fastener`), the two
`CoreHalves`, two `Keys` and the joint bolts and nuts (K core) or the `Spider` (S core), every `Sketches` entry and the
`Dimensions`. The bodies go in the containers `Corners`, `Edges`, `Centers`, `Tiles`, `Sleeves`, `Core Halves` (K) or
`Core` (S), `Keys` (K), `Bolts` and `Nuts`. `BuildSleeve(ctx, doc, params, trim)` builds one sleeve alone for printing, with a
negative `trim` from -0.4 to 0 to tighten a face. Use a document made by `NewDocument()`, which sets the 0.01 chain
tolerance the model needs.

`BuildSlidingEdge(ctx, doc)` returns the revision 5 `SlidingEdge` with `Carrier`, `Cap` and `Tile` in their
print poses. Use `decad/export.STL` or `decad/export.STEP` with a 0.04 mm chord. Print one carrier, one cap and
two tiles per edge. `CarrierPose` and `TilePoses` move the print bodies into the cap's coordinate frame for assembly.
`BuildSlidingCorner(ctx, doc)` returns the revision 1 corner with the same print and assembly fields. Print three
copies of its tile.

The raw blocks are the Decad loop-network recipe (sketch plan rounds, a partial R5 chain fillet, then the R3 fillet over the
visible-face loops). The pieces are Boolean combinations of those blocks, the foot and arm blobs and sphere cutters; the
canonical corner, edge and center are built once and the rest are rotated copies. The three concave junctions
(the corner column root, the edge slab to lobe, and the edge neck to arm) are left sharp in this version and listed in
`models/cubepuzzle/instructions.md`; a later version fillets them when Decad can. The construction, with every dimension,
is in `instructions.md`, and the Decad steps are in `steps.md`. The README's
[Parts and names](../../models/cubepuzzle/README.md#parts-and-names) section names each feature of the printed parts
on numbered diagrams.

## Viewer

The viewer push command lists the default sphere-core assembly as `cubepuzzle`. Use `--list` to see its part names
and groups. The whole cube exceeds the viewer's scene triangle limit. For one scene, load `Corners` with
`--replace`, then append `Tiles`. For the other, replace with `Edges` and append `Centers`, `Sleeves`,
`Core Halves`, `Keys`, `Bolts`, and `Nuts` one group at a time. The command uses a 0.05 mm display chord.

## Build and images

```sh
go test -timeout 90m ./models/cubepuzzle
go -C tools/render run . -model cubepuzzle -shot readme -out ../../models/cubepuzzle/images
```

The package test run takes about an hour on a 6-core machine, because most tests build the whole cube (about a minute
each) for two to five cases; run one test with `-run` to check one thing.
The images come from the `Render images` workflow (see [rendering](../rendering.md)).

The readme shot writes `hero.png`, `index.png`, `assembled-front.png`, `assembled-top.png`, `assembled-bottom.png`,
`turn.png`, `section.png`, `exploded.png`, `exploded-back.png`, `print.png`, `spider.png` and `parts/` images of the corner, edge, center, tile,
sleeve, upper and lower core half, key, spider, M2 × 18 bolt, M2 × 25 bolt and M2 nut. `-shot` also takes `hero`,
`front`, `top`, `bottom`, `turn`, `section`, `exploded`, `exploded-back`, `print` or `spider` alone.
Use `-shot sliding-edge` to render the revision 5 assembled and exploded views and the carrier and cap part images.
Use `-shot sliding-corner` for the corresponding revision 1 corner images.

## Verification

`TestSlidingEdge` and `TestSlidingCorner` check the three print bodies in each set with `VerifyAll` at 0.04 mm.
They also check the containers, print bounds and volumes.

Parameter cases: `DEF` (defaults, K core), `SPIDER` (the S core), `MIN` (every range minimum, no bead), `MAX` (every range
maximum) and `SIDE` (`SideClearance` 0.60, the smallest junction landing margin). `SIDE` runs in the parameter, build,
clearance and corner checks only.

- `params_test.go` checks the defaults, the derived values of each case and that every invalid field is rejected.
- `build_test.go` builds every case: body counts in their containers, solid single-shell bodies with verified meshes,
  fully constrained sketches, and that invalid inputs, a cancelled context and a bad sleeve trim build nothing.
  `volume_internal_test.go` checks the raw blocks against the Decad reference volumes, closed-form volumes of the hemisphere
  blank, sleeve and tile, and regression pins of every final canonical body.
- `clearance_test.go` checks every pair of bodies in the assembled pose against the proven lower bound of its fit class,
  the clamped contacts, the radius bounds against the core and the tile bounds. `fasteners_test.go` checks each head, nut
  and tip against its pocket, that no fastener overlaps its host and the material round every pocket.
- `turn_test.go` turns the +X, +Y and +Z layers at 15° steps and through a continuous quarter turn, and turns each
  center against its own stack and the core.
- `retention_internal_test.go` shows with witness points that each piece is held outward, that the core stops every foot and
  tongue inward, that a tilted pull still hits a neighbour, and that moving inward by less than the gap overlaps nothing.
  `assembly_test.go` sweeps each corner, each edge and each stack along its assembly path, and the last center from outside.
- `corners_test.go` runs `internal/cornercheck` on every printed part in its print orientation against the list in
  `instructions.md`. `print_test.go` checks the overhang of every printed part, its walls and its surface edge finishing.
