package x402

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/x402-foundation/x402/go/v2/types"
)

// A beforeVerify / beforeSettle hook that aborts with a Message must surface
// that message on the returned error for v2 payments, as it already does for v1.
func TestFinding05_FacilitatorV2AbortKeepsHookMessage(t *testing.T) {
	payload := types.PaymentPayload{X402Version: 2, Payload: map[string]interface{}{}}
	requirements := types.PaymentRequirements{Scheme: "exact", Network: "eip155:8453"}
	payloadBytes, _ := json.Marshal(payload)
	requirementsBytes, _ := json.Marshal(requirements)

	t.Run("verify", func(t *testing.T) {
		f := Newx402Facilitator()
		f.OnBeforeVerify(func(FacilitatorVerifyContext) (*FacilitatorBeforeHookResult, error) {
			return &FacilitatorBeforeHookResult{Abort: true, Reason: "blocked", Message: "sanctioned payer"}, nil
		})
		_, err := f.Verify(context.Background(), payloadBytes, requirementsBytes)
		var ve *VerifyError
		if !errors.As(err, &ve) {
			t.Fatalf("expected *VerifyError, got %T", err)
		}
		if ve.InvalidMessage != "sanctioned payer" {
			t.Errorf("InvalidMessage = %q, want %q", ve.InvalidMessage, "sanctioned payer")
		}
	})

	t.Run("settle", func(t *testing.T) {
		f := Newx402Facilitator()
		f.OnBeforeSettle(func(FacilitatorSettleContext) (*FacilitatorBeforeHookResult, error) {
			return &FacilitatorBeforeHookResult{Abort: true, Reason: "blocked", Message: "sanctioned payer"}, nil
		})
		_, err := f.Settle(context.Background(), payloadBytes, requirementsBytes)
		var se *SettleError
		if !errors.As(err, &se) {
			t.Fatalf("expected *SettleError, got %T", err)
		}
		if se.ErrorMessage != "sanctioned payer" {
			t.Errorf("ErrorMessage = %q, want %q", se.ErrorMessage, "sanctioned payer")
		}
	})
}
