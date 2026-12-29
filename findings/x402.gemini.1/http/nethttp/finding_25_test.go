package nethttp_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	x402 "github.com/x402-foundation/x402/go/v2"
	x402http "github.com/x402-foundation/x402/go/v2/http"
	nethttpmw "github.com/x402-foundation/x402/go/v2/http/nethttp"
	"github.com/x402-foundation/x402/go/v2/types"
)

type finding25Facilitator struct{}

func (f *finding25Facilitator) Verify(context.Context, []byte, []byte) (*x402.VerifyResponse, error) {
	return &x402.VerifyResponse{IsValid: true}, nil
}
func (f *finding25Facilitator) Settle(context.Context, []byte, []byte) (*x402.SettleResponse, error) {
	return &x402.SettleResponse{Success: true}, nil
}
func (f *finding25Facilitator) GetSupported(context.Context) (x402.SupportedResponse, error) {
	return x402.SupportedResponse{
		Kinds: []x402.SupportedKind{{X402Version: 2, Scheme: "exact", Network: "eip155:1"}},
	}, nil
}

type finding25Scheme struct{}

func (s *finding25Scheme) Scheme() string { return "exact" }
func (s *finding25Scheme) DefaultAssetTransferMethod() string {
	return x402.SDKDefaultAssetTransferMethod
}
func (s *finding25Scheme) PaymentFlows() map[string]x402.PaymentFlowConfig {
	return map[string]x402.PaymentFlowConfig{
		x402.SDKDefaultAssetTransferMethod: {
			Supported: []x402.PaymentFlowName{x402.PaymentFlowAuthorization},
			Default:   x402.PaymentFlowAuthorization,
		},
	}
}
func (s *finding25Scheme) ParsePrice(x402.Price, x402.Network) (x402.AssetAmount, error) {
	return x402.AssetAmount{Asset: "USDC", Amount: "1000", Extra: map[string]interface{}{}}, nil
}
func (s *finding25Scheme) EnhancePaymentRequirements(_ context.Context, req types.PaymentRequirements, _ types.SupportedKind, _ []string) (types.PaymentRequirements, error) {
	return req, nil
}

func TestFinding25_NetHTTPMiddlewarePreservesCustomUnpaidResponseContentTypeAndBody(t *testing.T) {
	routes := x402http.RoutesConfig{
		"GET /api": x402http.RouteConfig{
			Accepts: x402http.PaymentOptions{{
				Scheme:  "exact",
				PayTo:   "0x2222222222222222222222222222222222222222",
				Price:   "$0.01",
				Network: "eip155:1",
			}},
			UnpaidResponseBody: func(_ context.Context, _ x402http.HTTPRequestContext) (*x402http.UnpaidResponse, error) {
				return &x402http.UnpaidResponse{
					ContentType: "text/plain",
					Body:        "Please pay 0.01 USDC to access /api",
				}, nil
			},
		},
	}

	mw := nethttpmw.PaymentMiddlewareFromConfig(
		routes,
		nethttpmw.WithFacilitatorClient(&finding25Facilitator{}),
		nethttpmw.WithScheme("eip155:1", &finding25Scheme{}),
		nethttpmw.WithSyncFacilitatorOnStart(true),
		nethttpmw.WithTimeout(5*time.Second),
	)

	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api", nil)
	req.Header.Set("Accept", "text/plain")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusPaymentRequired {
		t.Fatalf("expected 402 status, got %d", w.Code)
	}
	if gotCT := w.Header().Get("Content-Type"); !strings.HasPrefix(gotCT, "text/plain") {
		t.Fatalf("expected Content-Type text/plain from UnpaidResponseBody, got %q", gotCT)
	}
	if gotBody := w.Body.String(); gotBody != "Please pay 0.01 USDC to access /api" {
		t.Fatalf("expected raw text/plain body from UnpaidResponseBody, got %q", gotBody)
	}
}
