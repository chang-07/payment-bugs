package x402

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/x402-foundation/x402/go/v2/types"
)

// Finding 01: x402Facilitator.Verify / Settle drop FacilitatorBeforeHookResult.Message
// for V2 payments when a before-hook aborts (the V1 branch forwards it).
// The human-readable abort message never reaches the VerifyError / SettleError.

func finding01Bytes(t *testing.T) ([]byte, []byte) {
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

func TestFinding01_FacilitatorBeforeVerifyAbortKeepsMessageV2(t *testing.T) {
	facilitator := Newx402Facilitator()
	facilitator.OnBeforeVerify(func(ctx FacilitatorVerifyContext) (*FacilitatorBeforeHookResult, error) {
		return &FacilitatorBeforeHookResult{
			Abort:   true,
			Reason:  "blocked_by_policy",
			Message: "payer is on the sanctions list",
		}, nil
	})

	payloadBytes, requirementsBytes := finding01Bytes(t)
	_, err := facilitator.Verify(context.Background(), payloadBytes, requirementsBytes)
	if err == nil {
		t.Fatal("expected verification to be aborted")
	}
	var ve *VerifyError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *VerifyError, got %T", err)
	}
	if ve.InvalidReason != "blocked_by_policy" {
		t.Fatalf("unexpected reason %q", ve.InvalidReason)
	}
	if ve.InvalidMessage != "payer is on the sanctions list" {
		t.Errorf("abort Message lost for V2 verify: got %q", ve.InvalidMessage)
	}
}

func TestFinding01_FacilitatorBeforeSettleAbortKeepsMessageV2(t *testing.T) {
	facilitator := Newx402Facilitator()
	facilitator.OnBeforeSettle(func(ctx FacilitatorSettleContext) (*FacilitatorBeforeHookResult, error) {
		return &FacilitatorBeforeHookResult{
			Abort:   true,
			Reason:  "blocked_by_policy",
			Message: "daily settlement limit reached",
		}, nil
	})

	payloadBytes, requirementsBytes := finding01Bytes(t)
	_, err := facilitator.Settle(context.Background(), payloadBytes, requirementsBytes)
	if err == nil {
		t.Fatal("expected settlement to be aborted")
	}
	var se *SettleError
	if !errors.As(err, &se) {
		t.Fatalf("expected *SettleError, got %T", err)
	}
	if se.ErrorReason != "blocked_by_policy" {
		t.Fatalf("unexpected reason %q", se.ErrorReason)
	}
	if se.ErrorMessage != "daily settlement limit reached" {
		t.Errorf("abort Message lost for V2 settle: got %q", se.ErrorMessage)
	}
}
