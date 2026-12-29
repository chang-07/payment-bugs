package x402

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/x402-foundation/x402/go/v2/types"
)

// A facilitator before-hook that aborts returns both a Reason and a Message.
// For x402 v1 payloads the Message is propagated into the returned error; for
// x402 v2 payloads it was silently dropped, so the explanation of why a
// payment was refused never reached the caller.

func finding03V2Bytes(t *testing.T) ([]byte, []byte) {
	t.Helper()
	payload := types.PaymentPayload{X402Version: 2, Payload: map[string]interface{}{}}
	requirements := types.PaymentRequirements{Scheme: "exact", Network: "eip155:8453"}
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	requirementsBytes, err := json.Marshal(requirements)
	if err != nil {
		t.Fatal(err)
	}
	return payloadBytes, requirementsBytes
}

func TestFinding03_V2BeforeVerifyAbortKeepsMessage(t *testing.T) {
	facilitator := Newx402Facilitator()
	facilitator.OnBeforeVerify(func(ctx FacilitatorVerifyContext) (*FacilitatorBeforeHookResult, error) {
		return &FacilitatorBeforeHookResult{
			Abort:   true,
			Reason:  "payer_blocked",
			Message: "payer is on the sanctions list",
		}, nil
	})

	payloadBytes, requirementsBytes := finding03V2Bytes(t)
	_, err := facilitator.Verify(context.Background(), payloadBytes, requirementsBytes)
	if err == nil {
		t.Fatal("expected verification to be aborted")
	}
	var ve *VerifyError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *VerifyError, got %T: %v", err, err)
	}
	if ve.InvalidReason != "payer_blocked" {
		t.Fatalf("InvalidReason = %q, want %q", ve.InvalidReason, "payer_blocked")
	}
	if ve.InvalidMessage != "payer is on the sanctions list" {
		t.Errorf("InvalidMessage = %q, want the hook's Message", ve.InvalidMessage)
	}
}

func TestFinding03_V2BeforeSettleAbortKeepsMessage(t *testing.T) {
	facilitator := Newx402Facilitator()
	facilitator.OnBeforeSettle(func(ctx FacilitatorSettleContext) (*FacilitatorBeforeHookResult, error) {
		return &FacilitatorBeforeHookResult{
			Abort:   true,
			Reason:  "gas_too_high",
			Message: "gas price above configured ceiling",
		}, nil
	})

	payloadBytes, requirementsBytes := finding03V2Bytes(t)
	_, err := facilitator.Settle(context.Background(), payloadBytes, requirementsBytes)
	if err == nil {
		t.Fatal("expected settlement to be aborted")
	}
	var se *SettleError
	if !errors.As(err, &se) {
		t.Fatalf("expected *SettleError, got %T: %v", err, err)
	}
	if se.ErrorReason != "gas_too_high" {
		t.Fatalf("ErrorReason = %q, want %q", se.ErrorReason, "gas_too_high")
	}
	if se.ErrorMessage != "gas price above configured ceiling" {
		t.Errorf("ErrorMessage = %q, want the hook's Message", se.ErrorMessage)
	}
}
