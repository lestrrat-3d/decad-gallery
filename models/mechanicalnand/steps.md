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
   doc.Root().NewChild and AddBody. Verify the document containers. Tests measure placed extents,
   support gaps, chamfers and output travel for each input pair.
