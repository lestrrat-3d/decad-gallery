package main

import (
 "context"
 "fmt"
 "github.com/lestrrat-3d/decad"
 "github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
 "github.com/lestrrat-3d/r3"
 "github.com/lestrrat-3d/sketch"
 "github.com/lestrrat-3d/units"
)

func main() {
 ctx := context.Background()
 w := sketch.NewWorld()
 s, err := w.CreateSketch(w.XY()); if err != nil { panic(err) }
 o := s.Origin()
 a := s.CreatePoint(86, 0); b := s.CreatePoint(-86, 0)
 c := s.CreatePoint(-80, 0); d := s.CreatePoint(80, 0)
 lc := s.CreatePoint(-83,0); rc := s.CreatePoint(83,0)
 outer := s.CreateArc(o,a,b); inner := s.CreateArc(o,d,c)
 s.CreateArc(lc,b,c); s.CreateArc(rc,d,a)
 s.AddConstraint(sketch.NewRadius(outer,86), sketch.NewRadius(inner,80),
  sketch.NewHorizontalPoints(o,a), sketch.NewHorizontalPoints(o,b),
  sketch.NewHorizontalPoints(o,c), sketch.NewHorizontalPoints(o,d),
  sketch.NewHorizontalPoints(o,lc), sketch.NewHorizontalPoints(o,rc))
 if _,err = s.Solve(ctx); err != nil { panic(err) }
 if err = sketchcheck.VerifyFullyConstrained(ctx,s); err != nil { panic(err) }
 fmt.Printf("profiles=%d\n",len(s.Profiles()))
 doc := decad.New()
 body,err := decad.Extrude(doc,s,s.Profiles()[0],decad.Distance{D:units.Millimeters(6),Dir:decad.Along}).Do(ctx)
 if err != nil {panic(err)}
 frame, err := r3.NewFrame(r3.Vec{}, r3.Vec{Y:1}, r3.Vec{X:-1}); if err != nil { panic(err) }
 plane, err := w.CreatePlaneFromFrame(frame); if err != nil { panic(err) }
 tooth, err := w.CreateSketch(plane); if err != nil { panic(err) }
 center := tooth.CreatePoint(79,0)
 circle := tooth.CreateCircle(center,3)
 tooth.AddConstraint(sketch.NewHorizontalPoints(tooth.Origin(),center), sketch.NewHorizontalDistance(tooth.Origin(),center,79), sketch.NewRadius(circle,3))
 if _,err = tooth.Solve(ctx); err != nil { panic(err) }
 if err = sketchcheck.VerifyFullyConstrained(ctx,tooth); err != nil { panic(err) }
 nub,err := decad.Extrude(doc,tooth,tooth.Profiles()[0],decad.Distance{D:units.Millimeters(6),Dir:decad.Along}).Do(ctx)
 if err != nil { panic(err) }
 body,err = decad.Union(body,nub).Do(ctx); if err != nil { panic(err) }
 var sel *decad.EdgeQuery
 for _,e := range body.Edges() {
  if e.Start()==nil || e.End()==nil { continue }
  a,b := e.Start().Position().Value,e.End().Position().Value
  if a.Y < 79.9 || a.Y > 80 || a.Z != 0 || b.Z != 6 { continue }
  if sel == nil { sel = decad.Edges(decad.EndpointAt(a),decad.ParallelTo(r3.Vec{Z:1})) } else { sel=sel.Or(decad.EndpointAt(a),decad.ParallelTo(r3.Vec{Z:1})) }
 }
 if sel == nil { panic("no tooth roots") }
 body,err = decad.Fillet(body,sel.Exactly(2),units.Millimeters(3)).Do(ctx)
 if err != nil { panic(err) }
 _,err = body.Tessellate(ctx,units.Millimeters(.05),decad.WithVerification(decad.VerifyAll)); if err != nil {panic(err)}
 fmt.Printf("solid=%v\n",body.IsSolid())
}
