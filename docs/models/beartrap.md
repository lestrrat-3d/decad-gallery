# Bear trap toy jaw

`beartrap.BuildJaw` builds the reference-sized ring, two mirrored pivot barrels and 22 approximate teeth in a
caller-provided Decad document. It panics if construction or verification fails. The tooth profile approximates
a sampled reference section. The full barrel transition, spring placement and assembly fit are unverified.

Run `go test ./models/beartrap` to verify the ring, barrel sections, bores, tooth and gap sections, and joined body.
