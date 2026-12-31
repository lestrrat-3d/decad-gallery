// Command viewer-push loads gallery bodies into a connected Decad viewer.
package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/viewer"
	"github.com/lestrrat-3d/decad-gallery/models/bearingdispenser"
	"github.com/lestrrat-3d/decad-gallery/models/cubepuzzle"
	"github.com/lestrrat-3d/decad-gallery/models/disclock"
	"github.com/lestrrat-3d/decad-gallery/models/nandgate"
	"github.com/lestrrat-3d/decad-gallery/models/pinring"
	"github.com/lestrrat-3d/decad/bodywire"
	"github.com/lestrrat-3d/units"
)

const maxBytes = 32 << 20

type names []string

func (n *names) String() string     { return strings.Join(*n, ",") }
func (n *names) Set(s string) error { *n = append(*n, s); return nil }

func build(ctx context.Context, model string) ([]viewer.Part, error) {
	switch model {
	case "bearingdispenser":
		m, err := bearingdispenser.Build(ctx, bearingdispenser.NewDocument(), bearingdispenser.DefaultParams())
		if err != nil {
			return nil, err
		}
		return bearingdispenser.Bodies(m), nil
	case "cubepuzzle":
		m, err := cubepuzzle.Build(ctx, cubepuzzle.NewDocument(), cubepuzzle.DefaultParams())
		if err != nil {
			return nil, err
		}
		return cubepuzzle.Bodies(m), nil
	case "disclock":
		kit, err := disclock.Build(ctx, disclock.NewDocument(), disclock.DefaultParams())
		if err != nil {
			return nil, err
		}
		return disclock.Bodies(kit), nil
	case "nandgate":
		pose := nandgate.SolveTree(nandgate.Inputs{nandgate.Released, nandgate.Released, nandgate.Pressed, nandgate.Pressed})
		parts, err := nandgate.Assemble(ctx, decad.New(), pose)
		if err != nil {
			return nil, err
		}
		return nandgate.Bodies(parts), nil
	case "pinring":
		m, err := pinring.Build(ctx, decad.New(), pinring.DefaultParams())
		if err != nil {
			return nil, err
		}
		return []viewer.Part{{Name: "pinring", Body: m.Body}}, nil
	default:
		return nil, fmt.Errorf("unsupported model %q", model)
	}
}

func selectParts(parts []viewer.Part, selected []string, group string) ([]viewer.Part, error) {
	wanted := make(map[string]struct{}, len(selected))
	for _, name := range selected {
		wanted[name] = struct{}{}
	}
	found := make(map[string]struct{})
	var result []viewer.Part
	for _, p := range parts {
		_, named := wanted[p.Name]
		if named {
			found[p.Name] = struct{}{}
		}
		path := strings.Join(p.Group, "/")
		if (len(wanted) == 0 || named) && (group == "" || path == group || strings.HasPrefix(path, group+"/")) {
			result = append(result, p)
		}
	}
	for name := range wanted {
		if _, ok := found[name]; !ok {
			return nil, fmt.Errorf("unknown part %q", name)
		}
	}
	if len(result) == 0 {
		return nil, errors.New("no parts match filters")
	}
	return result, nil
}

type client struct {
	base, token string
	http        *http.Client
}

func (c client) request(ctx context.Context, method, endpoint string, data []byte, id string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(c.base, "/")+"/api/v1/"+endpoint, bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	if method == http.MethodPost {
		req.Header.Set("Content-Type", "application/octet-stream")
		req.Header.Set("Idempotency-Key", id)
	}
	return c.http.Do(req)
}

func (c client) load(ctx context.Context, name string, data []byte, appendScene bool) error {
	res, err := c.request(ctx, http.MethodGet, "state", nil, "")
	if err != nil {
		return err
	}
	var state struct {
		Generation string `json:"generation"`
	}
	err = json.NewDecoder(io.LimitReader(res.Body, 32768)).Decode(&state)
	_ = res.Body.Close()
	if res.StatusCode != http.StatusOK || err != nil || state.Generation == "" {
		return fmt.Errorf("viewer state: %s; a connected tab and valid credentials are required", res.Status)
	}
	var random [10]byte
	if _, err := rand.Read(random[:]); err != nil {
		return err
	}
	id := fmt.Sprintf("%s.%012x%s", state.Generation, time.Now().UnixMilli(), hex.EncodeToString(random[:]))
	query := url.Values{"name": {name + ".dcs"}}
	if appendScene {
		query.Set("append", "true")
	}
	for {
		res, err = c.request(ctx, http.MethodPost, "command?"+query.Encode(), data, id)
		if err != nil {
			return err
		}
		message, readErr := io.ReadAll(io.LimitReader(res.Body, 32768))
		_ = res.Body.Close()
		if readErr != nil {
			return readErr
		}
		if res.StatusCode == http.StatusOK {
			return nil
		}
		if res.StatusCode != http.StatusTooManyRequests {
			detail := string(message)
			if c.token != "" {
				detail = strings.ReplaceAll(detail, c.token, "[redacted]")
			}
			return fmt.Errorf("viewer load: %s %s", res.Status, detail)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
	}
}

func run(ctx context.Context, args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New("expected model name")
	}
	model := args[0]
	flags := flag.NewFlagSet("viewer-push", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	var parts names
	flags.Var(&parts, "part", "part name")
	group := flags.String("group", "", "group path")
	base := flags.String("url", "http://127.0.0.1:8080", "viewer URL")
	tokenFile := flags.String("token-file", "", "token file")
	replace := flags.Bool("replace", false, "replace scene")
	partsOnly := flags.Bool("parts-only", false, "build parts only")
	list := flags.Bool("list", false, "list parts")
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("unexpected arguments")
	}
	if *partsOnly {
		return fmt.Errorf("%s does not support --parts-only", model)
	}
	start := time.Now()
	all, err := build(ctx, model)
	if err != nil {
		return fmt.Errorf("build %s: %w", model, err)
	}
	_, _ = fmt.Fprintf(out, "Built %s in %s\n", model, time.Since(start).Round(time.Millisecond))
	chosen, err := selectParts(all, parts, *group)
	if err != nil {
		return err
	}
	if *list {
		for _, p := range chosen {
			_, _ = fmt.Fprintf(out, "%s\t%s\n", p.Name, strings.Join(p.Group, "/"))
		}
		return nil
	}
	token := os.Getenv("DECAD_VIEWER_TOKEN")
	if *tokenFile != "" {
		b, err := os.ReadFile(*tokenFile)
		if err != nil {
			return fmt.Errorf("read token file: %w", err)
		}
		token = strings.TrimSpace(string(b))
	}
	c := client{base: *base, token: token, http: &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
	loaded, failed := 0, 0
	for _, p := range chosen {
		if err := ctx.Err(); err != nil {
			return err
		}
		var frame bytes.Buffer
		mesh, err := p.Body.Tessellate(ctx, units.Millimeters(.05), decad.WithVerification(decad.VerifyNone))
		if err == nil && len(mesh.Triangles()) > 200000 {
			err = fmt.Errorf("body exceeds 200000 triangles: %d", len(mesh.Triangles()))
		}
		if err == nil {
			err = bodywire.WriteDisplay(ctx, &frame, p.Body, units.Millimeters(.05), bodywire.WithUnverifiedDisplay())
		}
		if err == nil && frame.Len() > maxBytes {
			err = errors.New("body exceeds 32 MiB upload limit")
		}
		if err == nil && (frame.Len() < 12 || binary.LittleEndian.Uint32(frame.Bytes()[8:12]) > 128<<20) {
			err = errors.New("body exceeds 128 MiB decoded limit or has an invalid frame")
		}
		if err == nil {
			err = c.load(ctx, model+"-"+p.Name, frame.Bytes(), !*replace || loaded > 0)
		}
		if err != nil {
			failed++
			_, _ = fmt.Fprintf(out, "%s [%s]: failed: %v\n", p.Name, strings.Join(p.Group, "/"), err)
			continue
		}
		loaded++
		_, _ = fmt.Fprintf(out, "%s [%s]: loaded (chord 0.05 mm)\n", p.Name, strings.Join(p.Group, "/"))
	}
	_, _ = fmt.Fprintf(out, "Loaded %d; failed %d\n", loaded, failed)
	if failed > 0 || loaded == 0 {
		return errors.New("some parts did not load; successfully loaded parts remain in the scene")
	}
	return nil
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
