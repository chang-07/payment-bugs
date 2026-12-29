package gin

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	x402http "github.com/x402-foundation/x402/go/v2/http"
)

// An unpaid API request gets a 402 whose payment terms travel in the
// PAYMENT-REQUIRED header and whose JSON body is an (empty) object, as the
// net/http adapter and the other x402 SDKs send. The Gin adapter serialized a
// nil body, so the client received the JSON literal `null`; clients that read
// the 402 body as an object (to look for x402Version/accepts) break on it and
// never get to pay.
func TestFinding09_GinUnpaid402BodyIsJSONObject(t *testing.T) {
	routes := x402http.RoutesConfig{
		"GET /api": x402http.RouteConfig{
			Accepts: x402http.PaymentOptions{
				{Scheme: "exact", PayTo: "0xtest", Price: "$1.00", Network: "eip155:1"},
			},
		},
	}

	router := createTestRouter()
	router.Use(PaymentMiddlewareFromConfig(routes,
		WithFacilitatorClient(&mockFacilitatorClient{}),
		WithScheme("eip155:1", &mockSchemeServer{scheme: "exact"}),
		WithSyncFacilitatorOnStart(true),
		WithTimeout(5*time.Second),
	))
	router.GET("/api", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"data": "protected"})
	})

	req := httptest.NewRequest("GET", "/api", nil)
	req.Header.Set("Accept", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusPaymentRequired {
		t.Fatalf("status = %d, want 402", w.Code)
	}
	if w.Header().Get("PAYMENT-REQUIRED") == "" {
		t.Fatal("expected PAYMENT-REQUIRED header")
	}

	var body map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("402 body %q is not a JSON object: %v", w.Body.String(), err)
	}
	if body == nil || strings.TrimSpace(w.Body.String()) == "null" {
		t.Fatalf("402 body = %q, want a JSON object such as {}", w.Body.String())
	}
}
