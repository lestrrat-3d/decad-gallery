# Torsion spring

**Build status:** Not built yet.

![Round-wire torsion spring with a close-wound coil and two long, straight legs](images/hero.png)

A round-wire torsion spring with a close-wound coil and two straight tangent legs. The default shape follows a
stainless spring in the reference photo. The model shows the unloaded shape.

| Side view | Axial view |
| --- | --- |
| ![Side view of the coil and flat-cut ends](images/side.png) | ![Axial view of the spring's bore and included leg angle](images/top.png) |

Start with `torsionspring.DefaultParams()`, set any of the exported fields below, then pass the result to
`torsionspring.Build`. The same `Params` fields can be set for creation or changed before rebuilding.

| Parameter | Default | Range |
| --- | ---: | --- |
| `WireDiameter` | 1 mm | Positive and finite |
| `OuterDiameter` | 10 mm | Greater than twice the wire diameter and finite |
| `BodyTurns` | 6 | 1 to 10 whole turns |
| `LowerLegLength` | 28 mm | Positive and finite |
| `UpperLegLength` | 28 mm | Positive and finite |
| `LegAngleDegrees` | 150° | 0° to 180°, measured in the plane perpendicular to the coil axis |
| `LeftHand` | `true` | `false` for right-hand winding or `true` for left-hand winding |

The leg angle adds up to half a turn to the whole-turn count. The default coil has 6 1/12 turns and a
1.001 mm pitch. The pitch formula leaves a small gap between turns so Decad can build one solid. Decad rejects
combinations whose clearance it cannot prove within its geometry and numerical limits.

[Go build and checks](../../docs/models/torsionspring.md) · [Construction](instructions.md) · [Decad steps](steps.md)
