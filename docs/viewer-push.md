# Viewer push rules proposal

Status: proposal. These rules and the command below do not exist yet. They need owner approval and implementation.
They cover models and feature demos. The existing construction and geometry rules still apply.

## Model convention

Each item exposes one `ViewerParts` function from its Go package. A small shared package defines the return type:

`func ViewerParts() []viewer.Part`

Each entry has a stable, non-empty name, a group path, and a build function. The build function takes a context and a
document and returns one `*decad.Body` or an error. It builds the default variant in its assembled position and
orientation, in millimetres, with placement applied exactly once. It must not return a partially constructed body on
error. The group path uses the same names and nesting as the model's body containers; a single-body item may use an
empty path. Names identify individual instances, including repeated bolts and gears. Names are unique across the
item and stable across runs with the same variant. The viewer label includes the item name and part name; the group
path is reported by the command, since the viewer need not preserve container hierarchy.

The list includes purchased parts represented in the assembly and each actual body once. It excludes construction
tools, extra poses and intermediate bodies. Builders may share prerequisite work, but a failed part must not prevent
an independent part from being attempted. A part whose prerequisite failed reports that failure under its own name.
Reuse existing construction and placement functions; do not copy geometry into the viewer adapter. Where a current
all-or-nothing builder cannot provide partial results, expose its existing construction steps through the adapter or
refactor the builder; never claim partial recovery from a failed whole-assembly call.

The function describes the default assembly, not every parameter combination. A model may expose named variants
later; until then, default parameters and the resulting pose are documented in its package. `ViewerParts` does not
change the model's public `Build` contract or its physical build status.

## Generic command

Add `go run ./tools/viewer-push <model>` with `--part <name>` repeatable, `--group <path>`, `--url <url>`,
`--ctl <path>`, and `--replace`. The item name selects `models/<name>`; an explicit feature selector selects
`features/<name>`. With no part or group filter, attempt every entry in list order. Reject unknown names and empty
matches before loading anything. The command accepts a URL and token using the viewer CLI's existing configuration,
including `DECAD_VIEWER_TOKEN`; never print the token. The viewer must be open and connected. The local viewer how-to
describes the current host and token file; neither belongs in this repository.

Go cannot import a package from a runtime string. The command validates the item path against the repository tree,
then writes a small temporary Go entry point under `.tmp/` that imports that package and calls `ViewerParts` through
the shared type. Run it with the current checkout's module, so an uncommitted model can opt in without editing a
central registry. Remove the temporary entry point after use. Report import or compilation errors before any load.

Build and encode each selected part independently. Continue after build, mesh, encode or upload failures, and report
each part's name, group, outcome and error. Exit nonzero if any selected part fails or no part loads; report how many
loaded and failed. Do not silently omit a failed part or count a merely encoded part as loaded. Cancellation stops
remaining work and returns a failure. A part may depend on another's construction, but only successful returned
bodies are sent.

Use decad's DCS5 display mesh writer for interactive pushes, including large bodies that make STEP exceed the upload
limit. Tessellate the real placed body, preserve its name and the writer's boundary bound, and report the chosen mesh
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

An in-progress package opts in as soon as it has one real body builder: expose `ViewerParts` with that part's stable
name, group and assembled placement. List only parts that have builders; document missing parts in the model's work
notes. A model does not need a finished assembly, images, or physical build to use this command. The adapter must
compile in the current worktree. A broken package cannot be imported; report the compiler error rather than sending
stale output. Viewer access does not waive the normal rules for merging a model.

## Adoption and checks

Implement the shared type and command first. Prove one real single-body model through the actual viewer decoder,
then one assembly with repeated parts and one partially failing in-progress model. Test real producer output through
the real viewer consumer, including placement, names, append, replacement, limits and failure reporting. Migrate
existing packages incrementally, retaining their public builders. The planetary gearbox already lists names, groups
and bodies; sevensegment has placed part fields and container filing, but its whole builder returns no partial result
on failure. A single-body spur gear needs only a wrapper around its builder. Feature demos follow the same convention.

After adoption, a repository check enumerates model and feature directories and verifies that each has the exported
function with the shared signature; compile the adapters to catch signature drift. A focused test for each adapter
checks non-empty unique names, valid group paths, non-nil builders, default placement and the expected body set against
the model's own assembly. Exercise independent successes after a controlled part failure. CI gates these checks for
adopted items; maintain an explicit temporary migration list and fail on new unlisted omissions. Remove the list when
migration ends. The command enforces filters, per-part errors, append behavior and upload limits at runtime.

These checks enforce the signature, inventory, placement assertions and command behavior. Reusing construction,
choosing useful names and documenting missing work are review rules: a signature check cannot prove them. Estimates
are planning ranges, not measurements: roughly 300–600 lines for the generic command and shared type, plus tests;
about 10–30 lines for a simple model adapter and 50–200 or more for an assembly. Refactoring an all-or-nothing
builder and its tests can cost more. Measure against the first real assembly before setting a schedule.

## Owner decisions

1. **Partial assemblies.** Recommend independent part builders: they allow successful parts to reach the viewer after
   a failure, but some existing assemblies need refactoring. Alternatively expose only whole builds: adapters are
   smaller, but one failed body prevents the entire assembly from appearing.
2. **Default format.** Recommend DCS5: it avoids large STEP uploads and gives bounded display meshes, but readings and
   selection use mesh facets. Alternatively prefer STEP where it fits: analytic identities can survive, but exports
   may exceed limits and need a fallback. The format choice does not change source geometry.
3. **Migration gate.** Recommend an explicit temporary migration list: new omissions fail immediately while existing
   models migrate, but the list needs maintenance. Alternatively require every adapter in one change: the rule takes
   effect everywhere at once, but the initial change spans every model and may require builder refactors.
