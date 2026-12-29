package commands

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestApplyReportsFailedWrites(t *testing.T) {
	for _, tc := range []struct {
		name, summary  string
		create, update int
	}{
		{"both failed", "Apply failed", 400, 422},
		{"update failed", "Applied with errors", 201, 422},
		{"both applied", "Apply Complete", 201, 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				status := tc.create
				switch r.Method {
				case http.MethodGet:
					if strings.HasSuffix(r.URL.Path, "/billing") {
						http.NotFound(w, r)
						return
					}
					status = 200
				case http.MethodPut:
					status = tc.update
				}
				w.WriteHeader(status)
				if status >= 400 {
					fmt.Fprint(w, `{"errors":[{"field":"owner","message":"At least one owner is required"}],"valid":false}`)
					return
				}
				fmt.Fprint(w, `{"success":true}`)
			}))
			defer server.Close()
			useTestProfile(t, server.URL)
			dir := t.TempDir()
			for _, id := range []string{"billing", "ledger"} {
				manifest := fmt.Sprintf("schemaVersion: 1\nservice:\n  id: %s\n  name: %s\n  type: service\n", id, id)
				if err := os.WriteFile(filepath.Join(dir, id+".yaml"), []byte(manifest), 0600); err != nil {
					t.Fatal(err)
				}
			}

			out, err := runRoot(t, "apply", "-I", "-o", "table", "-f", dir)
			if (err != nil) != (tc.update >= 400) || !strings.Contains(out, tc.summary) {
				t.Fatalf("expected %q, got %q (error %v)", tc.summary, out, err)
			}
			if err != nil && (strings.Contains(out, "✓") || !strings.Contains(out, "[2/2] failed ledger: At least one owner is required")) {
				t.Errorf("unexpected failure output: %s", out)
			}
			if tc.create >= 400 && !strings.Contains(out, "[1/2] failed billing: At least one owner is required") {
				t.Errorf("missing create error: %s", out)
			}
		})
	}
}
