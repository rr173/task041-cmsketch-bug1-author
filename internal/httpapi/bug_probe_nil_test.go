package httpapi

import (
	"net/http"
	"testing"
)

func TestProbeEmptyHeavyHittersUsesArray(t *testing.T) {
	srv, c := newTestAPI(t)
	defer srv.Close()
	id := createSketch(t, c, srv.URL, map[string]any{"depth": 2, "width": 8})
	code, body := do(t, c, http.MethodPost, srv.URL+"/sketches/"+id+"/heavyhitters", map[string]any{"threshold": 1})
	if code != http.StatusOK {
		t.Fatalf("code=%d body=%v", code, body)
	}
	if body["items"] == nil {
		t.Fatalf("items=%v want an empty JSON array, not null", body["items"])
	}
	if items, ok := body["items"].([]any); !ok || len(items) != 0 {
		t.Fatalf("items=%v want []", body["items"])
	}
}
