package client_test

import (
	"context"
	"encoding/hex"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/crypto"

	x402 "github.com/x402-foundation/x402/go/v2"
	"github.com/x402-foundation/x402/go/v2/mechanisms/evm"
	batchsettlement "github.com/x402-foundation/x402/go/v2/mechanisms/evm/batch-settlement"
	bsclient "github.com/x402-foundation/x402/go/v2/mechanisms/evm/batch-settlement/client"
	evmsigners "github.com/x402-foundation/x402/go/v2/signers/evm"
	"github.com/x402-foundation/x402/go/v2/types"
)

// finding17ReadOnlyClientSigner implements evm.ClientEvmSignerWithReadContract
// (the standard client signer capability) and does NOT implement FacilitatorEvmSigner.
type finding17ReadOnlyClientSigner struct {
	evm.ClientEvmSigner
	balance      *big.Int
	totalClaimed *big.Int
}

func (s *finding17ReadOnlyClientSigner) ReadContract(_ context.Context, _ string, _ []byte, functionName string, _ ...interface{}) (interface{}, error) {
	if functionName == "channels" {
		return []interface{}{s.balance, s.totalClaimed}, nil
	}
	return nil, nil
}

func TestFinding17_BatchClientRejectsForgedVoucherSignatureDuringCorrective402Recovery(t *testing.T) {
	payerKey, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	baseSigner, err := evmsigners.NewClientSignerFromPrivateKey(hex.EncodeToString(crypto.FromECDSA(payerKey)))
	if err != nil {
		t.Fatalf("new client signer: %v", err)
	}
	signer := &finding17ReadOnlyClientSigner{
		ClientEvmSigner: baseSigner,
		balance:         big.NewInt(10000),
		totalClaimed:    big.NewInt(0),
	}

	storage := bsclient.NewInMemoryClientChannelStorage()
	scheme := bsclient.NewBatchSettlementEvmScheme(signer, &bsclient.BatchSettlementEvmSchemeOptions{
		Storage:           storage,
		DepositMultiplier: 10,
	})

	reqs := types.PaymentRequirements{
		Scheme:            batchsettlement.SchemeBatched,
		Network:           "eip155:8453",
		Asset:             "0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913",
		Amount:            "100",
		PayTo:             "0x3333333333333333333333333333333333333333",
		MaxTimeoutSeconds: 300,
		Extra: map[string]interface{}{
			"name":               "USD Coin",
			"version":            "2",
			"receiverAuthorizer": "0x4444444444444444444444444444444444444444",
		},
	}

	// Create an initial deposit payload so the client knows its channel config and channelId.
	payload, err := scheme.CreatePaymentPayload(context.Background(), reqs, x402.PaymentPayloadContext{})
	if err != nil {
		t.Fatalf("CreatePaymentPayload: %v", err)
	}
	voucherMap, _ := payload.Payload["voucher"].(map[string]interface{})
	channelID, _ := voucherMap["channelId"].(string)

	// Malicious server responds with a corrective 402 claiming chargedCumulativeAmount=5000
	// backed by a completely forged 65-byte signature that the payer NEVER signed.
	forgedSig := "0x" + strings.Repeat("de", 64) + "1b"
	correctiveAccept := reqs
	correctiveAccept.Extra = map[string]interface{}{
		"name":               "USD Coin",
		"version":            "2",
		"receiverAuthorizer": "0x4444444444444444444444444444444444444444",
		"channelState": map[string]interface{}{
			"channelId":               channelID,
			"balance":                 "10000",
			"totalClaimed":            "0",
			"chargedCumulativeAmount": "5000",
		},
		"voucherState": map[string]interface{}{
			"signedMaxClaimable": "5000",
			"signature":          forgedSig,
		},
	}

	res, err := scheme.OnPaymentResponse(context.Background(), x402.PaymentResponseContext{
		Requirements:   reqs,
		PaymentPayload: payload,
		SettleResponse: nil,
		PaymentRequired: &types.PaymentRequired{
			X402Version: 2,
			Error:       batchsettlement.ErrCumulativeAmountMismatch,
			Accepts:     []types.PaymentRequirements{correctiveAccept},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error from OnPaymentResponse: %v", err)
	}
	if res.Recovered {
		session, _ := storage.Get(channelID)
		t.Fatalf("client blindly adopted forged corrective 402 voucher signature without verifying it! stored session=%+v", session)
	}
}
