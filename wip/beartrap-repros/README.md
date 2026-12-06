# Bear trap exploration and Decad refusals

State: local handoff, not a finished model. This directory preserves exploratory code and original diagnostic
logs for the worker who resumes the toy after Decad fixes. No model, verified assembly, render, PR, or physical
safety test is complete. The source and logs are not reference-file derivatives.

The current viewer study exports the rounded jaw, the cup, and a 64 mm base with square post roots. Run
`bash wip/beartrap-repros/push-viewer.sh` with the viewer tab online. Its final scene contains three bodies;
it is a parts study, not a verified assembly. The square post roots are an open item. The rounded jaw's corner
check reports one 144.3-degree tip at (-1.35, 87.50, 3.50), compared with three earlier findings. VerifyAll
passes at 0.05 mm for all three bodies.

The intended jaw is a 6 mm thick semicircular ring with round teeth joined to it, 3 mm concave tooth-root
fillets, and finished edges. The intended base is a single printed body with attached supports and 2 mm root
rounds. The 60 mm wide base in the first support probe makes the rounds meet its side faces; the final base
must be at least 64 mm wide and the real fit must be checked. The spring, its captive ends, pivot retention,
latch, motion, jaw stops, and safety clearances require a complete design and assembly verification.

Earlier exploratory alternatives, including an outline drawn in one sketch, socketed posts, coaxial flat jaws,
and separate stacked retainers, were used to investigate the evaluator. They are not approved as remedies for
Decad failures. None has been established as unambiguously better as a toy when Decad effort is ignored.
Keep the intended construction unless a future comparison establishes a concrete independent advantage.
The wider base is a correction to clear its post-root rounds, not a workaround. A smaller spring's envelope
is better for assembly but its higher preliminary stress leaves no unambiguous choice; no spring is selected.

Each directory below contains the real Go construction and its original `error.log`, unless stated otherwise.
The precise, complete error including selector details is in that log. Run a reproducer from the worktree root
using the command below, replacing `CASE` by the directory name. The rotated and sequential sources were
reconstructed from the original probes and rerun; they returned the same error. The base-revolved and
jaw-inclined sources were restored to the failing tolerances and also rerun with the same error. Some probes
represent candidate constructions or diagnostic alternatives, rather than a chosen design. A mesh-bound
refusal means the requested tolerance cannot be met by the held faceted body; it does not alone establish
that the geometry is invalid.

```sh
systemd-run --user --scope -p CPUQuota=600% -p MemoryMax=3G -p MemorySwapMax=0 \
  nice -n 10 env GOMAXPROCS=4 go run -p 1 ./wip/beartrap-repros/CASE
```

1. `jaw-original`: Union a circular tooth with the annular jaw, then fillet both roots at R3. The fillet refuses
   because `loop 0 walk 4 ... is consumed by its corner setbacks; merging the rewrites there is not supported`.
   The short arc crosses the circle seam. `error.log` has the exact endpoints and full selector.
2. `jaw-rotated`: Rotate the tooth sketch and perform the same union and root fillet. Decad refuses because
   `this body's section carries a proven displacement of 1.7337224847230961e-12 mm from the one its construction denotes`.
3. `jaw-sequential`: Join seven round teeth successively to the jaw. The third union fails at tooth -20 degrees:
   `two operand facets overlap in one plane — the exact predicates cannot classify a tangent contact`.
4. `jaw-chamfer`: Join seven teeth, fillet their fourteen roots R3, then chamfer both caps by 0.5 mm. The
   chamfer refuses because `this body's section carries a proven displacement of 3.0693587817906254e-13 mm
   from the one its construction denotes`. The complete selected-edge error is in the log.
5. `base-root`: Join the post bodies to the base and fillet all post roots by 2 mm. Decad refuses with
   `two selected edges share a corner`. This first probe's 60 mm base is too narrow for the final design;
   the support rounds must clear the side faces on a base at least 64 mm wide.
6. `base-revolved`: Union eight smoothly revolved post roots with a 120 mm base and verify at 0.05 mm.
   Decad refuses: `requested tolerance 0.05 mm is below the faceted body's minimum mesh bound
   0.10063604102114634 mm`. The exact complete error is in the log. This is an exploratory construction,
   not proof that a revolved post is preferable to the intended attached support.
7. `cup-coplanar`: Union the spring cage's C wall to its base disk with a 0.1 mm overlap. Decad refuses
   because `the operands' held facets come within the chord tolerance without provably interpenetrating deeper
   than it`. The thin overlap may itself be a poor Boolean input; this log does not prove a kernel defect.
8. `cup-join`: Union a partially revolved cage wall with rounded inner root to its full back disk. Decad
   reports `join C wall and full back disk: decad: union boolean: boolean operation failed: the rounded
   boundary does not close`.
9. `cup-sector`: Revolve the rounded cup section, subtract a wall sector and verify at 0.05 mm. Decad
   reports a faceted body's minimum mesh bound of `0.3719375287132993 mm` and refuses the requested tolerance.
10. `jaw-pivot`: Cut the transverse pivot bore through the finished jaw and request a 0.001 mm mesh. Decad
    reports a faceted body's minimum mesh bound of `0.017675589018649795 mm` and refuses the request.
11. `jaw-inclined`: Cut an inclined, rounded blind spring-leg socket in the jaw tab and request 0.02 mm.
    Decad reports a faceted body's minimum mesh bound of `0.02804202404209944 mm` and refuses the request.
12. `jaw-groove`: Cut a rounded blind groove after the transverse bore and request 0.001 mm. Decad reports
    a faceted body's minimum mesh bound of `0.01810248867235988 mm`. The bore already made the prior body
    faceted, so this does not isolate the groove as the cause. The groove was an alternative, not an approved
    replacement for the intended spring-leg socket.
13. `jaw-arm-chain`: Union the spring anchor arm to the finished jaw. Decad refuses because the first
    operand's mesh bound `0.006277047458750316 mm` is coarser than the pair's chord tolerance
    `0.003936151317824201 mm`. The full error and evaluator guidance are in the log.
14. `jaw-arm-early`: Join the same spring arm before edge finishing. The union succeeds, but chamfering the
    80 selected edges refuses because `no retained blend class reads selected edge[2]: an edge between a
    retained cylinder and a retained plane`. The log contains the complete selector and error.
    The current reproducer applies the 1.5 mm fillet to the five-edge chain, skips the cap chamfer, and exports
    the pivot-bored jaw after `VerifyAll` at 0.05 mm.
15. `cup-keyed`: Build a separate keyed C wall as an alternative cage and verify at 0.001 mm. Decad reports
    a faceted body's minimum mesh bound of `0.0033973896603617555 mm` and refuses the request. This separate
    wall and its unfinished key roots are not the chosen cage.
16. `gate-intersection`: Check an exploratory latch gate against its capture geometry using Boolean
    intersection at 8 degrees. Decad refuses because the first operand's mesh bound
    `0.014712564588883691 mm` is coarser than the pair's chord tolerance `0.003971728459979479 mm`.
    This is a failed verification operation, not proof of contact or a completed latch design.

The `assembly` and `flat-study` directories preserve incomplete exploratory layouts, not accepted product
geometry. Earlier selectors that matched the wrong number of edges, unconstrained sketches, and invalid
profiles were probe errors and are not claimed as Decad defects. Some original scratch files and output remain
in the ignored worktree `.tmp/`; reference files and reference images are intentionally not in this commit.

The preliminary bare jaw gap and estimated spring force must be recalculated on the final assembly. Actual
closing force, durability, assembly, and print behavior remain unverified until a real print is tested. Resume
with Decad fixes, then build the intended assembly through verification and rendering before proposing a PR.
