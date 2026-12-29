package evm

import (
	"testing"

	"github.com/x402-foundation/x402/go/v2/extensions/eip2612gassponsor"
)

// Finding 03: ValidateEip2612PermitForPayment converts the uint256 permit
// deadline with big.Int.Int64(), which wraps for values above MaxInt64.
// A valid, far-in-the-future deadline (e.g. the common "never expires"
// MaxUint256) is reported as expired, so gas-sponsored Permit2 payments
// carrying such a permit are rejected.

func finding03Info(deadline string) *eip2612gassponsor.Info {
	return &eip2612gassponsor.Info{
		From:      "0x857b06519E91e3A54538791bDbb0E22373e36b66",
		Asset:     "0x036CbD53842c5426634e7929541eC2318f3dCF7e",
		Spender:   PERMIT2Address,
		Amount:    "115792089237316195423570985008687907853269984665640564039457584007913129639935",
		Nonce:     "0",
		Deadline:  deadline,
		Signature: "0x2d6a7588d6acca505cbf0d9a4a227e0c52c6c34008c8e8986a1283259764173608a2ce6496642e377d6da8dbbf5836e9bd15092f9ecab05ded3d6293af148b571c",
		Version:   "1",
	}
}

func TestFinding03_Eip2612DeadlineAboveInt64IsNotExpired(t *testing.T) {
	payer := "0x857b06519E91e3A54538791bDbb0E22373e36b66"
	token := "0x036CbD53842c5426634e7929541eC2318f3dCF7e"

	// Sanity: an ordinary far-future deadline is accepted.
	if reason := ValidateEip2612PermitForPayment(finding03Info("99999999999"), payer, token); reason != "" {
		t.Fatalf("baseline permit should be valid, got %q", reason)
	}

	deadlines := map[string]string{
		"MaxUint256": "115792089237316195423570985008687907853269984665640564039457584007913129639935",
		"2^63":       "9223372036854775808",
		"2^64":       "18446744073709551616",
	}
	for name, deadline := range deadlines {
		if reason := ValidateEip2612PermitForPayment(finding03Info(deadline), payer, token); reason != "" {
			t.Errorf("deadline %s is far in the future and must be accepted, got reason %q", name, reason)
		}
	}
}
