# Build captive gates

Export `Params{A,B bool}`, `Model` with `*decad.Body` fields Bed, Lid, A, B, Output, KeyA, KeyB,
KeyOut, Band. Pair has First, Second `*Model` and Link `*decad.Body`.
Provide `Build(ctx context.Context, doc *decad.Document, p Params) (*Model,error)` and
`BuildPair(ctx context.Context, doc *decad.Document, p Params, freeA bool) (*Pair,error)`.
Both use a fresh non-nil document. Return contextual errors, no partial results.

1. Use the verified local XY rectangle extrusion for every blank and slot tool. Solve a rectangle anchored at
   origin A with horizontal AB and vertical AD dimensions, check internal/sketchcheck.VerifyFullyConstrained
   and exactly one valid profile. Extrude along +Z. Apply internal/edgefinish.Chamfer to both Z cap outlines
   of blanks with XY area >=400 before translation (Outer, 0.5, eight edges). Translate to minimum XYZ below.
   For each through slot cut a rectangular tool extending 1 beyond each Z end with decad.Cut. Leave slot
   edges square along their full depth as bearing surfaces for the keys. Require solid results.
2. Half-turn every second-module blank, slot and bolt site. Map each rectangle minimum x,y to
   40−x−width,60−y−length before translation. For a point use zero width and length. Leave Z unchanged.
   In a pair create one shared Lid at (−16,0,7) size 72 × 60 × 6.1, spanning both frames.
   In a single gate the lid width is 32. A Bed at (−16,0,−5.6) is 32 × 60 × 5.6 per module.
3. Inputs at x = −8 (A) and 8 (B) have end y = 28 if false else 20.
   Each blank starts (x−6,y−50,0.5), size 12 × 50 × 6. Cut a through slot
   from (x−3.4,y−25) size 6.8 × 22. KeyA and KeyB start (x−3,4,0.25), size 6 × 12 × 6.5.
   Output starts (−14,u,0.5) size 28 × 61.5 × 6, u = max(yA,yB)+0.5.
   Cut a through slot from (−6.4,u+7), size 12.8 × 38. KeyOut starts (−6,36,0.25),
   size 12 × 16 × 6.5. Band starts (−2,52.5,2.5), size 4 × (u+45−53) × 2.
4. Use internal/m2fastener for every fastener and cutter. Each site has Dir −Z, Corner +X.
   For each frame clamp place Head at Z 13.1, Length 16, Cavity 16.7, XY at each key centre.
   Cut PocketTool then HoleTool into lid, HoleTool into key, HexPocketTool(depth 3) then HoleTool
   into bed. Generate a fresh tool per cut. PlaceBolt and PlaceNut at each site.
   Model both plates, keys and moving parts only once. Add bodies to named containers AFTER all cuts.
5. In pairs, derive second B from first.Output.Bounds().Max.Y > 86, and use freeA as second A.
   Set v = first.Output.Bounds().Max.Y − 6 (76 or 84). Link starts (−5,v−5,7),
   size 42 × 10 × 6.2. Place two M2 sites at (0,v,13.2) and (32,v,13.2),
   Length 10, Cavity 10.7. Cut PocketTool then HoleTool into Link at each. Cut HexPocketTool(depth 3)
   then HoleTool at the first site into first.Output and second site into second.B.
   PlaceBolt and PlaceNut for both. No coupling bore in standalone mode.
6. Add each final body once via doc.Root().ChildNamed and AddBody. Use Plates for bed and lid,
   Keys for all keys, Inputs for A/B, Outputs for output, Returns for Band, Couplings for Link,
   Bolts and Nuts for hardware. Check doc.VerifyContainers().Err(). Both models reference the final common lid.
