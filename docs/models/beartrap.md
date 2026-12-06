# Bear trap toy jaw

`beartrap.BuildJaw` builds the reference-sized ring and one measured pivot barrel in a caller-provided Decad
document. It panics if construction or verification fails. The result has no teeth or second end; the full
three-dimensional transition, spring placement and assembly fit are unverified.

Run `go test ./models/beartrap` to verify the ring, barrel sections, bore and joined body.
