# Agent instructions

## Repository purpose

- Maintain and grow a gallery of parametric Decad models for mechanical parts and assemblies,
  including gears, mechanisms, and standard hardware.
- Follow `docs/model-pipeline.md` when adding or changing models.
- Keep construction specifications, Decad Go code, and geometry checks aligned.

## Priorities

- Do the correct thing first; development cost comes after that.
- Make the correct change when one is clear, even when it needs another measurement, a full test run, or image
  regeneration. Do not defer it, and do not ask for permission to do it.
- Never list time, rebuilds, or test runs as the reason against the correct option.
- Ask only when what is correct is unclear.
- Fix a cause where it lives, in this repository or in a dependency (decad, sketch, or another library we own).
  Do not work around it in the model.
  - Decad refuses an operation that should work → fix decad first. Do not change the model to avoid the operation.
  - CI is slow → speed up the core code first, whether it is ours or decad, sketch, or another dependency.
    Do not reorder, split, or skip tests to hide the cost.

## Repository ownership

- Put each model in `models/<name>/`; give it a `README.md`.
- Write each README for a visitor who wants to know what the item is. Keep the owner, design history, test names and
  Decad internals out of it; put engineering detail in `instructions.md` or `docs/`.
- Keep each item's instructions, decad Go construction, build entry point, and geometry checks with that item.
- Put build steps shared by multiple items in repository tooling; do not duplicate them across item directories.
- Reuse another item's construction by reference or import; do not copy its geometry code.
- Treat this repository's decad construction as the source for downstream ports.
- Keep Fusion Python add-in code and its packaging in `fusion360-gear-generator`.

## Pull requests

- Put a change to an item that other items consume (for example `models/fastener`, `features/`, or a reused
  construction) in its own pull request. Do this most of all for a far-reaching change.
- Stack dependent pull requests on it: base each on the shared item's branch, then retarget to `main` once it merges.
- Never mix a shared item's change with a consumer's change. A shared change runs CI for every consumer.
- Put a decad version bump in its own pull request, below any shared-item change that needs it.
- A decad version bump triggers a spur regeneration. Whoever bumps it MUST dispatch a fresh agent to regenerate the spur
  Go code and add the result to the bump PR as its own commit. See
  [Dependency pull requests](docs/dependency-updates.md#dependency-pull-requests).

## Features

- Put a reusable shape that only cuts or adds material on parts other items own in `features/<name>/`, for example
  joinery. Put anything that makes bodies of its own in `models/<name>/`. See [Features](docs/features.md).
- Give each feature a demo build, tests, images, and a `features/README.md` row. Never list a feature in `models/README.md`.
- Apply every rule in this file that says "model" to features too, except the root `README.md` and gallery hero image rules.

## Sketch constraints

- Verify every model Sketch before its geometry is consumed or the build returns.
- Require `Sketch.Verify(ctx)` to report `sketch.FullyConstrained`, `DOF == 0`, no redundant constraints, and no conflicts.
- Test this requirement for every parameter branch and every optional sketch, including bore and tool sketches.
- Anchor each sketch to its intended origin or reference entity.
- Constrain other geometry with geometric and dimensional constraints. Do not fix every computed point to force `DOF == 0`.
- Do not treat a successful `Solve`, a valid profile, or `DOF == 0` alone as proof of full constraint.

## Body containers

- Group similar bodies of every multi-body assembly in named containers. Apply
  [Body containers](docs/model-pipeline.md#body-containers) to every model in the gallery.

## Part marks

- Apply [Look-alike part marks](docs/model-pipeline.md#look-alike-part-marks) to every multi-body model that lists look-alike parts.

## Fasteners

- Sink every bolt head in a pocket in the part it joins, so the head's top face lies flush with the part's face. Nothing stands proud.
- Seat each nut in a hex pocket open to a face, or use any other solution that does not embed the nut, whenever one
  can work. The pocket's flats stop the nut turning, and the tightened bolt holds the nut there. Put the hexagon's
  corners on the nut cavity's circle (radius 2.51 mm for M2) and make it as deep as a nut cavity is high (2.0 mm for
  M2), so the nut ends below the face.
- Embed a nut, in a cavity enclosed on all sides except the bolt hole, only when no other solution exists. Say in the
  model's `steps.md` why none works. Drop the nut in during a print pause.
  Models built before this rule keep their enclosed cavities until their fasteners change.
- In a split shaft or pin, a nut cavity the seam cuts in half counts as enclosed when the halves, clamped by hardware, close it on all sides except the bolt hole. Drop the nut into one half before assembly. See [Split shafts](docs/model-pipeline.md#split-shafts).
- Use the `M2` and `M5` presets of `models/fastener` for M2 and M5 bolts and nuts; reference them, do not copy their
  geometry.
- Add a fastener size only as a preset in `models/fastener/catalog.go` with a cited standard. NEVER invent dimensions.
- Size a head pocket from the head diameter plus 0.3 mm radial clearance. Make it as deep as the head is tall.
- Size a nut cavity as a circle through the nut's corners plus 0.2 mm radial clearance (radius 2.51 mm for M2). Make it as high as the nut is thick plus 0.2 mm on each face (2.0 mm for M2).
- Size the bolt clearance hole from the shank diameter plus 0.3 mm radial clearance (2.6 mm for M2). Keep 1 mm or more of material under a head pocket and around any pocket.
- Pick a standard bolt length from the preset's `Bolt.StandardLengths` (`m2fastener.BoltSize.StandardLengths` for M2). A housing too long for one bolt takes shorter bolts from each end, each into a nut cavity near the end of the middle part, not a custom length.
- The tip of a bolt may stay inside a hole beyond its nut. It must not stand outside a face.
- Test that each head ends flush and each nut sits inside its cavity (bounds), and that no fastener overlaps the parts it passes through.

## Printed parts

- Give every cylinder-like printed shape at least one side that lies flat on the bed. A rod, shackle, pin or disc
  printed on its side takes a flat chord, 0.707 of its radius from its axis, where the round leans 45° from
  vertical. A cylinder standing on a flat end already has one.
- Keep a flat inside the round where the part fits a bore. Bevels tangent to the round stand outside it and eat the
  fit's clearance.
- Where the exterior must stay fully round, split the part into two pieces that each lie flat on the bed, and seat
  them in a socket that holds them in shape once assembled.
- NEVER rely on supports under a round surface. Give it a flat or split it, per the two rules above.
- Keep every downward face steeper than 45° from vertical, in print orientation, a bridge clear of the bed: each point
  of it lies on a straight strand of 6 mm or less whose two ends rest on walls or on surfaces no steeper than 45°. A bolt head or nut pocket that opens to the bed face takes layered bridges over its floor (a slot
  past the hex corners, then a square, then the hole). See `models/disclock` for an example.

## Arbor collars

- Apply [Arbor collars](docs/model-pipeline.md#arbor-collars) to every collar on a printed shaft, arbor or pin, and to
  every printed shaft that carries a part, in every model.

## Verification

- Put new tests in files marked `// CI: isolated-tests` after the package clause.
- Keep only imports and independent `Test...` functions in marked files. Put helpers and shared fixtures in unmarked
  `_test.go` files. NEVER call one test from another or rely on another test's side effects.
- Keep existing unmarked test files on whole-package CI selection until they meet this rule.
- Apply [Part clearances](docs/model-pipeline.md#part-clearances) to every modeled part fit.
- Give every shaft or pin through a purchased bearing zero clearance: its diameter equals the bearing bore. See
  [Part clearances](docs/model-pipeline.md#part-clearances).
- Apply [Surface edge finishing](docs/model-pipeline.md#surface-edge-finishing) to every modeled part.
- Apply [Corners and roots](docs/model-pipeline.md#corners-and-roots) to every printed part: round inside corners and
  stressed roots, and blunt sharp tips.
- Give every separate printed part pressed on a shaft or pin a wall of 1.6 mm or more round its press-fit bore, and
  print each such ring with its axis vertical. A pocket that holds a purchased bearing is exempt. See [Corners and roots](docs/model-pipeline.md#corners-and-roots).
- Apply [Gear train clearances](docs/model-pipeline.md#gear-train-clearances) to every gear pair in a model.
- Apply [Split shafts](docs/model-pipeline.md#split-shafts) to every printed shaft, arbor, axle and pin: hardware, or
  press-fit sockets at both ends of a plain pin, clamp the halves, never glue, and the gallery never models the split.
  A pin that prints whole on a lengthwise bed flat need not be split; Split shafts lists its conditions.
- Apply [Thin pins](docs/model-pipeline.md#thin-pins) to every printed pin, including a pin on a larger body: never
  print a straight cylinder with a radius under 2 mm. Use a cone with a small tip, a split pin or a steel pin.
- Run `python3 scripts/check_repository.py` after changing repository structure.
- Run the affected item's focused build and geometry checks once its build exists.
- Check a reused item through the consuming assembly before claiming the connection works.

## Build status

- Mark every model as built and tested or not built yet, in its README (the line under the title) and in the
  `models/README.md` table. See `docs/adding-models.md`. List a model nobody has built in `UNBUILT` in
  `scripts/check_repository.py`.
- Change a model's status only when the user says someone built and tested it.

## Model images

- Every model README must show the finished product from multiple angles in addition to its hero image.
- For a multi-body assembly, include an exploded view and a table with an image and name for each distinct body.
  See `models/planetarygearbox/README.md` for an example.
- Apply [Exploded views](docs/model-pipeline.md#exploded-views) to every exploded image: large, full-width, every part visible.
- Keep the root README's Models section linked to the `models/README.md` table. List new models in that table.
- Add every new model to `models/README.md` with its description and index image.
- Keep the `models/README.md` rows in alphabetical order by model name. `scripts/check_repository.py` checks it.
- Follow `docs/adding-models.md` for the model's hero and index images.
- Build images from real Decad bodies with `tools/render/`; do not draw substitute geometry.
- Regenerate images in the same change as any geometry change; never leave stale images behind.
- A geometry change includes edits to a model's construction, parameters, defaults, or a reused item or decad version that alters its shape.
- Regenerate the changed model's images in its `images/` directory and check its `README.md` still matches them.
- Regenerate the index image that `models/README.md` shows for the changed model, and check its row still matches.
- Regenerate `docs/images/gallery.png` when the spur gear geometry or the `gallery/hero` scene changes.
  Use the command in `docs/rendering.md` and check the root README's alt text against the image.
- A change to a reused item regenerates the images of every model that consumes it.
