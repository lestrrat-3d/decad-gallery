# Bear trap toy jaw

`beartrap.BuildJaw` builds a ring, two pivot barrels and 11 approximate teeth in a
caller-provided Decad document. It panics if construction or verification fails. The tooth profile approximates
a sampled reference section. The full barrel transition, spring placement and assembly fit are unverified.

`beartrap.BuildPair` returns two posed jaws with 8.5 mm barrel spacing. The reference pose
has overlapping teeth; the shown 10.5° opened pose is not a proven closed limit.

Run `go test ./models/beartrap` to verify the ring, barrel sections, bores, tooth and gap sections, and joined body.
