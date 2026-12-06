package main

import (
 "context"
 "fmt"
 "flag"
 "os"
 "github.com/lestrrat-3d/decad/export"
 "github.com/lestrrat-3d/decad"
 "github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
 "github.com/lestrrat-3d/r3"
 "github.com/lestrrat-3d/sketch"
 "github.com/lestrrat-3d/units"
)

func box(ctx context.Context, doc *decad.Document, width, length, height float64, pos r3.Vec) (*decad.Body,error) {
 w:=sketch.NewWorld(); s,err:=w.CreateSketch(w.XY()); if err != nil {return nil,err}
 r:=s.CreateRectangle(0,0,width,length)
 s.AddConstraint(sketch.NewCoincident(r.A,s.Origin()),sketch.NewHorizontalDistance(r.A,r.B,width),sketch.NewVerticalDistance(r.B,r.C,length))
 if _,err=s.Solve(ctx); err != nil {return nil,err}; if err=sketchcheck.VerifyFullyConstrained(ctx,s); err != nil {return nil,err}
 b,err:=decad.Extrude(doc,s,s.Profiles()[0],decad.Distance{D:units.Millimeters(height),Dir:decad.Along}).Do(ctx); if err != nil {return nil,err}
 t,err:=r3.Translation(pos); if err != nil {return nil,err}; return decad.Transform(b,t).Do(ctx)
}

func main() {
 square:=flag.Bool("square-post-roots",false,"export the 64 mm base with square post roots"); flag.Parse()
 ctx:=context.Background(); doc:=decad.New()
 width:=60.0; if *square {width=64}
 base,err:=box(ctx,doc,width,200,6,r3.Vec{X:-width/2,Y:-100}); if err != nil {panic(err)}
 parts:=[]*decad.Body{base}
 for _,x:=range []float64{-22,22} { for _,y:=range []float64{-90,-70,70,90} {
  post,e:=box(ctx,doc,12,4,20,r3.Vec{X:x-6,Y:y-2,Z:4}); if e != nil {panic(e)}; parts=append(parts,post)
 } }
 base,err=decad.Union(parts...).Do(ctx); if err != nil {panic(err)}
 if !*square {
 roots,err:=decad.Edges(decad.Concave()).SelectEdges(base); if err != nil {panic(err)}
 fmt.Printf("concave edges=%d\n",len(roots))
 base,err=decad.Fillet(base,decad.Edges(decad.Concave()).Exactly(32),units.Millimeters(2)).Do(ctx); if err != nil {panic(err)}
 }
 for _,x := range []float64{-22,22} {
  w:=sketch.NewWorld(); f,e:=r3.NewFrame(r3.Vec{X:x,Y:-100,Z:17},r3.Vec{X:1},r3.Vec{Z:-1}); if e != nil {panic(e)}
  plane,e:=w.CreatePlaneFromFrame(f); if e != nil {panic(e)}; s,e:=w.CreateSketch(plane); if e != nil {panic(e)}
  c:=s.CreateCircle(s.Origin(),1.3); s.AddConstraint(sketch.NewRadius(c,1.3))
  if _,e=s.Solve(ctx); e != nil {panic(e)}; if e=sketchcheck.VerifyFullyConstrained(ctx,s); e != nil {panic(e)}
  tool,e:=decad.Extrude(doc,s,s.Profiles()[0],decad.Distance{D:units.Millimeters(200),Dir:decad.Along}).Do(ctx); if e != nil {panic(e)}
  base,e=decad.Cut(base,tool).Do(ctx); if e != nil {panic(e)}
 }
 if !base.IsSolid() {panic("base is not a solid")}
 mesh,err:=base.Tessellate(ctx,units.Millimeters(.05),decad.WithVerification(decad.VerifyAll)); if err != nil {panic(err)}
 if *square { for _, kind:=range []string{"step","stl"} { f,e:=os.Create(".tmp/beartrap-final-base-square-post-roots."+kind); if e!=nil {panic(e)}; if kind=="step" {e=export.STEP(ctx,f,base,units.Millimeters(.05),export.WithSTEPName("base square post roots"),export.WithSTEPAuthor("Decad"),export.WithSTEPOrganization("Decad"))} else {e=export.STL(ctx,f,base,units.Millimeters(.05),decad.WithVerification(decad.VerifyAll))}; if e!=nil {panic(e)}; if e=f.Close(); e!=nil {panic(e)} } }; fmt.Printf("solid=%v mesh=%v\n",base.IsSolid(),mesh!=nil)
}
