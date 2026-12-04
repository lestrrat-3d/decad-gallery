package spurgear_test

// CI: isolated-tests

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/models/spurgear"
	"github.com/lestrrat-3d/sketch"
	"github.com/stretchr/testify/require"
)

func TestBuildRejectsInvalidParamsBeforeAddingBodies(t *testing.T) {
	cases := []struct {
		name   string
		change func(*spurgear.Params)
	}{
		{"zero module", func(p *spurgear.Params) { p.Module = 0 }},
		{"two teeth", func(p *spurgear.Params) { p.Teeth = 2 }},
		{"two samples", func(p *spurgear.Params) { p.Samples = 2 }},
		{"zero thickness", func(p *spurgear.Params) { p.Thickness = 0 }},
		{"zero pressure angle", func(p *spurgear.Params) { p.PressureAngle = 0 }},
		{"right angle pressure", func(p *spurgear.Params) { p.PressureAngle = math.Pi / 2 }},
		{"negative bore", func(p *spurgear.Params) { p.BoreDiameter = -1 }},
		{"root-reaching bore", func(p *spurgear.Params) { p.BoreDiameter = 14.5 }},
		{"negative chamfer", func(p *spurgear.Params) { p.CapChamfer = -0.1 }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := spurgear.DefaultParams()
			tc.change(&p)
			doc := decad.New()
			_, err := spurgear.Build(t.Context(), doc, p)
			require.Error(t, err)
			require.Empty(t, doc.Bodies())
		})
	}
}

func TestBuildRejectsNonfiniteInputsByName(t *testing.T) {
	fields := []struct {
		name string
		set  func(*spurgear.Params, float64)
	}{
		{"module", func(p *spurgear.Params, v float64) { p.Module = v }},
		{"thickness", func(p *spurgear.Params, v float64) { p.Thickness = v }},
		{"pressure_angle", func(p *spurgear.Params, v float64) { p.PressureAngle = v }},
		{"bore_diameter", func(p *spurgear.Params, v float64) { p.BoreDiameter = v }},
		{"cap_chamfer", func(p *spurgear.Params, v float64) { p.CapChamfer = v }},
	}
	values := []struct {
		text  string
		value float64
	}{{"NaN", math.NaN()}, {"+Inf", math.Inf(1)}, {"-Inf", math.Inf(-1)}}
	for _, field := range fields {
		for _, v := range values {
			t.Run(field.name+" "+v.text, func(t *testing.T) {
				p := spurgear.DefaultParams()
				field.set(&p, v.value)
				doc := decad.New()
				_, err := spurgear.Build(t.Context(), doc, p)
				require.ErrorContains(t, err, field.name+" "+v.text+" must be finite")
				require.Empty(t, doc.Bodies())
			})
		}
	}
}

func TestSketchAPIsRejectNonfiniteInputsByName(t *testing.T) {
	fields := []struct {
		name string
		set  func(*spurgear.Params)
	}{
		{"module", func(p *spurgear.Params) { p.Module = math.NaN() }},
		{"thickness", func(p *spurgear.Params) { p.Thickness = math.Inf(1) }},
		{"pressure_angle", func(p *spurgear.Params) { p.PressureAngle = math.NaN() }},
		{"bore_diameter", func(p *spurgear.Params) { p.BoreDiameter = math.NaN() }},
		{"cap_chamfer", func(p *spurgear.Params) { p.CapChamfer = math.Inf(1) }},
	}
	for _, field := range fields {
		t.Run(field.name, func(t *testing.T) {
			p := spurgear.DefaultParams()
			field.set(&p)
			want := field.name + " "
			world := sketch.NewWorld()
			_, _, err := spurgear.BuildProfile(t.Context(), world, world.XY(), p)
			require.ErrorContains(t, err, want)
			require.ErrorContains(t, err, "must be finite")
			_, _, _, err = spurgear.BuildTwistedProfile(t.Context(), world, world.XY(), p, 0.1)
			require.ErrorContains(t, err, want)
			require.ErrorContains(t, err, "must be finite")
			_, _, err = spurgear.BuildToothSection(t.Context(), world, world.XY(), p, 0)
			require.ErrorContains(t, err, want)
			require.ErrorContains(t, err, "must be finite")
		})
	}
}

func TestProfileAndFlankAPIsRejectInvalidInputs(t *testing.T) {
	p := spurgear.DefaultParams()
	world := sketch.NewWorld()
	_, err := spurgear.Build(t.Context(), nil, p)
	require.Error(t, err)
	_, _, err = spurgear.BuildProfile(t.Context(), world, nil, p)
	require.Error(t, err)
	_, _, err = spurgear.BuildToothSection(t.Context(), world, world.XY(), p, math.NaN())
	require.Error(t, err)

	p.Module, p.Teeth, p.PressureAngle = 0.5, 30, 30*math.Pi/180
	_, _, err = spurgear.BuildToothSection(t.Context(), world, world.XY(), p, 0)
	require.ErrorContains(t, err, "embedded")

	_, _, err = spurgear.InvoluteFlanks(4, 3.7, 5, math.NaN(), 5, 0)
	require.Error(t, err)
	_, _, err = spurgear.InvoluteFlanks(4, 4, 5, 8, 5, 0)
	require.Error(t, err)
	_, _, err = spurgear.InvoluteFlanks(4, 3.7, 5, 8, 2, 0)
	require.Error(t, err)
}
