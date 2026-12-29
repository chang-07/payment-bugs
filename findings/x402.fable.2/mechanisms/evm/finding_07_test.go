package evm

import (
	"testing"

	"github.com/x402-foundation/x402/go/v2/extensions/eip2612gassponsor"
)

// An EIP-2612 permit deadline is a uint256. Far-future deadlines (commonly
// type(uint256).max, i.e. "never expires") are valid on-chain. The facilitator
// compared the deadline after truncating it to int64, so any deadline >= 2^63
// wrapped around and a perfectly valid gas-sponsored permit was rejected as
// "expired" (the sibling Permit2 deadline check correctly compares big ints).
func TestFinding07_Eip2612FarFutureDeadlineIsNotExpired(t *testing.T) {
	payer := "0x857b06519E91e3A54538791bDbb0E22373e36b66"
	tokenAddress := "0x036CbD53842c5426634e7929541eC2318f3dCF7e"

	deadlines := map[string]string{
		"max uint256": "115792089237316195423570985008687907853269984665640564039457584007913129639935",
		"2^63":        "9223372036854775808",
		"2^64 + 1":    "18446744073709551617",
	}

	for name, deadline := range deadlines {
		t.Run(name, func(t *testing.T) {
			info := &eip2612gassponsor.Info{
				From:      payer,
				Asset:     tokenAddress,
				Spender:   PERMIT2Address,
				Amount:    "115792089237316195423570985008687907853269984665640564039457584007913129639935",
				Nonce:     "0",
				Deadline:  deadline,
				Signature: "0x" + "ab" + "cd" + "ef" + "1234567890abcdef1234567890abcdef12345678",
				Version:   "1",
			}
			if reason := ValidateEip2612PermitForPayment(info, payer, tokenAddress); reason != "" {
				t.Errorf("deadline %s is far in the future, but permit was rejected: %s", deadline, reason)
			}
		})
	}
}
