package main

// CI: isolated-tests

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lestrrat-3d/decad-gallery/internal/viewer"
	"github.com/stretchr/testify/require"
)

func TestSelectParts(t *testing.T) {
	parts := []viewer.Part{{Name: "a", Group: []string{"Shell", "Outer"}}, {Name: "b", Group: []string{"Core"}}}
	selected, err := selectParts(parts, []string{"a"}, "Shell")
	require.NoError(t, err)
	require.Len(t, selected, 1)
	require.Equal(t, "a", selected[0].Name)
	_, err = selectParts(parts, []string{"missing"}, "")
	require.ErrorContains(t, err, "unknown part")
	_, err = selectParts(parts, []string{"a"}, "Core")
	require.ErrorContains(t, err, "no parts")
}

func TestListingAndInvalidFlags(t *testing.T) {
	var out bytes.Buffer
	require.NoError(t, run(t.Context(), []string{"pinring", "--list"}, &out))
	require.Contains(t, out.String(), "pinring\t")
	require.ErrorContains(t, run(t.Context(), []string{"pinring", "--parts-only"}, &out), "does not support")
	require.Error(t, run(t.Context(), []string{"pinring", "--bad"}, &out))
	require.ErrorContains(t, run(t.Context(), []string{"pinring", "--part", "missing"}, &out), "unknown part")
}

func TestViewerLoad(t *testing.T) {
	for _, tc := range []struct {
		name    string
		status  int
		replace bool
	}{
		{"append", http.StatusOK, false}, {"replace", http.StatusOK, true}, {"too large", http.StatusRequestEntityTooLarge, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				require.Equal(t, "Bearer test-token", r.Header.Get("Authorization"))
				if r.URL.Path == "/api/v1/state" {
					_, _ = w.Write([]byte(`{"generation":"abc"}`))
					return
				}
				calls++
				require.Equal(t, "POST", r.Method)
				require.True(t, strings.HasPrefix(r.Header.Get("Idempotency-Key"), "abc."))
				require.Equal(t, !tc.replace, r.URL.Query().Get("append") == "true")
				w.WriteHeader(tc.status)
			}))
			defer server.Close()
			t.Setenv("DECAD_VIEWER_TOKEN", "test-token")
			args := []string{"pinring", "--url", server.URL}
			if tc.replace {
				args = append(args, "--replace")
			}
			var out bytes.Buffer
			err := run(t.Context(), args, &out)
			if tc.status == http.StatusOK {
				require.NoError(t, err)
				require.Contains(t, out.String(), "Loaded 1")
			} else {
				require.Error(t, err)
				require.Contains(t, out.String(), "413")
			}
			require.Equal(t, 1, calls)
		})
	}
}

func TestBadToken(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusUnauthorized) }))
	defer server.Close()
	t.Setenv("DECAD_VIEWER_TOKEN", "secret")
	var out bytes.Buffer
	err := run(t.Context(), []string{"pinring", "--url", server.URL}, &out)
	require.Error(t, err)
	require.Contains(t, out.String(), "401")
	require.NotContains(t, out.String(), "secret")
}
