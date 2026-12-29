package gin_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	x402 "github.com/x402-foundation/x402/go/v2"
	x402http "github.com/x402-foundation/x402/go/v2/http"
	x402gin "github.com/x402-foundation/x402/go/v2/http/gin"
	"github.com/x402-foundation/x402/go/v2/types"
)

type finding02SchemeServer struct{}

func (m *finding02SchemeServer) Scheme() string                   { return "exact" }
func (m *finding02SchemeServer) DefaultAssetTransferMethod() string { return x402.SDKDefaultAssetTransferMethod }
func (m *finding02SchemeServer) PaymentFlows() map[string]x402.PaymentFlowConfig {
	auth := x402.PaymentFlowConfig{
		Supported: []x402.PaymentFlowName{x402.PaymentFlowAuthorization},
		Default:   x402.PaymentFlowAuthorization,
	}
	return map[string]x402.PaymentFlowConfig{x402.SDKDefaultAssetTransferMethod: auth}
}
func (m *finding02SchemeServer) ParsePrice(_ x402.Price, _ x402.Network) (x402.AssetAmount, error) {
	return x402.AssetAmount{Asset: "USDC", Amount: "1000000"}, nil
}
func (m *finding02SchemeServer) EnhancePaymentRequirements(_ context.Context, base types.PaymentRequirements, _ types.SupportedKind, _ []string) (types.PaymentRequirements, error) {
	return base, nil
}

type finding02Facilitator struct{}

func (f *finding02Facilitator) Verify(_ context.Context, _, _ []byte) (*x402.VerifyResponse, error) {
	return &x402.VerifyResponse{IsValid: true, Payer: "0xpayer"}, nil
}
func (f *finding02Facilitator) Settle(_ context.Context, _, _ []byte) (*x402.SettleResponse, error) {
	return &x402.SettleResponse{Success: true, Transaction: "0xtx", Network: "eip155:1", Payer: "0xpayer"}, nil
}
func (f *finding02Facilitator) GetSupported(_ context.Context) (x402.SupportedResponse, error) {
	return x402.SupportedResponse{
		Kinds: []x402.SupportedKind{{X402Version: 2, Scheme: "exact", Network: "eip155:1"}},
	}, nil
}

func TestFinding02_GinMiddlewareFlushesAbortedHandlerResponse(t *testing.T) {
	gin.SetMode(gin.TestMode)

	routes := x402http.RoutesConfig{
		"GET /protected": {
			Accepts: x402http.PaymentOptions{
				{Scheme: "exact", PayTo: "0xmerchant", Price: "$1.00", Network: "eip155:1"},
			},
		},
	}

	router := gin.New()
	router.Use(x402gin.PaymentMiddlewareFromConfig(
		routes,
		x402gin.WithFacilitatorClient(&finding02Facilitator{}),
		x402gin.WithScheme("eip155:1", &finding02SchemeServer{}),
		x402gin.WithSyncFacilitatorOnStart(true),
	))
	router.GET("/protected", func(c *gin.Context) {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "access denied"})
	})

	payload := types.PaymentPayload{
		X402Version: 2,
		Accepted: types.PaymentRequirements{
			Scheme:            "exact",
			Network:           "eip155:1",
			Asset:             "USDC",
			Amount:            "1000000",
			PayTo:             "0xmerchant",
			MaxTimeoutSeconds: 300,
		},
		Payload: map[string]interface{}{"sig": "0xabc"},
	}
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("PAYMENT-SIGNATURE", base64.StdEncoding.EncodeToString(payloadBytes))
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected status %d from aborted handler, got %d (body=%q)", http.StatusForbidden, rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "access denied") {
		t.Fatalf("expected response body to contain handler error, got %q", rec.Body.String())
	}
}
