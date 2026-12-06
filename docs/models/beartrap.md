# Bear trap toy parts

The `beartrap.BuildBase`, `beartrap.BuildJaw`, and `beartrap.BuildCup` functions build exploratory bodies in a
caller-provided Decad document. The functions panic if construction or verification fails. The parts are not
a verified assembly.

Run `go test ./models/beartrap` to build all three parts and check their sketches and meshes. The jaw's corner
check reports one known tip; the base's post roots are square.
