package nethttp_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	x402 "github.com/x402-foundation/x402/go/v2"
	x402http "github.com/x402-foundation/x402/go/v2/http"
	"github.com/x402-foundation/x402/go/v2/http/nethttp"
	"github.com/x402-foundation/x402/go/v2/types"
)

type finding03SchemeServer struct{}

func (m *finding03SchemeServer) Scheme() string                   { return "exact" }
func (m *finding03SchemeServer) DefaultAssetTransferMethod() string { return x402.SDKDefaultAssetTransferMethod }
func (m *finding03SchemeServer) PaymentFlows() map[string]x402.PaymentFlowConfig {
	auth := x402.PaymentFlowConfig{
		Supported: []x402.PaymentFlowName{x402.PaymentFlowAuthorization},
		Default:   x402.PaymentFlowAuthorization,
	}
	return map[string]x402.PaymentFlowConfig{x402.SDKDefaultAssetTransferMethod: auth}
}
func (m *finding03SchemeServer) ParsePrice(_ x402.Price, _ x402.Network) (x402.AssetAmount, error) {
	return x402.AssetAmount{Asset: "USDC", Amount: "1000000"}, nil
}
func (m *finding03SchemeServer) EnhancePaymentRequirements(_ context.Context, base types.PaymentRequirements, _ types.SupportedKind, _ []string) (types.PaymentRequirements, error) {
	return base, nil
}

type finding03Facilitator struct{}

func (f *finding03Facilitator) Verify(_ context.Context, _, _ []byte) (*x402.VerifyResponse, error) {
	return &x402.VerifyResponse{IsValid: true, Payer: "0xpayer"}, nil
}
func (f *finding03Facilitator) Settle(_ context.Context, _, _ []byte) (*x402.SettleResponse, error) {
	return &x402.SettleResponse{Success: true, Transaction: "0xtx", Network: "eip155:1", Payer: "0xpayer"}, nil
}
func (f *finding03Facilitator) GetSupported(_ context.Context) (x402.SupportedResponse, error) {
	return x402.SupportedResponse{
		Kinds: []x402.SupportedKind{{X402Version: 2, Scheme: "exact", Network: "eip155:1"}},
	}, nil
}

func TestFinding03_NetHTTPMiddlewarePreservesCustomUnpaidContentTypeAndBody(t *testing.T) {
	routes := x402http.RoutesConfig{
		"GET /paid": {
			Accepts: x402http.PaymentOptions{
				{Scheme: "exact", PayTo: "0xmerchant", Price: "$1.00", Network: "eip155:1"},
			},
			UnpaidResponseBody: func(_ context.Context, _ x402http.HTTPRequestContext) (*x402http.UnpaidResponse, error) {
				return &x402http.UnpaidResponse{
					ContentType: "text/plain; charset=utf-8",
					Body:        "payment required in plain text",
				}, nil
			},
		},
	}

	mw := nethttp.PaymentMiddlewareFromConfig(
		routes,
		nethttp.WithFacilitatorClient(&finding03Facilitator{}),
		nethttp.WithScheme("eip155:1", &finding03SchemeServer{}),
		nethttp.WithSyncFacilitatorOnStart(true),
	)
	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/paid", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusPaymentRequired {
		t.Fatalf("expected status 402, got %d", rec.Code)
	}
	ct := rec.Header().Get("Content-Type")
	if !strings.HasPrefix(ct, "text/plain") {
		t.Fatalf("expected Content-Type to preserve text/plain, got %q", ct)
	}
	if rec.Body.String() != "payment required in plain text" {
		t.Fatalf("expected raw plain-text body, got %q", rec.Body.String())
	}
}
