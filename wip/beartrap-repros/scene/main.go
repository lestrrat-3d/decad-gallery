package main

import (
	"context"
	"fmt"
	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad/bodywire"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
	"os"
)

func main() {
	ctx := context.Background()
	doc := decad.New()
	out, e := os.Create(".tmp/beartrap-final-scene.dcs")
	if e != nil {
		panic(e)
	}
	for _, part := range []struct {
		name, file string
		pos        r3.Vec
	}{
		{"base square post roots", ".tmp/beartrap-final-base-square-post-roots.stl", r3.Vec{}},
		{"jaw", ".tmp/beartrap-final-jaw.stl", r3.Vec{X: 22, Z: 13.5}},
		{"cup", ".tmp/beartrap-final-cup.stl", r3.Vec{X: 22, Z: 17}},
	} {
		f, e := os.Open(part.file)
		if e != nil {
			panic(e)
		}
		m, e := decad.ReadSTL(ctx, f)
		if e != nil {
			panic(e)
		}
		if e = f.Close(); e != nil {
			panic(e)
		}
		b, e := decad.SolidFromMesh(doc, m).Do(ctx)
		if e != nil {
			panic(fmt.Errorf("%s: %w", part.name, e))
		}
		t, e := r3.Translation(part.pos)
		if e != nil {
			panic(e)
		}
		b, e = decad.Transform(b, t).Do(ctx)
		if e != nil {
			panic(e)
		}
		if e = bodywire.Write(ctx, out, b, units.Millimeters(.05)); e != nil {
			panic(e)
		}
	}
	if e = out.Close(); e != nil {
		panic(e)
	}
}
