# Bear trap toy parts

The `beartrap.BuildBase`, `beartrap.BuildJaw`, and `beartrap.BuildCup` functions build exploratory bodies in a
caller-provided Decad document. The functions panic if construction or verification fails. The parts are not
a verified assembly.

The current jaw is an earlier study whose teeth differ in direction from the reference. Its replacement is
in progress. The current base and cup bores do not fit the reference jaw's 10 mm pivots; their spring interface
and assembly fit are not established.

Run `go test ./models/beartrap` to build all three parts and check their sketches and meshes. The jaw's corner
check reports one known tip; the base's post roots are square.
