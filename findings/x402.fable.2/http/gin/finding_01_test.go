package gin

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	x402 "github.com/x402-foundation/x402/go/v2"
	x402http "github.com/x402-foundation/x402/go/v2/http"
)

// A paid request whose handler rejects it with c.AbortWithStatusJSON (the
// idiomatic Gin way to stop a request) must deliver that status and body to
// the client. The payment middleware buffers the handler response; when the
// handler aborted, the buffered status/body were never flushed, so the client
// received an empty "200 OK" for a request the handler refused (and for which
// no settlement happened).
func TestFinding01_GinAbortedHandlerResponseIsDelivered(t *testing.T) {
	settleCalled := false
	mockClient := &mockFacilitatorClient{
		settleFunc: func(ctx context.Context, payloadBytes []byte, requirementsBytes []byte) (*x402.SettleResponse, error) {
			settleCalled = true
			return &x402.SettleResponse{Success: true, Transaction: "0xtx", Network: "eip155:1", Payer: "0xpayer"}, nil
		},
	}

	routes := x402http.RoutesConfig{
		"POST /api": x402http.RouteConfig{
			Accepts: x402http.PaymentOptions{
				{Scheme: "exact", PayTo: "0xtest", Price: "$1.00", Network: "eip155:1"},
			},
		},
	}

	router := createTestRouter()
	router.Use(PaymentMiddlewareFromConfig(routes,
		WithFacilitatorClient(mockClient),
		WithScheme("eip155:1", &mockSchemeServer{scheme: "exact"}),
		WithSyncFacilitatorOnStart(true),
		WithTimeout(5*time.Second),
	))
	router.POST("/api", func(c *gin.Context) {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "order rejected"})
	})

	req := httptest.NewRequest("POST", "/api", nil)
	req.Header.Set("PAYMENT-SIGNATURE", createPaymentHeader("0xtest"))
	req.Host = "example.com"

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if settleCalled {
		t.Fatalf("settlement must not run when the handler aborts with an error status")
	}
	if w.Code != http.StatusForbidden {
		t.Errorf("status = %d, want %d (the handler's aborted status must reach the client)", w.Code, http.StatusForbidden)
	}
	if !strings.Contains(w.Body.String(), "order rejected") {
		t.Errorf("body = %q, want the handler's aborted response body", w.Body.String())
	}
}
