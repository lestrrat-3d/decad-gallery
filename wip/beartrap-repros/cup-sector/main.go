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
func main(){
 ctx:=context.Background(); doc:=decad.New(); w:=sketch.NewWorld()
 f,err:=r3.NewFrame(r3.Vec{},r3.Vec{X:1},r3.Vec{Z:1}); if err!=nil {panic(err)}; plane,err:=w.CreatePlaneFromFrame(f); if err!=nil {panic(err)}; s,err:=w.CreateSketch(plane); if err!=nil {panic(err)}
 a:=s.CreatePoint(1.35,0); b:=s.CreatePoint(9.35,0); c:=s.CreatePoint(9.35,8.76); d:=s.CreatePoint(7.35,8.76); e:=s.CreatePoint(7.35,3); h:=s.CreatePoint(6.35,2); g:=s.CreatePoint(1.35,2); center:=s.CreatePoint(6.35,3)
 l0:=s.CreateLine(a,b); l1:=s.CreateLine(b,c); l2:=s.CreateLine(c,d); l3:=s.CreateLine(d,e); round:=s.CreateArc(center,h,e); l4:=s.CreateLine(h,g); l5:=s.CreateLine(g,a)
 s.AddConstraint(sketch.NewHorizontal(l0),sketch.NewVertical(l1),sketch.NewHorizontal(l2),sketch.NewVertical(l3),sketch.NewHorizontal(l4),sketch.NewVertical(l5),
  sketch.NewHorizontalPoints(s.Origin(),a),sketch.NewHorizontalDistance(s.Origin(),a,1.35),sketch.NewHorizontalDistance(s.Origin(),b,9.35),
  sketch.NewHorizontalDistance(s.Origin(),d,7.35),sketch.NewVerticalDistance(s.Origin(),d,8.76),sketch.NewVerticalDistance(s.Origin(),h,2),
  sketch.NewRadius(round,1),sketch.NewTangent(l3,round),sketch.NewTangent(l4,round))
 if _,err=s.Solve(ctx); err!=nil {panic(err)}; if err=sketchcheck.VerifyFullyConstrained(ctx,s); err!=nil {panic(err)}
 body,err:=decad.Revolve(doc,s,s.Profiles()[0],decad.ConstructionAxis{Dir:r3.Vec{Z:1}},decad.FullRevolution{}).Do(ctx); if err!=nil {panic(err)}
 sw:=sketch.NewWorld(); sector,err:=sw.CreateSketch(sw.XY()); if err!=nil {panic(err)}; o:=sector.Origin(); p0:=sector.CreatePoint(10,0); p1:=sector.CreatePoint(-5,10*math.Sin(2*math.Pi/3)); start:=sector.CreateLine(o,p0); end:=sector.CreateLine(p1,o); arc:=sector.CreateArc(o,p0,p1)
 sector.AddConstraint(sketch.NewHorizontal(start),sketch.NewRadius(arc,10),sketch.NewAngle(start,end,-60))
 if _,err=sector.Solve(ctx); err!=nil {panic(err)}; vr:=sector.Verify(ctx); fmt.Printf("sector dof=%d redundant=%d\n",vr.DOF,len(vr.Redundant)); if err=sketchcheck.VerifyFullyConstrained(ctx,sector); err!=nil {panic(err)}
 tool,err:=decad.Extrude(doc,sector,sector.Profiles()[0],decad.Distance{D:units.Millimeters(7),Dir:decad.Along}).Do(ctx); if err!=nil {panic(err)}
 lift,_:=r3.Translation(r3.Vec{Z:2}); tool,err=decad.Transform(tool,lift).Do(ctx); if err!=nil {panic(err)}
 body,err=decad.Cut(body,tool).Do(ctx); if err!=nil {panic(err)}
 mesh,err:=body.Tessellate(ctx,units.Millimeters(.05),decad.WithVerification(decad.VerifyAll)); if err!=nil {panic(err)}
 fmt.Printf("cup solid=%v mesh=%v\n",body.IsSolid(),mesh!=nil)
}
