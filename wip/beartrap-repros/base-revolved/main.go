package main

import (
 "context"
 "fmt"
 "github.com/lestrrat-3d/decad"
 "github.com/lestrrat-3d/decad-gallery/internal/edgefinish"
 "github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
 "github.com/lestrrat-3d/r3"
 "github.com/lestrrat-3d/sketch"
 "github.com/lestrrat-3d/units"
)

func main() {
 ctx:=context.Background(); doc:=decad.New(); w:=sketch.NewWorld()
 s,err:=w.CreateSketch(w.XY()); if err!=nil {panic(err)}; rect:=s.CreateRectangle(0,0,120,200)
 s.AddConstraint(sketch.NewCoincident(rect.A,s.Origin()),sketch.NewHorizontalDistance(rect.A,rect.B,120),sketch.NewVerticalDistance(rect.B,rect.C,200))
 if _,err=s.Solve(ctx); err!=nil {panic(err)}; if err=sketchcheck.VerifyFullyConstrained(ctx,s); err!=nil {panic(err)}
 base,err:=decad.Extrude(doc,s,s.Profiles()[0],decad.Distance{D:units.Millimeters(6),Dir:decad.Along}).Do(ctx); if err!=nil {panic(err)}
 base,_,err=edgefinish.Chamfer(ctx,base,r3.Vec{Z:1},[]float64{0,6},edgefinish.Outer,.5); if err!=nil {panic(err)}
 shift,_:=r3.Translation(r3.Vec{X:-60,Y:-100}); base,err=decad.Transform(base,shift).Do(ctx); if err!=nil {panic(err)}
 parts:=[]*decad.Body{base}
 for _,x:=range []float64{-22,22} { for _,y:=range []float64{-90,-70,70,90} {
  f,e:=r3.NewFrame(r3.Vec{X:x,Y:y},r3.Vec{X:1},r3.Vec{Z:1}); if e!=nil {panic(e)}
  world:=sketch.NewWorld(); pl,e:=world.CreatePlaneFromFrame(f); if e!=nil {panic(e)}; sk,e:=world.CreateSketch(pl); if e!=nil {panic(e)}
  a:=sk.CreatePoint(0,4); b:=sk.CreatePoint(5.2,4); c:=sk.CreatePoint(5.2,6); d:=sk.CreatePoint(3.2,8); top:=sk.CreatePoint(3.2,24); axisTop:=sk.CreatePoint(0,24); center:=sk.CreatePoint(5.2,8)
  bottom:=sk.CreateLine(a,b); wall:=sk.CreateLine(b,c); arc:=sk.CreateArc(center,d,c); post:=sk.CreateLine(d,top); upper:=sk.CreateLine(top,axisTop); axis:=sk.CreateLine(axisTop,a)
  sk.AddConstraint(sketch.NewVerticalPoints(sk.Origin(),a),sketch.NewVerticalDistance(sk.Origin(),a,4),
   sketch.NewHorizontal(bottom),sketch.NewVertical(wall),sketch.NewRadius(arc,2),sketch.NewVertical(post),
   sketch.NewTangent(post,arc),sketch.NewHorizontal(upper),sketch.NewVertical(axis),
   sketch.NewHorizontalDistance(sk.Origin(),top,3.2),sketch.NewVerticalDistance(sk.Origin(),top,24),
   sketch.NewVerticalDistance(sk.Origin(),c,6),sketch.NewVerticalPoints(center,c))
  if _,e=sk.Solve(ctx); e!=nil {panic(e)}; vr:=sk.Verify(ctx); fmt.Printf("post dof=%d redundant=%d\n",vr.DOF,len(vr.Redundant)); if e=sketchcheck.VerifyFullyConstrained(ctx,sk); e!=nil {panic(e)}
  body,e:=decad.Revolve(doc,sk,sk.Profiles()[0],decad.ConstructionAxis{Origin:r3.Vec{X:x,Y:y},Dir:r3.Vec{Z:1}},decad.FullRevolution{}).Do(ctx); if e!=nil {panic(e)}
  parts=append(parts,body)
 } }
 base,err=decad.Union(parts...).Do(ctx); if err!=nil {panic(err)}
 mesh,err:=base.Tessellate(ctx,units.Millimeters(.05),decad.WithVerification(decad.VerifyAll)); if err!=nil {panic(err)}
 fmt.Printf("base solid=%v mesh=%v\n",base.IsSolid(),mesh!=nil)
}
