# Build the slide gate

Export Params with bool A and B, and Build(ctx context.Context, doc *decad.Document, p Params)
(*Model, error). Model contains *decad.Body fields Bed, Left, Right, Divider, A, B, Output.
Reject a nil document. Return contextual errors for each failed operation.

1. For each part use a new XY sketch with local origin at the lower left of the rectangle.
   CreateRectangle(0, 0, width, length), constrain A coincident with the origin, AB by horizontal
   distance width and AD by vertical distance length. Use internal/sketchcheck.VerifyFullyConstrained
   before consuming the only profile. Extrude along +Z as one solid. Check the body is solid.
2. Place each rectangular solid by translation to its minimum XYZ from instructions.md.
   Bed starts at (−14,0,−3), Left at (−13,0,0.5), Right at (9,0,0.5), Divider at (−1,0,0.5).
   For A and B choose the end y independently as 22 or 16. Start the slides at
   (−8.5,yA−32,0.5), (1.5,yB−32,0.5) and (−8.5,max(yA,yB)+0.5,0.5).
   Use internal/edgefinish.Chamfer with the Z normal and both end offsets, Outer filter, size 0.5
   on Bed and Output before translation. Require eight edges per part and a solid result.
3. Add Bed, Left, Right, Divider to Frame, A and B to Inputs and Output to Outputs via
   doc.Root().ChildNamed and AddBody. Verify the document containers. Tests measure placed extents,
   support gaps, chamfers and output travel for each input pair.
4. Use the same verified unchamfered box operation for the following new *decad.Body fields.
   All coordinates below are local minima, with dimensions width × length × thickness.
   Frame includes CapLeft (−13,0,5) and CapRight (6.5,0,5), each 6.5 × 46 × 2,
   and Anchor (−1,2,5), 2 × 6 × 3. Pads includes PadA (−6,yA−31,5),
   PadB (4,yB−31,5) both 2 × 6 × 3 and PadOut (−2.5,outY+25.5,5), 5 × 8 × 3,
   where outY=max(yA,yB). Returns includes Band (−1,2,8.5), 2 × (outY+26.5) × 0.5.
5. Provide BuildPair(ctx context.Context,doc *decad.Document,p Params,freeA bool)(*Pair,error).
   Pair has First, Second *Model and Link *decad.Body. Build both modules in the same document,
   with shared groups via ChildNamed. Transform the second by mapping each minimum (x,y,z)
   to (40−x−width,40−y−length,z) before translation, since boxes have half-turn symmetry.
   Set its A to freeA and B from the first output extension (outY > 19).
   In Couplings place Link at (−2,outY+30,8.5), dimensions 39 × 3 × 2.
   Use the same verified box operation. Verify containers and contextual errors throughout.
