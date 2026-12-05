package main

import (
 "context"
 "fmt"
 "math"
 "github.com/lestrrat-3d/decad"
 "github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
 "github.com/lestrrat-3d/decad-gallery/internal/edgefinish"
 "github.com/lestrrat-3d/r3"
 "github.com/lestrrat-3d/sketch"
 "github.com/lestrrat-3d/units"
)

func main() {
 ctx := context.Background()
 w := sketch.NewWorld()
 s, err := w.CreateSketch(w.XY()); if err != nil { panic(err) }
 o := s.Origin()
 a := s.CreatePoint(0, -86); b := s.CreatePoint(0, 86)
 c := s.CreatePoint(0, 74); d := s.CreatePoint(0, -74)
 lc := s.CreatePoint(0,80); rc := s.CreatePoint(0,-80)
 outer := s.CreateArc(o,a,b); inner := s.CreateArc(o,d,c)
 s.CreateArc(lc,b,c); s.CreateArc(rc,d,a)
 s.AddConstraint(sketch.NewRadius(outer,86), sketch.NewRadius(inner,74),
  sketch.NewVerticalPoints(o,a), sketch.NewVerticalPoints(o,b),
  sketch.NewVerticalPoints(o,c), sketch.NewVerticalPoints(o,d),
  sketch.NewVerticalPoints(o,lc), sketch.NewVerticalPoints(o,rc))
 if _,err = s.Solve(ctx); err != nil { panic(err) }
 if err = sketchcheck.VerifyFullyConstrained(ctx,s); err != nil { panic(err) }
 fmt.Printf("profiles=%d\n",len(s.Profiles()))
 doc := decad.New()
 body,err := decad.Extrude(doc,s,s.Profiles()[0],decad.Distance{D:units.Millimeters(6),Dir:decad.Along}).Do(ctx)
 if err != nil {panic(err)}
 all := []*decad.Body{body}
 for i := -3; i <= 3; i++ {
  angle := float64(i)*20
  a := angle*math.Pi/180
  tooth, err := w.CreateSketch(w.XY()); if err != nil { panic(err) }
  origin := tooth.Origin()
  center := tooth.CreatePoint(73*math.Cos(a),73*math.Sin(a))
  refpt := tooth.CreatePoint(20,0); ref := tooth.CreateLine(origin,refpt); ref.SetConstruction(true)
  axis := tooth.CreateLine(origin,center); axis.SetConstruction(true)
  circle := tooth.CreateCircle(center,3)
  tooth.AddConstraint(sketch.NewHorizontal(ref),sketch.NewDistance(origin,refpt,20),
   sketch.NewAngle(ref,axis,angle),sketch.NewDistance(origin,center,73),sketch.NewRadius(circle,3))
  if _,err = tooth.Solve(ctx); err != nil { panic(err) }
  if err = sketchcheck.VerifyFullyConstrained(ctx,tooth); err != nil { panic(err) }
  nub,err := decad.Extrude(doc,tooth,tooth.Profiles()[0],decad.Distance{D:units.Millimeters(6),Dir:decad.Along}).Do(ctx)
  if err != nil { panic(err) }
  all = append(all,nub)
 }
 body,err = decad.Union(all...).Do(ctx); if err != nil { panic(err) }
 var sel *decad.EdgeQuery
 for _,e := range body.Edges() {
  if e.Start()==nil || e.End()==nil { continue }
  a,b := e.Start().Position().Value,e.End().Position().Value
  if math.Abs(math.Hypot(a.X,a.Y)-74)>1e-5 || a.X<1 || a.Z != 0 || b.Z != 6 { continue }
  if sel == nil { sel = decad.Edges(decad.EndpointAt(a),decad.ParallelTo(r3.Vec{Z:1})) } else { sel=sel.Or(decad.EndpointAt(a),decad.ParallelTo(r3.Vec{Z:1})) }
 }
 if sel == nil { panic("no tooth roots") }
 body,err = decad.Fillet(body,sel.Exactly(14),units.Millimeters(3)).Do(ctx)
 if err != nil { panic(err) }
 body,_,err = edgefinish.Chamfer(ctx, body, r3.Vec{Z:1}, []float64{0,6}, edgefinish.Outer, .5)
 if err != nil { panic(err) }
 _,err = body.Tessellate(ctx,units.Millimeters(.05),decad.WithVerification(decad.VerifyAll)); if err != nil {panic(err)}
 fmt.Printf("solid=%v\n",body.IsSolid())
}
