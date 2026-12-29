package mcp

import (
	"context"
	"testing"
	"time"

	x402 "github.com/x402-foundation/x402/go/v2"
	"github.com/x402-foundation/x402/go/v2/types"
)

// Options.MaxRequestTimeout caps every wait that is derived from the accept's
// maxTimeoutSeconds. The first paid call honours the cap, but the recovery
// retry (the second paid call, made after a corrective PaymentRequired) used
// the raw server-supplied maxTimeoutSeconds, so a server could make the client
// wait far beyond the configured cap while a fresh payment was outstanding.
func TestFinding05_RecoveryRetryHonoursMaxRequestTimeout(t *testing.T) {
	scheme := &hookSchemeMCPClient{scheme: "test-scheme", signalRecover: true}
	paymentClient := x402.Newx402Client().DisableSpendControls()
	paymentClient.Register("eip155:1", scheme)

	req := testPaymentRequirements()
	req.MaxTimeoutSeconds = 86400 // server asks for a full day

	pr := types.PaymentRequired{
		X402Version: 2,
		Accepts:     []types.PaymentRequirements{req},
	}
	caller := &mockMCPCaller{
		callToolResults: []MCPToolResult{
			paymentRequiredMCPToolResult(t, pr),
			{
				Content: []MCPContentItem{{Type: "text", Text: "ok"}},
				Meta: map[string]interface{}{
					MCP_PAYMENT_RESPONSE_META_KEY: map[string]interface{}{
						"success":     true,
						"transaction": "0xtx",
						"network":     "eip155:1",
					},
				},
			},
		},
	}

	const maxWait = 2 * time.Minute
	client := NewX402MCPClient(caller, paymentClient, Options{MaxRequestTimeout: maxWait})
	payload := types.PaymentPayload{X402Version: 2, Accepted: req, Payload: map[string]interface{}{"deposit": true}}

	if _, err := client.CallToolWithPayment(context.Background(), "paid_tool", map[string]interface{}{}, payload); err != nil {
		t.Fatalf("CallToolWithPayment: %v", err)
	}
	if caller.callCount != 2 || len(caller.timeouts) != 2 {
		t.Fatalf("expected the paid call plus one recovery retry, got %d calls", caller.callCount)
	}

	// Sanity: the first paid call is capped.
	if !caller.hasDeadline[0] || caller.timeouts[0] > maxWait+5*time.Second {
		t.Fatalf("first paid call timeout = %v, want <= %v", caller.timeouts[0], maxWait)
	}
	// The recovery retry must be capped the same way.
	if !caller.hasDeadline[1] {
		t.Fatal("expected the recovery retry to carry a deadline")
	}
	if caller.timeouts[1] > maxWait+5*time.Second {
		t.Errorf("recovery retry timeout = %v, want it capped at MaxRequestTimeout (%v)", caller.timeouts[1], maxWait)
	}
}
