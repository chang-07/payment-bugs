package client

import (
	"context"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/crypto"

	batchsettlement "github.com/x402-foundation/x402/go/v2/mechanisms/evm/batch-settlement"
	"github.com/x402-foundation/x402/go/v2/types"
)

func TestFinding09_ProcessCorrectiveRejectsForgedVoucherSignatureForStandardClientSigner(t *testing.T) {
	// Standard client signer implementing ClientEvmSignerWithReadContract
	// (NOT FacilitatorEvmSigner, which real client signers never implement).
	key, err := crypto.HexToECDSA("ac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80")
	if err != nil {
		t.Fatalf("parse key: %v", err)
	}
	clientAddr := crypto.PubkeyToAddress(key.PublicKey).Hex()

	signer := &readSigner{
		mockSigner: &mockSigner{address: clientAddr},
		readResult: []interface{}{big.NewInt(1000), big.NewInt(0)},
	}
	scheme := NewBatchSettlementEvmScheme(signer, nil)

	req := defaultRequirements()
	req.Extra["channelState"] = map[string]interface{}{
		"chargedCumulativeAmount": "900",
	}
	// Forged 65-byte signature NOT produced by the client's key.
	req.Extra["voucherState"] = map[string]interface{}{
		"signedMaxClaimable": "900",
		"signature":          "0x" + strings.Repeat("11", 64) + "1b",
	}

	recovered, err := scheme.ProcessCorrectivePaymentRequired(
		context.Background(),
		batchsettlement.ErrCumulativeAmountMismatch,
		[]types.PaymentRequirements{req},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if recovered {
		t.Fatalf("ProcessCorrectivePaymentRequired must reject a forged voucher signature from a malicious server even when signer only implements ClientEvmSignerWithReadContract")
	}
}
