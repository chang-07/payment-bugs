package gin

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	x402 "github.com/x402-foundation/x402/go/v2"
	x402http "github.com/x402-foundation/x402/go/v2/http"
	"github.com/x402-foundation/x402/go/v2/types"
)

type finding05Scheme struct{}

func (finding05Scheme) Scheme() string                     { return "exact" }
func (finding05Scheme) DefaultAssetTransferMethod() string { return x402.SDKDefaultAssetTransferMethod }
func (finding05Scheme) PaymentFlows() map[string]x402.PaymentFlowConfig {
	return map[string]x402.PaymentFlowConfig{
		x402.SDKDefaultAssetTransferMethod: {
			Supported: []x402.PaymentFlowName{x402.PaymentFlowAuthorization},
			Default:   x402.PaymentFlowAuthorization,
		},
	}
}
func (finding05Scheme) ParsePrice(x402.Price, x402.Network) (x402.AssetAmount, error) {
	return x402.AssetAmount{Asset: "USDC", Amount: "1000000"}, nil
}
func (finding05Scheme) EnhancePaymentRequirements(_ context.Context, base types.PaymentRequirements, _ types.SupportedKind, _ []string) (types.PaymentRequirements, error) {
	return base, nil
}

type finding05Facilitator struct {
	settleCalls int
}

func (f *finding05Facilitator) Verify(context.Context, []byte, []byte) (*x402.VerifyResponse, error) {
	return &x402.VerifyResponse{IsValid: true, Payer: "0xpayer"}, nil
}
func (f *finding05Facilitator) Settle(context.Context, []byte, []byte) (*x402.SettleResponse, error) {
	f.settleCalls++
	return &x402.SettleResponse{Success: true, Transaction: "0xtx", Network: "eip155:1", Payer: "0xpayer"}, nil
}
func (f *finding05Facilitator) GetSupported(context.Context) (x402.SupportedResponse, error) {
	return x402.SupportedResponse{
		Kinds:      []x402.SupportedKind{{X402Version: 2, Scheme: "exact", Network: "eip155:1"}},
		Extensions: []string{},
		Signers:    map[string][]string{},
	}, nil
}

func finding05PaymentHeader() string {
	payload := x402.PaymentPayload{
		X402Version: 2,
		Payload:     map[string]interface{}{"sig": "test"},
		Accepted: x402.PaymentRequirements{
			Scheme:            "exact",
			Network:           "eip155:1",
			Asset:             "USDC",
			Amount:            "1000000",
			PayTo:             "0xtest",
			MaxTimeoutSeconds: 300,
		},
	}
	data, _ := json.Marshal(payload)
	return base64.StdEncoding.EncodeToString(data)
}

// A paid request whose Gin handler rejects the call with
// c.AbortWithStatusJSON(...) must deliver that status and body to the client
// (and must not settle). Aborting is the idiomatic Gin way to return an error.
func TestFinding05_AbortedHandlerResponseReachesClient(t *testing.T) {
	gin.SetMode(gin.TestMode)

	facilitator := &finding05Facilitator{}
	routes := x402http.RoutesConfig{
		"POST /api": x402http.RouteConfig{
			Accepts: x402http.PaymentOptions{
				{Scheme: "exact", PayTo: "0xtest", Price: "$1.00", Network: "eip155:1"},
			},
		},
	}

	router := gin.New()
	router.Use(PaymentMiddlewareFromConfig(routes,
		WithFacilitatorClient(facilitator),
		WithScheme("eip155:1", finding05Scheme{}),
		WithSyncFacilitatorOnStart(true),
		WithTimeout(5*time.Second),
	))

	handlerCalled := false
	router.POST("/api", func(c *gin.Context) {
		handlerCalled = true
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "account suspended"})
	})

	req := httptest.NewRequest("POST", "/api", nil)
	req.Header.Set("PAYMENT-SIGNATURE", finding05PaymentHeader())
	req.Host = "example.com"

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if !handlerCalled {
		t.Fatalf("handler was not reached (status %d, body %q); payment should have verified", w.Code, w.Body.String())
	}
	if facilitator.settleCalls != 0 {
		t.Errorf("settlement must not run when the handler fails, got %d settle calls", facilitator.settleCalls)
	}
	if w.Code != http.StatusForbidden {
		t.Errorf("client received status %d, want the handler's %d", w.Code, http.StatusForbidden)
	}
	if !strings.Contains(w.Body.String(), "account suspended") {
		t.Errorf("client received body %q, want the handler's error body", w.Body.String())
	}
}
