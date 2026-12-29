package evm_test

import (
	"math/big"
	"testing"

	"github.com/x402-foundation/x402/go/v2/extensions/eip2612gassponsor"
	"github.com/x402-foundation/x402/go/v2/mechanisms/evm"
)

func TestFinding04_ValidateEip2612PermitAcceptsMaxUint256Deadline(t *testing.T) {
	payer := "0x1111111111111111111111111111111111111111"
	token := "0x036CbD53842c5426634e7929541eC2318f3dCF7e"

	// Standard EIP-2612 "no expiry" deadline: type(uint256).max = 2^256 - 1.
	maxUint256 := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))

	info := &eip2612gassponsor.Info{
		From:      payer,
		Asset:     token,
		Spender:   evm.PERMIT2Address,
		Amount:    "1000000",
		Nonce:     "0",
		Deadline:  maxUint256.String(),
		Signature: "0x" + "112233445566778899001122334455667788990011223344556677889900112233445566778899001122334455667788990011223344556677889900112233441b",
		Version:   "1",
	}

	if reason := evm.ValidateEip2612PermitForPayment(info, payer, token); reason != "" {
		t.Fatalf("expected EIP-2612 permit with MaxUint256 deadline to be valid, got rejection reason %q", reason)
	}
}
