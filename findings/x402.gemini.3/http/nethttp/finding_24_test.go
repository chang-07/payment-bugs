package nethttp

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	x402 "github.com/x402-foundation/x402/go/v2"
	x402http "github.com/x402-foundation/x402/go/v2/http"
)

func TestFinding24_NetHTTPMiddlewarePreservesCustomUnpaidResponseContentTypeAndBody(t *testing.T) {
	routes := x402http.RoutesConfig{
		"GET /protected": {
			Accepts: x402http.PaymentOptions{
				{
					Scheme:  "exact",
					PayTo:   "0xtest",
					Price:   "$1.00",
					Network: "eip155:1",
				},
			},
			UnpaidResponseBody: func(_ context.Context, _ x402http.HTTPRequestContext) (*x402http.UnpaidResponse, error) {
				return &x402http.UnpaidResponse{
					ContentType: "text/plain",
					Body:        "please pay to access this endpoint",
				}, nil
			},
		},
	}

	mockFacilitator := &mockFacilitatorClient{}
	mockScheme := &mockSchemeServer{scheme: "exact"}

	mw := PaymentMiddlewareFromConfig(
		routes,
		WithFacilitatorClient(mockFacilitator),
		WithScheme(x402.Network("eip155:1"), mockScheme),
		WithSyncFacilitatorOnStart(true),
	)

	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusPaymentRequired {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusPaymentRequired)
	}
	if ct := w.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/plain") {
		t.Fatalf("Content-Type = %q, want prefix \"text/plain\"", ct)
	}
	if body := w.Body.String(); body != "please pay to access this endpoint" {
		t.Fatalf("body = %q, want exact plain text %q", body, "please pay to access this endpoint")
	}
}
