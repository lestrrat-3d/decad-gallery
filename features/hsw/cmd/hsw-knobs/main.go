// Command hsw-knobs writes a plate with Honeycomb Storage Wall knobs, or the knobs alone, ready for a slicer.
//
//	hsw-knobs -rect 100x80 -o plate.stl
//	hsw-knobs -outline shape.txt -count 4 -o plate.3mf
//	hsw-knobs -rect 100x80 -knobs-only -o knobs.3mf
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/features/hsw"
	"github.com/lestrrat-3d/decad/export"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
)

// chord is the tessellation tolerance of the written mesh, in mm.
const chord = 0.05

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "hsw-knobs:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, out io.Writer) error {
	flags := flag.NewFlagSet("hsw-knobs", flag.ContinueOnError)
	rect := flags.String("rect", "", "rectangle as WIDTHxHEIGHT in mm; height runs up the wall")
	outline := flags.String("outline", "", "file of outline corners, one \"U V\" per line in mm; a blank line starts a hole")
	count := flags.Int("count", 0, "number of knobs; 0 uses every knob that fits")
	gap := flags.Int("gap", 0, "positions to leave empty between knobs")
	var drop, dropRows, dropColumns numbers
	flags.Var(&drop, "drop", "position numbers to leave out, such as 1,4; see -list")
	flags.Var(&dropRows, "drop-rows", "rows to leave out, counted from 1 at the top")
	flags.Var(&dropColumns, "drop-columns", "columns to leave out, counted from 1 at the left")
	list := flags.Bool("list", false, "print every position a knob fits, with its number, row and column, and write nothing")
	margin := flags.Float64("margin", 0, "least distance from a knob to the outline, in mm")
	pointed := flags.Bool("pointed", false, "the wall's cells have a corner at the top, not a flat face")
	thickness := flags.Float64("thickness", hsw.DefaultThickness, "plate thickness in mm")
	knobsOnly := flags.Bool("knobs-only", false, "write the knobs without a plate, to join to your own part")
	output := flags.String("o", "", "output file: .stl or .3mf; -knobs-only needs .3mf")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("unexpected arguments")
	}
	ext := strings.ToLower(filepath.Ext(*output))
	if !*list && ext != ".3mf" && (ext != ".stl" || *knobsOnly) {
		return errors.New("-o must name a .3mf file, or a .stl file for a plate")
	}

	p := hsw.Params{Count: *count, Gap: *gap, Drop: drop, DropRows: dropRows, DropColumns: dropColumns, Margin: *margin}
	if *pointed {
		p.Orientation = hsw.PointTop
	}
	switch {
	case (*rect == "") == (*outline == ""):
		return errors.New("give one of -rect and -outline")
	case *rect != "":
		var width, height float64
		if _, err := fmt.Sscanf(strings.ToLower(*rect), "%gx%g", &width, &height); err != nil {
			return fmt.Errorf("-rect %q: %w", *rect, err)
		}
		p.Outline = hsw.Rect(width, height)
	default:
		var err error
		if p.Outline, p.Holes, err = readOutline(*outline); err != nil {
			return err
		}
	}

	// A plate keeps its knobs off its edge chamfer, so -list and a plate number the same positions.
	if !*knobsOnly {
		p.Margin = max(p.Margin, hsw.MinPlateMargin)
	}
	if *list {
		return printPositions(out, p)
	}

	doc := decad.New()
	var bodies []*decad.Body
	var centres []hsw.Point
	if *knobsOnly {
		f, err := r3.NewFrame(r3.Vec{}, r3.Vec{X: 1}, r3.Vec{Y: 1})
		if err != nil {
			return err
		}
		knobs, err := hsw.Place(ctx, doc, p, f)
		if err != nil {
			return err
		}
		bodies, centres = knobs.Bodies, knobs.Centres
	} else {
		d, err := hsw.BuildDemo(ctx, doc, p, *thickness)
		if err != nil {
			return err
		}
		bodies, centres = []*decad.Body{d.Plate}, d.Centres
	}

	file, err := os.Create(*output)
	if err != nil {
		return err
	}
	if ext == ".stl" {
		err = export.STL(ctx, file, bodies[0], units.Millimeters(chord))
	} else {
		items := make([]export.ThreeMFItem, len(bodies))
		for i, b := range bodies {
			items[i] = export.ThreeMFItem{Name: fmt.Sprintf("knob %d", i+1), Body: b, Placement: r3.Identity()}
		}
		err = export.ThreeMFItems(ctx, file, items, units.Millimeters(chord))
	}
	if err := errors.Join(err, file.Close()); err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "%d knobs written to %s\n", len(centres), *output)
	return err
}

func printPositions(out io.Writer, p hsw.Params) error {
	all, err := hsw.Positions(p)
	if err != nil {
		return err
	}
	for _, q := range all {
		if _, err := fmt.Fprintf(out, "%d: row %d, column %d, at %.1f, %.1f\n", q.Number, q.Row, q.Column, q.At.U,
			q.At.V); err != nil {
			return err
		}
	}
	return nil
}

// numbers is a comma-separated list of whole numbers given as a flag.
type numbers []int

func (n *numbers) String() string { return fmt.Sprint([]int(*n)) }

// Set adds the numbers of one flag.
func (n *numbers) Set(s string) error {
	for _, field := range strings.Split(s, ",") {
		v, err := strconv.Atoi(strings.TrimSpace(field))
		if err != nil {
			return err
		}
		*n = append(*n, v)
	}
	return nil
}

// readOutline reads the outline and holes: "U V" per line, blank lines between polygons, # starting a comment.
func readOutline(path string) ([]hsw.Point, [][]hsw.Point, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = file.Close() }()
	var rings [][]hsw.Point
	var ring []hsw.Point
	scan := bufio.NewScanner(file)
	for n := 1; scan.Scan(); n++ {
		line, _, comment := strings.Cut(scan.Text(), "#")
		fields := strings.Fields(strings.ReplaceAll(line, ",", " "))
		if len(fields) == 0 {
			if !comment && len(ring) > 0 {
				rings, ring = append(rings, ring), nil
			}
			continue
		}
		if len(fields) != 2 {
			return nil, nil, fmt.Errorf("%s:%d: want two numbers", path, n)
		}
		u, errU := strconv.ParseFloat(fields[0], 64)
		v, errV := strconv.ParseFloat(fields[1], 64)
		if err := errors.Join(errU, errV); err != nil {
			return nil, nil, fmt.Errorf("%s:%d: %w", path, n, err)
		}
		ring = append(ring, hsw.Point{U: u, V: v})
	}
	if err := scan.Err(); err != nil {
		return nil, nil, err
	}
	if len(ring) > 0 {
		rings = append(rings, ring)
	}
	if len(rings) == 0 {
		return nil, nil, fmt.Errorf("%s: no corners", path)
	}
	return rings[0], rings[1:], nil
}
