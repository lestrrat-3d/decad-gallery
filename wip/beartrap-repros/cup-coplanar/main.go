package main

import (
 "context"
 "fmt"
 "math"
 "github.com/lestrrat-3d/decad"
 "github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
 "github.com/lestrrat-3d/r3"
 "github.com/lestrrat-3d/sketch"
 "github.com/lestrrat-3d/units"
)

func main() {
 ctx:=context.Background(); doc:=decad.New(); w:=sketch.NewWorld()
 bottom,err:=w.CreateSketch(w.XY()); if err!=nil {panic(err)}
 outer:=bottom.CreateCircle(bottom.Origin(),8.35); hole:=bottom.CreateCircle(bottom.Origin(),1.35)
 bottom.AddConstraint(sketch.NewRadius(outer,8.35),sketch.NewRadius(hole,1.35))
 if _,err=bottom.Solve(ctx); err!=nil {panic(err)}; if err=sketchcheck.VerifyFullyConstrained(ctx,bottom); err!=nil {panic(err)}
 var p *sketch.Profile; for _,candidate:=range bottom.Profiles(){if candidate.Valid && len(candidate.Holes)==1 {p=candidate}}
 if p==nil {panic("missing cup base profile")}
 disk,err:=decad.Extrude(doc,bottom,p,decad.Distance{D:units.Millimeters(2.1),Dir:decad.Along}).Do(ctx); if err!=nil {panic(err)}
 s,err:=w.CreateSketch(w.XY()); if err!=nil {panic(err)}; o:=s.Origin(); angle:=120*math.Pi/180
 oa:=s.CreatePoint(8.35,0); ob:=s.CreatePoint(8.35*math.Cos(angle),8.35*math.Sin(angle)); ia:=s.CreatePoint(6.35,0); ib:=s.CreatePoint(6.35*math.Cos(angle),6.35*math.Sin(angle))
 out:=s.CreateArc(o,ob,oa); in:=s.CreateArc(o,ib,ia); side1:=s.CreateLine(ia,oa); side2:=s.CreateLine(ob,ib)
 refpt:=s.CreatePoint(20,0); ref:=s.CreateLine(o,refpt); ref.SetConstruction(true)
 raypt:=s.CreatePoint(20*math.Cos(angle),20*math.Sin(angle)); ray:=s.CreateLine(o,raypt); ray.SetConstruction(true)
 s.AddConstraint(sketch.NewHorizontal(ref),sketch.NewDistance(o,refpt,20),sketch.NewDistance(o,raypt,20),sketch.NewAngle(ref,ray,120),
  sketch.NewRadius(out,8.35),sketch.NewRadius(in,6.35),sketch.NewPointOnLine(oa,ref),sketch.NewPointOnLine(ia,ref),
  sketch.NewPointOnLine(ob,ray),sketch.NewPointOnLine(ib,ray))
 _=side1; _=side2
 if _,err=s.Solve(ctx); err!=nil {panic(err)}; vr:=s.Verify(ctx); fmt.Printf("wall dof=%d redundant=%d\n",vr.DOF,len(vr.Redundant)); if err=sketchcheck.VerifyFullyConstrained(ctx,s); err!=nil {panic(err)}
 wall,err:=decad.Extrude(doc,s,s.Profiles()[0],decad.Distance{D:units.Millimeters(6.76),Dir:decad.Along}).Do(ctx); if err!=nil {panic(err)}
 shift,_:=r3.Translation(r3.Vec{Z:2}); wall,err=decad.Transform(wall,shift).Do(ctx); if err!=nil {panic(err)}
 cup,err:=decad.Union(disk,wall).Do(ctx); if err!=nil {panic(err)}
 mesh,err:=cup.Tessellate(ctx,units.Millimeters(.05),decad.WithVerification(decad.VerifyAll)); if err!=nil {panic(err)}
 fmt.Printf("cup solid=%v mesh=%v\n",cup.IsSolid(),mesh!=nil)
}
