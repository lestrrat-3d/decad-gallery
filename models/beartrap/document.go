package beartrap

import (
	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/units"
)

// chainTolerance is the coarsest mesh bound, in mm, that the base's Booleans may carry. The lugs' R1 rounds over their
// R7.5 tops leave mesh faces that the later cuts meet, which a plain document refuses.
const chainTolerance = 0.01

// NewDocument returns a decad document whose Booleans admit the base's cuts. BuildBase and BuildTrap need a document
// made with it; opts are applied after the chain tolerance.
func NewDocument(opts ...decad.DocumentOption) *decad.Document {
	return decad.New(append([]decad.DocumentOption{decad.WithChainTolerance(units.Millimeters(chainTolerance))}, opts...)...)
}
