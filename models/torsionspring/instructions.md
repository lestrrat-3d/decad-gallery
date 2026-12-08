# Torsion spring construction

Build one round-wire torsion spring in its unloaded shape. Run the centerline from the lower tip up a straight leg,
around a constant-pitch helix, then out along the upper leg. Align each leg with the helix tangent at its join.
End the wire with two flat circular cuts normal to the legs.

## Materials

The model represents formed stainless spring wire. No part is printed.

## Inputs

All lengths are in millimeters. Angles are in degrees. The defaults follow the described product photo.

| Field | Default | Accepted input |
| --- | ---: | --- |
| `WireDiameter` | 1 | 0.01 through 3 |
| `OuterDiameter` | 10 | 4 through 120 times `WireDiameter`, and at most 100 |
| `BodyTurns` | 6 | Integer from 1 through 10 |
| `LowerLegLength` | 28 | Finite and positive, measured from the tangent join to the tip |
| `UpperLegLength` | 28 | Finite and positive, measured from the tangent join to the tip |
| `LegAngleDegrees` | 150 | Finite, above -180 through 180, measured between the outward leg directions projected into XY |
| `LeftHand` | true | False for right-hand winding, true for left-hand winding |

The diameter range keeps the model away from the tight curvature and separation proof limits of Decad's helical
sweep and leaves room for the held mesh to meet a 0.04 mm chord tolerance. Require Decad to certify separation of
the wire. Report the dimension values if Decad cannot certify a combination within its geometry or numerical
limits. The total turn count, `BodyTurns + (180 - LegAngleDegrees) / 360`, may not exceed 10.5, below Decad's
10.625-turn station limit.

## Derived geometry

The axis is +Z through the origin. The helix starts at `(R, 0, 0)`, with centerline radius
`R = (OuterDiameter - WireDiameter) / 2`. Its turn count is `BodyTurns + (180 - LegAngleDegrees) / 360`.
The lower leg points back from the starting tangent. The upper leg points forward from the ending tangent.
Their horizontal projections enclose the requested angle for either winding hand. Seen from +Z, a positive angle
turns from the lower leg to the upper leg against the winding, and a negative angle turns with it. A negative angle
adds more than half a turn, so it gives the leg positions a positive angle cannot reach with the same whole turns.

With `d = WireDiameter`, set the pitch-to-wire ratio by rounding
`1 / sqrt(1 - (asin((d/2)/R) / π)^2)` upward to the next thousandth. Multiply by `d` to get pitch. The
bound accounts for points on neighboring turns that are slightly out of phase, where axial pitch alone overstates
the separation. For an angular offset `δ` from one full turn, a radial chord shorter than `d` requires
`|δ| < 2 asin(d/(2R))`. Over that interval the chord is at least `d |δ| / (2 asin(d/(2R)))`.
Minimizing the square of this bound plus the square of axial separation gives the stated pitch threshold.
The default pitch is 1.001 mm. Decad checks the whole path, including separation from both legs.
