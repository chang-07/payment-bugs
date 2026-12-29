package nethttp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	x402http "github.com/x402-foundation/x402/go/v2/http"
)

// Finding 06: RouteConfig.UnpaidResponseBody lets a route return a custom
// 402 response with its own ContentType. The middleware overwrites that
// Content-Type with "application/json", so the configured content type is
// ignored for API (non-browser) clients.

func TestFinding06_UnpaidResponseContentTypeIsHonored(t *testing.T) {
	mockClient := &mockFacilitatorClient{supportedFunc: defaultSupportedFunc()}
	mockServer := &mockSchemeServer{scheme: "exact"}

	routes := x402http.RoutesConfig{
		"GET /api": x402http.RouteConfig{
			Accepts: x402http.PaymentOptions{
				{Scheme: "exact", PayTo: "0xtest", Price: "$1.00", Network: "eip155:1"},
			},
			UnpaidResponseBody: func(ctx context.Context, reqCtx x402http.HTTPRequestContext) (*x402http.UnpaidResponse, error) {
				return &x402http.UnpaidResponse{
					ContentType: "text/plain",
					Body:        "Payment required: 1 USDC",
				}, nil
			},
		},
	}

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]string{"data": "protected"})
	})

	middleware := PaymentMiddlewareFromConfig(routes,
		WithFacilitatorClient(mockClient),
		WithScheme("eip155:1", mockServer),
		WithSyncFacilitatorOnStart(true),
		WithTimeout(5*time.Second),
	)
	wrapped := middleware(handler)

	req := httptest.NewRequest("GET", "/api", nil)
	req.Header.Set("Accept", "application/json")

	w := httptest.NewRecorder()
	wrapped.ServeHTTP(w, req)

	if w.Code != http.StatusPaymentRequired {
		t.Fatalf("expected status 402, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Payment required: 1 USDC") {
		t.Fatalf("expected custom unpaid body, got %q", w.Body.String())
	}
	contentType := w.Header().Get("Content-Type")
	if !strings.HasPrefix(contentType, "text/plain") {
		t.Errorf("configured UnpaidResponse.ContentType ignored: got Content-Type %q, want text/plain", contentType)
	}
}
