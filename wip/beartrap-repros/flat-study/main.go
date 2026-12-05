package main

import (
 "context"
 "fmt"
 "math"
 "github.com/lestrrat-3d/decad"
 "github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
 "github.com/lestrrat-3d/decad-gallery/internal/edgefinish"
 "github.com/lestrrat-3d/decad-gallery/internal/cornercheck"
 "github.com/lestrrat-3d/r3"
 "github.com/lestrrat-3d/sketch"
 "github.com/lestrrat-3d/units"
)

type tooth struct { c, fm, fp, im, ip, tm, tp *sketch.Point; arc, low, high *sketch.Arc }
func main() {
 ctx:=context.Background(); w:=sketch.NewWorld(); s,err:=w.CreateSketch(w.XY()); if err!=nil {panic(err)}
 o:=s.Origin(); topC:=s.CreatePoint(0,80); botC:=s.CreatePoint(0,-80)
 outB:=s.CreatePoint(0,-86); outT:=s.CreatePoint(0,86); inT:=s.CreatePoint(0,74); inB:=s.CreatePoint(0,-74)
 outer:=s.CreateArc(o,outB,outT); s.CreateArc(topC,outT,inT); s.CreateArc(botC,inB,outB)
 s.AddConstraint(sketch.NewVerticalPoints(o,topC),sketch.NewVerticalDistance(o,topC,80),
  sketch.NewVerticalPoints(o,botC),sketch.NewVerticalDistance(o,botC,-80),sketch.NewRadius(outer,86),
  sketch.NewVerticalPoints(o,outT),sketch.NewVerticalPoints(o,outB),sketch.NewVerticalPoints(o,inT),sketch.NewVerticalPoints(o,inB))
 alpha:=math.Acos((71.0*71+73*73-36)/(2*71.0*73))
 polar:=func(r,a float64)(float64,float64){return r*math.Cos(a),r*math.Sin(a)}
 teeth:=make([]tooth,0,6)
 for _,degrees:=range []float64{-60,-40,-20,20,40,60} {
  a:=degrees*math.Pi/180; cx,cy:=polar(73,a); fmx,fmy:=polar(71,a-alpha); fpx,fpy:=polar(71,a+alpha); imx,imy:=polar(74,a-alpha); ipx,ipy:=polar(74,a+alpha)
  t:=tooth{c:s.CreatePoint(cx,cy),fm:s.CreatePoint(fmx,fmy),fp:s.CreatePoint(fpx,fpy),im:s.CreatePoint(imx,imy),ip:s.CreatePoint(ipx,ipy),tm:s.CreatePoint((cx+fmx)/2,(cy+fmy)/2),tp:s.CreatePoint((cx+fpx)/2,(cy+fpy)/2)}
  t.low=s.CreateArc(t.fm,t.im,t.tm); t.high=s.CreateArc(t.fp,t.tp,t.ip); t.arc=s.CreateArc(t.c,t.tp,t.tm)
  s.AddConstraint(sketch.NewHorizontalDistance(o,t.c,cx),sketch.NewVerticalDistance(o,t.c,cy),sketch.NewRadius(t.low,3),sketch.NewRadius(t.high,3),sketch.NewRadius(t.arc,3),sketch.NewTangentCircles(t.low,t.arc,false),sketch.NewTangentCircles(t.high,t.arc,false))
  teeth=append(teeth,t)
 }
 xf:=math.Sqrt(71*71-7*7.0); xr:=xf*74/71; yr:=7.0*74/71
 fm:=s.CreatePoint(xf,-7); fp:=s.CreatePoint(xf,7); im:=s.CreatePoint(xr,-yr); ip:=s.CreatePoint(xr,yr); tm:=s.CreatePoint(xf,-4); tp:=s.CreatePoint(xf,4)
 lower:=s.CreateArc(fm,im,tm); upper:=s.CreateArc(fp,tp,ip)
 hx:=math.Sqrt(18*18-8*8.0); hxf:=hx*14/18; hyf:=8.0*14/18
 hcm:=s.CreatePoint(hx,-8);hcp:=s.CreatePoint(hx,8);hm:=s.CreatePoint(hxf,-hyf);hp:=s.CreatePoint(hxf,hyf);sm:=s.CreatePoint(hx,-4);sp:=s.CreatePoint(hx,4)
 low:=s.CreateLine(sm,tm); high:=s.CreateLine(tp,sp); hmArc:=s.CreateArc(hcm,sm,hm); hpArc:=s.CreateArc(hcp,hp,sp); hub:=s.CreateArc(o,hp,hm)
 s.AddConstraint(sketch.NewRadius(lower,3),sketch.NewRadius(upper,3),sketch.NewRadius(hmArc,4),sketch.NewRadius(hpArc,4),sketch.NewRadius(hub,14),
  sketch.NewHorizontal(low),sketch.NewHorizontal(high),sketch.NewTangent(low,lower),sketch.NewTangent(high,upper),
  sketch.NewTangent(low,hmArc),sketch.NewTangent(high,hpArc),sketch.NewTangentCircles(hmArc,hub,false),sketch.NewTangentCircles(hpArc,hub,false),
  sketch.NewDistancePointLine(o,low,4),sketch.NewDistancePointLine(o,high,4))
 axle:=s.CreateCircle(o,2.8); anchor:=s.CreatePoint(7.2,6); pin:=s.CreateCircle(anchor,1.05)
 catch:=s.CreatePoint(28,0); catchHole:=s.CreateCircle(catch,1.05)
 mark:=s.CreatePoint(11.8*math.Cos(3*math.Pi/4),11.8*math.Sin(3*math.Pi/4)); markHole:=s.CreateCircle(mark,.75)
 s.AddConstraint(sketch.NewRadius(axle,2.8),sketch.NewHorizontalDistance(o,anchor,7.2),sketch.NewVerticalDistance(o,anchor,6),sketch.NewRadius(pin,1.05),
  sketch.NewHorizontalPoints(o,catch),sketch.NewHorizontalDistance(o,catch,28),sketch.NewRadius(catchHole,1.05),
  sketch.NewHorizontalDistance(o,mark,11.8*math.Cos(3*math.Pi/4)),sketch.NewVerticalDistance(o,mark,11.8*math.Sin(3*math.Pi/4)),sketch.NewRadius(markHole,.75))
 previous:=inB
 for i:=range teeth {
  if i==3 {
   before:=s.CreateArc(o,previous,im)
   s.AddConstraint(sketch.NewRadius(before,74),sketch.NewTangentCircles(teeth[i-1].high,before,true),sketch.NewTangentCircles(lower,before,true))
   previous=ip
  }
  t:=teeth[i]; inner:=s.CreateArc(o,previous,t.im); s.AddConstraint(sketch.NewTangentCircles(t.low,inner,true))
  if i>0 { s.AddConstraint(sketch.NewRadius(inner,74));if i==3{s.AddConstraint(sketch.NewTangentCircles(upper,inner,true))}else{s.AddConstraint(sketch.NewTangentCircles(teeth[i-1].high,inner,true))} }
  previous=t.ip
 }
 inner:=s.CreateArc(o,previous,inT); s.AddConstraint(sketch.NewTangentCircles(teeth[len(teeth)-1].high,inner,true))
 pre:=s.Verify(ctx); fmt.Printf("pre solvable=%t residual=%g dof=%d conflicts=%d redundant=%d\n",pre.Solvable,pre.Residual,pre.DOF,len(pre.Conflicts),len(pre.Redundant))
 if _,err=s.Solve(ctx); err!=nil {panic(err)}
 vr:=s.Verify(ctx); fmt.Printf("status=%v dof=%d redundant=%d conflicts=%d free=%d\n",vr.Status,vr.DOF,len(vr.Redundant),len(vr.Conflicts),len(vr.FreePoints))
 for _,p:=range vr.FreePoints {fmt.Printf("free %.4f %.4f\n",p.X(),p.Y())}; for _,c:=range vr.Redundant {fmt.Printf("redundant %T\n",c)}
 if err=sketchcheck.VerifyFullyConstrained(ctx,s); err!=nil {panic(err)}
 var profile *sketch.Profile;for _,p:=range s.Profiles(){if p.Valid&&len(p.Holes)==4 {profile=p}};if profile==nil{panic("no four-hole jaw profile")}
 b,err:=decad.Extrude(decad.New(),s,profile,decad.Distance{D:units.Millimeters(6),Dir:decad.Along}).Do(ctx); if err!=nil {panic(err)}
 b,_,err=edgefinish.Chamfer(ctx,b,r3.Vec{Z:1},[]float64{0,6},edgefinish.Outer,.5); if err!=nil {panic(err)}
 _,err=b.Tessellate(ctx,units.Millimeters(.001),decad.WithVerification(decad.VerifyAll)); if err!=nil {panic(err)}
 findings,err:=cornercheck.Check(ctx,b,r3.Vec{Z:1},nil);if err!=nil {panic(err)};if len(findings)>0 {panic(cornercheck.Report(findings,10))}
 fmt.Println("exact six-tooth sketch, chamfer and mesh passed")
}
