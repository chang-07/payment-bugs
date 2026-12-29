package evm

import (
	"fmt"
	"math/big"
	"testing"
	"time"

	"github.com/x402-foundation/x402/go/v2/extensions/eip2612gassponsor"
)

func finding09Info(deadline string) *eip2612gassponsor.Info {
	return &eip2612gassponsor.Info{
		From:      "0x857b06519E91e3A54538791bDbb0E22373e36b66",
		Asset:     "0x036CbD53842c5426634e7929541eC2318f3dCF7e",
		Spender:   PERMIT2Address,
		Amount:    "1000000",
		Nonce:     "0",
		Deadline:  deadline,
		Signature: "0x" + fmt.Sprintf("%0130x", 1),
		Version:   "1",
	}
}

// An EIP-2612 permit deadline is a uint256 unix timestamp. Wallets routinely
// sign permits that "never expire" (deadline = type(uint256).max) or use other
// values far beyond the int64 range. Such a deadline is in the future and the
// permit must be accepted. The validator truncates the deadline to int64, so
// these values wrap around to a negative / small number and the permit is
// reported as expired.
func TestFinding09_Eip2612PermitWithLargeUint256DeadlineIsNotExpired(t *testing.T) {
	payer := "0x857b06519E91e3A54538791bDbb0E22373e36b66"
	token := "0x036CbD53842c5426634e7929541eC2318f3dCF7e"

	// Sanity: an ordinary deadline one hour ahead is accepted.
	soon := fmt.Sprintf("%d", time.Now().Unix()+3600)
	if reason := ValidateEip2612PermitForPayment(finding09Info(soon), payer, token); reason != "" {
		t.Fatalf("baseline permit should be valid, got %q", reason)
	}

	maxUint256 := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	twoPow63 := new(big.Int).Lsh(big.NewInt(1), 63)
	twoPow64 := new(big.Int).Lsh(big.NewInt(1), 64)

	for name, deadline := range map[string]*big.Int{
		"max uint256": maxUint256,
		"2^63":        twoPow63,
		"2^64":        twoPow64,
	} {
		reason := ValidateEip2612PermitForPayment(finding09Info(deadline.String()), payer, token)
		if reason != "" {
			t.Errorf("permit with far-future deadline %s (%s) was rejected with %q", name, deadline.String(), reason)
		}
	}
}
