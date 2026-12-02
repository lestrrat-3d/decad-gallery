package swisslever

import (
	"github.com/lestrrat-3d/decad-gallery/internal/cornercheck"
	"github.com/lestrrat-3d/r3"
)

// crankDCorners exempts the corners of the crank's keyed counterbore and D socket about the escape arbor at axis: they
// are mating corners of the Crank Collar and the arbor's end flat ("Retained sharp corners"). The section mesh reads
// the socket's corners near the 50° limit, over it on some meshes, so the exemption is optional.
func crankDCorners(axis Pt) cornercheck.Exempt {
	return cornercheck.Exempt{Reason: "crank D corners", Optional: true,
		Near: cornercheck.Disc(r3.Vec{X: axis.X, Y: axis.Y}, r3.Vec{Z: 1}, keyedCounterR+0.3)}
}
