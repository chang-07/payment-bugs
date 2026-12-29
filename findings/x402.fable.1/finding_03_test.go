package x402

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/x402-foundation/x402/go/v2/types"
)

func finding03V2Bytes(t *testing.T) ([]byte, []byte) {
	t.Helper()
	requirements := types.PaymentRequirements{
		Scheme:            "exact",
		Network:           "eip155:8453",
		Asset:             "0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913",
		Amount:            "1000000",
		PayTo:             "0x209693Bc6afc0C5328bA36FaF03C514EF312287C",
		MaxTimeoutSeconds: 300,
	}
	payload := types.PaymentPayload{
		X402Version: 2,
		Payload:     map[string]interface{}{"signature": "0x00"},
		Accepted:    requirements,
	}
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

// A facilitator BeforeVerify hook that aborts supplies both a machine-readable
// Reason and a human-readable Message. For V2 payments the Message must reach
// the caller in VerifyError.InvalidMessage (as it already does for V1).
func TestFinding03_V2BeforeVerifyAbortKeepsMessage(t *testing.T) {
	f := Newx402Facilitator()
	f.OnBeforeVerify(func(FacilitatorVerifyContext) (*FacilitatorBeforeHookResult, error) {
		return &FacilitatorBeforeHookResult{
			Abort:   true,
			Reason:  "payer_blocked",
			Message: "payer address is on the sanctions list",
		}, nil
	})

	payloadBytes, requirementsBytes := finding03V2Bytes(t)
	_, err := f.Verify(context.Background(), payloadBytes, requirementsBytes)
	if err == nil {
		t.Fatal("expected verification to be aborted")
	}
	var ve *VerifyError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *VerifyError, got %T", err)
	}
	if ve.InvalidReason != "payer_blocked" {
		t.Fatalf("InvalidReason = %q, want %q", ve.InvalidReason, "payer_blocked")
	}
	if ve.InvalidMessage != "payer address is on the sanctions list" {
		t.Errorf("InvalidMessage = %q, want the hook's abort message", ve.InvalidMessage)
	}
}

// Same for settlement: the BeforeSettle hook's abort Message must be carried
// in SettleError.ErrorMessage for V2 payments.
func TestFinding03_V2BeforeSettleAbortKeepsMessage(t *testing.T) {
	f := Newx402Facilitator()
	f.OnBeforeSettle(func(FacilitatorSettleContext) (*FacilitatorBeforeHookResult, error) {
		return &FacilitatorBeforeHookResult{
			Abort:   true,
			Reason:  "settlement_paused",
			Message: "settlement is paused for maintenance",
		}, nil
	})

	payloadBytes, requirementsBytes := finding03V2Bytes(t)
	_, err := f.Settle(context.Background(), payloadBytes, requirementsBytes)
	if err == nil {
		t.Fatal("expected settlement to be aborted")
	}
	var se *SettleError
	if !errors.As(err, &se) {
		t.Fatalf("expected *SettleError, got %T", err)
	}
	if se.ErrorReason != "settlement_paused" {
		t.Fatalf("ErrorReason = %q, want %q", se.ErrorReason, "settlement_paused")
	}
	if se.ErrorMessage != "settlement is paused for maintenance" {
		t.Errorf("ErrorMessage = %q, want the hook's abort message", se.ErrorMessage)
	}
}
