package notion

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestClientReadsFullSuccessResponse(t *testing.T) {
	longText := strings.Repeat("x", 5000)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Fatalf("unexpected authorization header: %q", r.Header.Get("Authorization"))
		}
		fmt.Fprintf(w, `{"results":[{"id":"page-id","properties":{"Name":{"title":[{"plain_text":%q}]}}}]}`, longText)
	}))
	defer server.Close()

	client := NewClient("test-token", server.Client())
	client.baseURL = server.URL

	resp, err := client.QueryDatabase(context.Background(), "database-id", map[string]any{})
	if err != nil {
		t.Fatalf("QueryDatabase() error = %v", err)
	}
	if len(resp.Results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(resp.Results))
	}
}
