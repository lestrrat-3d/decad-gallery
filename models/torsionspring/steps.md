# Torsion spring Decad steps

Emit `torsionspring.go` in package `torsionspring`. Expose `Params` and `DefaultParams() Params` with the fields
and defaults in [instructions.md](instructions.md). Use `int` for `BodyTurns`, `bool` for `LeftHand`, and
`float64` for the remaining fields. Export `MaxBodyTurns = 10`. Expose `Params.Validate() error`, which rejects
the invalid inputs listed in the contract before construction. After validating the wire range, compare the
outer diameter to 4 and 120 times the wire diameter. Check all limits inclusively and report the
parameter name, invalid value and allowed range. For outer diameter, distinguish the absolute cap from the
diameter ratio. Allow one floating-point step above `120 * WireDiameter`, using `math.Nextafter` toward positive
infinity, so exact decimal endpoints survive conversion. Include both diameters and the ratio when the ratio is out
of range. Reject a nonfinite or nonpositive derived pitch. Compute the rounding as `(floor(ratio * 1000) + 1) / 1000`.

Expose `Build(ctx context.Context, doc *decad.Document, p Params) (*Model, error)`. Expose `Model` with `Body`
(`*decad.Body`), `Profile` (`*sketch.Sketch`), `Path` (`*decad.Path`) and `Pitch` (`float64`). Reject a nil
context or document. Validate the input and return a canceled context before building. Include `torsionspring:`
and the failed operation in geometry errors. Wrap dependency errors for callers.

1. Create a Sketch world and an XY sketch. Create a circle centered at the sketch origin with radius half the
   wire diameter. Add `sketch.NewDiameter` and solve. Call `sketchcheck.VerifyFullyConstrained` and require one
   valid profile before using it.
2. Create `decad.NewPath(r3.Vec{X: R}, decad.Helix{...})` with `AxisPoint` at zero and `Axis` along +Z.
   Set `Pitch` using `units.Millimeters`, `Turns` using `units.Scalar`, and `LeftHand` from the inputs. Call
   `path.WithTangentExtensions` with lower and upper leg lengths as millimeters. Use those native extensions so
   both joins follow the exact helix tangent. Return an error if Decad refuses either path operation.
3. Call `decad.Sweep(doc, s, profile, path).AttachAtPathStart().Do(ctx)`. Decad positions the round section
   perpendicular to the first leg and preserves its diameter through the coil and second leg. The section has
   two caps at the path ends, each smaller than the edge-finishing threshold for the documented examples.
   If Decad refuses the sweep, wrap its error and report `OuterDiameter`, `WireDiameter`, their ratio,
   `BodyTurns`, `LegAngleDegrees` and both leg lengths so the caller can identify the input combination.
   Require one solid body with one lump and one shell. Return the body, sketch, extended path and pitch.
