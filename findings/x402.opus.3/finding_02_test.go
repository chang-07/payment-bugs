package x402

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/x402-foundation/x402/go/v2/types"
)

// A V2 facilitator BeforeVerify hook abort must carry the hook's Message
// through to the VerifyError, exactly like the V1 path does.
func TestFinding02_FacilitatorV2BeforeVerifyAbortKeepsMessage(t *testing.T) {
	facilitator := Newx402Facilitator()
	facilitator.OnBeforeVerify(func(ctx FacilitatorVerifyContext) (*FacilitatorBeforeHookResult, error) {
		return &FacilitatorBeforeHookResult{Abort: true, Reason: "blocked_payer", Message: "payer is on the deny list"}, nil
	})

	payloadBytes, _ := json.Marshal(types.PaymentPayload{X402Version: 2, Payload: map[string]interface{}{}})
	requirementsBytes, _ := json.Marshal(types.PaymentRequirements{Scheme: "exact", Network: "eip155:8453"})

	_, err := facilitator.Verify(context.Background(), payloadBytes, requirementsBytes)
	var ve *VerifyError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *VerifyError, got %T", err)
	}
	if ve.InvalidReason != "blocked_payer" {
		t.Errorf("reason = %q", ve.InvalidReason)
	}
	if ve.InvalidMessage != "payer is on the deny list" {
		t.Errorf("abort message lost: InvalidMessage = %q", ve.InvalidMessage)
	}
}

// A V2 facilitator BeforeSettle hook abort must carry the hook's Message
// through to the SettleError, exactly like the V1 path does.
func TestFinding02_FacilitatorV2BeforeSettleAbortKeepsMessage(t *testing.T) {
	facilitator := Newx402Facilitator()
	facilitator.OnBeforeSettle(func(ctx FacilitatorSettleContext) (*FacilitatorBeforeHookResult, error) {
		return &FacilitatorBeforeHookResult{Abort: true, Reason: "gas_too_high", Message: "base fee above limit"}, nil
	})

	payloadBytes, _ := json.Marshal(types.PaymentPayload{X402Version: 2, Payload: map[string]interface{}{}})
	requirementsBytes, _ := json.Marshal(types.PaymentRequirements{Scheme: "exact", Network: "eip155:8453"})

	_, err := facilitator.Settle(context.Background(), payloadBytes, requirementsBytes)
	var se *SettleError
	if !errors.As(err, &se) {
		t.Fatalf("expected *SettleError, got %T", err)
	}
	if se.ErrorReason != "gas_too_high" {
		t.Errorf("reason = %q", se.ErrorReason)
	}
	if se.ErrorMessage != "base fee above limit" {
		t.Errorf("abort message lost: ErrorMessage = %q", se.ErrorMessage)
	}
}
