# Viewer push rules proposal

Status: the owner has selected these rules. The command and dependency changes below still need implementation.
They cover models and feature demos. The existing construction and geometry rules still apply.

## Build API

Most models already expose `Build(ctx, doc, params)`, a `Params` type, default parameters, and `NewDocument`.
Together these provide a common way to build a model with its default parameters. The return type varies by package:
for example, spur gear returns `*decad.Body`, sevensegment returns `*Model`, and planetary gearbox returns `Gearbox`.
Those results do not provide a uniform way to enumerate bodies and names. Some packages also expose `BuildParts`,
but its result and meaning vary: sevensegment's excludes purchased parts, and a failed call returns no partial result.

Keep `Build` unchanged: its result types differ, and changing the public API would require migrating callers.

## Listing convention

For a multi-body result, add one package function that lists bodies from the existing `Build` result. A small shared
package defines the return type; `Result` below means that package's actual `Build` return type:

`func Bodies(result Result) []viewer.Part`

Here `viewer.Part` contains `Name string`, `Group []string` and `Body *decad.Body`. Each entry contains a body, a
stable non-empty name, and a group path. The body is already in its assembled position
and orientation, in millimetres; the command must not apply placement again. The group path uses the same names and
nesting as the model's body containers; a single-body item may use an empty path. Names identify individual instances,
including repeated bolts and gears. Names are unique across the
item and stable across runs with the same variant. The viewer label includes the item name and part name; the group
path is reported by the command, since the viewer need not preserve container hierarchy.

The list includes purchased parts represented in the assembly and each actual body once. It excludes construction
tools, extra poses and intermediate bodies. For `Build` returning `*decad.Body`, the generic command wraps that body
with the model name and an empty group: no model code is needed. Reuse existing part lists where possible, such as
planetary gearbox's `Parts()`. Do not copy geometry into the listing function.

`Parts` is not a uniform name for this function: five packages declare a package-level `Parts` type, so Go forbids
a package-level function of the same name. A method `Parts()` also conflicts with the embedded `Parts` field on
those packages' `Model` results, and with `disclockcoupon.Kit.Parts`. Planetary gearbox already has a `Parts()`
method, but it returns its own `[]Part`, which does not satisfy an interface returning `[]viewer.Part`. `BuildParts`
is a different identifier and does not itself collide. `Bodies(result)` avoids these existing names and leaves
concrete results and callers intact. The inventory found no package-level `Bodies` function or type in model code.
If a future package already uses `Bodies`, rename that declaration or introduce a documented package adapter; do not
silently choose a different convention for that model.

The function describes the default assembly, not every parameter combination. A model may expose named variants
later; until then, default parameters and the resulting pose are documented in its package. `Bodies` does not
change the model's public `Build` contract or its physical build status.

## Generic command

Add `go run ./tools/viewer-push <model>` with `--part <name>` repeatable, `--group <path>`, `--url <url>`,
`--ctl <path>`, `--parts-only`, and `--replace`. The item name selects `models/<name>`; an explicit feature selector selects
`features/<name>`. With no part or group filter, attempt every entry in list order. Reject unknown names and empty
matches before loading anything. The command accepts a URL and token using the viewer CLI's existing configuration,
including `DECAD_VIEWER_TOKEN`; never print the token. The viewer must be open and connected. The local viewer how-to
describes the current host and token file; neither belongs in this repository.

Go cannot import a package from a runtime string. The command validates the item path against the repository tree,
then inspects its exported signatures and writes a small temporary Go entry point under `.tmp/`. The entry point
imports the package, calls its `NewDocument`, default-parameter function and `Build`, then calls `Bodies` for
multi-body results. It wraps a `*decad.Body` result directly. Run it with the current checkout's module, so an
uncommitted model can opt in without editing a central registry. Remove the temporary entry point after use. Report
unsupported signatures, import or compilation errors before any load. Packages without these entry points need a
small adapter before they can use the command; do not assume every existing package has the common convention.

Build the model once, then encode and upload each selected listed body independently. If `Build` fails, report its
error and send no bodies; this convention cannot recover independent parts from an all-or-nothing build. With
`--parts-only`, use an existing `BuildParts` and a listing function for its result; reject the flag when either is
unavailable. Reuse `Bodies` if the result types match; otherwise expose `BodiesOnly` with the same return type.
State what the parts-only result omits and report its errors. Do not assume it recovers bodies after a failure.
Continue after each
mesh, encode or upload failure and report the part's name, group, outcome and error. Exit nonzero if any selected
part fails or no part loads; report how many loaded and failed. Do not count an encoded part as loaded. Cancellation
stops remaining work and returns a failure.

## Unverified bodies and display meshes

Use DCS5 display meshes for interactive pushes, including large bodies that make STEP exceed the upload limit.
The viewer should show the current body without requiring a successful body verification. Existing non-test model
code does not call body `Verify` or `VerifyAll`; builders do verify sketches, and this proposal does not skip those
checks. A body that cannot be built or tessellated still cannot be displayed.

The gallery pins decad `46b13c4e9e75`, which has no `bodywire.WriteDisplay`; the viewer pins `cd38d3e3c354`, which
has it. The gallery must first bump decad to a revision containing the required writer and its unverified option.
Put the bump in its own PR. Follow [Decad dependency updates](dependency-updates.md) and the
[model pipeline](model-pipeline.md#3-emit-go-from-the-checked-steps): the module change invalidates the spur
generation record and requires a fresh emission and record. The signature-bundle fix is gallery PR #587.

The viewer's current decad `bodywire.WriteDisplay` requires a solid body and `VerifyAll`. Consequently it cannot send an
unverified or non-solid in-progress body even when the viewer could draw its mesh. This is a prerequisite, not a
gallery workaround. Change decad to offer an explicit display-only option that skips body verification, accepts the
body kinds that can be tessellated, and marks the record as unverified. The viewer must read that mark and visibly
label the body `unverified`; it must not present the mesh as a verified solid. Coordinate record compatibility with
decad and the viewer, and test the real writer through the real viewer. A current viewer may reject the new record:
report that error and require the compatible viewer instead of silently dropping the mark.

Use this opt-in writer option for viewer pushes. Estimate the decad option, record and tests at 100–250 lines and viewer decoding, label and tests at
50–150 lines; these are unmeasured ranges and depend on the record compatibility design. The gallery command and
adapters depend on those changes for unverified bodies.

Tessellate the real placed body, preserve its name and the writer's boundary bound, and report the chosen mesh
tolerance. DCS5 has fixed facets and mesh-derived readings; it does not preserve analytic face and edge identities.
It is for inspection, not a replacement for the model or its geometry checks. Report a tessellation failure rather
than substituting geometry or silently relaxing tolerance.

Respect the viewer's current remote limits: 32 MiB input and 128 MiB decoded per upload, 128 bodies and 2,000,000
triangles per resulting scene, and 200,000 triangles per body. Check encoded size and triangle counts before upload;
report an oversized part and continue. Upload one body per request so one failed body does not reject its neighbours.
Check scene capacity where the viewer reports it, and treat the viewer's response as authoritative if another client
changes the scene. Do not split a single body into misleading parts or automatically reduce mesh quality to fit.

Append by default, including the first successful upload, so an interactive push preserves the open scene. Repeated
pushes therefore add duplicates; the user can remove them in the viewer. `--replace` replaces the scene with the first
successful part, then appends later parts. Prepare that first part before replacing; if no part is ready, leave the
scene unchanged. Report that a later failure leaves the successfully loaded subset in place. Do not clear the scene
separately. A rejected load leaves the previous scene in place.

## In-progress work

An in-progress package opts in once its default `Build` can return at least one real body. A single-body result needs
no listing function; a multi-body result lists the available bodies with names, groups and assembled placement.
Document missing parts in the model's work notes. An existing `BuildParts` may provide a documented partial view
when available, but a failed all-or-nothing build produces no view. A model does not need a finished assembly, images,
or physical build to use this command. The package must compile in the current worktree. Report a compiler error
rather than sending stale output. Viewer access does not waive the normal rules for merging a model.

## Adoption and checks

First land the decad and viewer changes for marked unverified display meshes, each in its owning repository. Prove
one real in-progress body through the real writer and viewer before expanding the gallery implementation. Then
implement the shared type and command. Prove one real single-body model through the actual viewer decoder,
then one assembly with repeated parts and one in-progress model. Test real producer output through
the real viewer consumer, including placement, names, append, replacement, limits and failure reporting. Migrate
existing packages incrementally, retaining their public builders. The planetary gearbox already lists names, groups
and bodies; sevensegment has placed part fields and container filing, but its whole builder returns no partial result
on failure. A single-body spur gear needs no new model code. Feature demos follow the same convention.

After adoption, a repository check enumerates model and feature directories and verifies that each has the exported
function with the shared signature for multi-body results, or a single-body result; compile generated entry points to
catch signature drift. A focused test for each listing checks non-empty unique names, valid group paths, non-nil
bodies, default placement and the expected body set against the model's own assembly. Test build failure separately
from independent mesh and upload failures. CI gates these checks for
adopted items; maintain an explicit temporary migration list and fail on new unlisted omissions. Remove the list when
migration ends. The command enforces filters, per-part errors, append behavior and upload limits at runtime.

These checks enforce the signature, inventory, placement assertions and command behavior. Reusing construction,
choosing useful names and documenting missing work are review rules: a signature check cannot prove them. Estimates
are planning ranges, not measurements: roughly 250–500 lines for the generic command and shared type, plus tests;
zero model lines for a compatible single-body builder, about 10–30 lines for a simple list and 30–150 or more for an
assembly. Packages outside the common build convention need additional adapter work. Measure against the first real
assembly before setting a schedule.

## Decisions

- Keep `Build` unchanged and list multi-body results with `Bodies(result Result) []viewer.Part`.
- Use existing `Build` and, where available, `BuildParts` for partial views.
- Use DCS5 display meshes with a decad writer option that marks unverified bodies; the viewer labels them `unverified`.
- Migrate existing items using a temporary list that prevents new omissions.
