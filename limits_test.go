package articlestore

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// A limit above the maximum used to come back as a 200 with the default 100
// rows, so a caller paging until a short page stopped with rows unread.
func TestListRoutesRefuseALimitAboveTheMaximumAndNameIt(t *testing.T) {
	server := newTestServer(t)
	for _, route := range []string{"/articles", "/suggestions"} {
		for _, bad := range []string{"501", "5000", "-1"} {
			status, _, raw := do(t, server, "GET", route+"?limit="+bad, "")
			if status != http.StatusBadRequest {
				t.Errorf("GET %s?limit=%s = %d, want 400: %s", route, bad, status, raw)
			}
		}
		status, _, raw := do(t, server, "GET", route+"?limit=501", "")
		if status == http.StatusBadRequest && !strings.Contains(string(raw), "at most 500") {
			t.Errorf("GET %s?limit=501 does not name the maximum: %s", route, raw)
		}
		if status, _, raw := do(t, server, "GET", route+"?offset=-1", ""); status != http.StatusBadRequest {
			t.Errorf("GET %s?offset=-1 = %d, want 400: %s", route, status, raw)
		}
		if status, _, raw := do(t, server, "GET", route+"?limit=500", ""); status != http.StatusOK {
			t.Errorf("GET %s?limit=500 = %d, want 200: %s", route, status, raw)
		}
	}
}

// suggestionPage is the reply of GET /suggestions.
type suggestionPage struct {
	Suggestions []Suggestion `json:"suggestions"`
	Total       int          `json:"total"`
}

// The radar page lists proposed suggestions; it needs the total and an offset
// to show them all rather than the first page.
func TestSuggestionsPageWithATotal(t *testing.T) {
	server := newTestServer(t)
	for index := 1; index <= 3; index++ {
		body := jsonBody(t, map[string]any{"url": fmt.Sprintf("https://example.com/post-%d", index), "reason": "test"})
		if status, _, raw := do(t, server, "POST", "/suggestions", body); status != http.StatusCreated {
			t.Fatalf("suggest %d = %d: %s", index, status, raw)
		}
	}
	seen := map[string]bool{}
	for offset := 0; offset < 3; offset += 2 {
		status, _, raw := do(t, server, "GET", fmt.Sprintf("/suggestions?status=proposed&limit=2&offset=%d", offset), "")
		if status != http.StatusOK {
			t.Fatalf("list = %d: %s", status, raw)
		}
		got := decode[suggestionPage](t, raw)
		if got.Total != 3 {
			t.Fatalf("total = %d at offset %d, want 3", got.Total, offset)
		}
		for _, suggestion := range got.Suggestions {
			seen[suggestion.ID] = true
		}
	}
	if len(seen) != 3 {
		t.Fatalf("paging by offset saw %d distinct suggestions, want 3: %v", len(seen), seen)
	}
}
