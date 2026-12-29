package facilitator_test

import (
	"context"
	"testing"

	solana "github.com/gagliardetto/solana-go"
	computebudget "github.com/gagliardetto/solana-go/programs/compute-budget"
	"github.com/gagliardetto/solana-go/programs/token"

	"github.com/x402-foundation/x402/go/v2/mechanisms/svm"
	exactfacilitator "github.com/x402-foundation/x402/go/v2/mechanisms/svm/exact/facilitator"
	"github.com/x402-foundation/x402/go/v2/types"
)

type finding19FacilitatorSigner struct {
	feePayer solana.PublicKey
}

func (s *finding19FacilitatorSigner) GetAddresses(_ context.Context, _ string) []solana.PublicKey {
	return []solana.PublicKey{s.feePayer}
}
func (s *finding19FacilitatorSigner) SignTransaction(_ context.Context, _ *solana.Transaction, _ solana.PublicKey, _ string) error {
	return nil
}
func (s *finding19FacilitatorSigner) SimulateTransaction(_ context.Context, _ *solana.Transaction, _ string, _ *svm.FacilitatorSimulateTransactionOptions) error {
	return nil
}
func (s *finding19FacilitatorSigner) SendTransaction(_ context.Context, _ *solana.Transaction, _ string) (solana.Signature, error) {
	return solana.Signature{}, nil
}
func (s *finding19FacilitatorSigner) ConfirmTransaction(_ context.Context, _ solana.Signature, _ string) error {
	return nil
}

func TestFinding19_ExactSvmVerifyRejectsThreeInstructionTxMissingRequiredMemo(t *testing.T) {
	payer := solana.NewWallet().PrivateKey
	payTo := solana.NewWallet().PublicKey()
	feePayer := solana.NewWallet().PublicKey()
	mint := solana.NewWallet().PublicKey()
	blockhash := solana.Hash(solana.NewWallet().PublicKey())

	sourceATA, _, err := solana.FindAssociatedTokenAddress(payer.PublicKey(), mint)
	if err != nil {
		t.Fatalf("find source ATA: %v", err)
	}
	destATA, _, err := solana.FindAssociatedTokenAddress(payTo, mint)
	if err != nil {
		t.Fatalf("find dest ATA: %v", err)
	}

	cuLimit, err := computebudget.NewSetComputeUnitLimitInstructionBuilder().SetUnits(200_000).ValidateAndBuild()
	if err != nil {
		t.Fatalf("build cuLimit: %v", err)
	}
	cuPrice, err := computebudget.NewSetComputeUnitPriceInstructionBuilder().SetMicroLamports(1000).ValidateAndBuild()
	if err != nil {
		t.Fatalf("build cuPrice: %v", err)
	}
	transferIx, err := token.NewTransferCheckedInstructionBuilder().
		SetAmount(1_000_000).
		SetDecimals(6).
		SetSourceAccount(sourceATA).
		SetMintAccount(mint).
		SetDestinationAccount(destATA).
		SetOwnerAccount(payer.PublicKey()).
		ValidateAndBuild()
	if err != nil {
		t.Fatalf("build transferIx: %v", err)
	}

	// Build a 3-instruction transaction that completely omits the required Memo instruction.
	tx, err := solana.NewTransactionBuilder().
		AddInstruction(cuLimit).
		AddInstruction(cuPrice).
		AddInstruction(transferIx).
		SetRecentBlockHash(blockhash).
		SetFeePayer(feePayer).
		Build()
	if err != nil {
		t.Fatalf("build tx: %v", err)
	}
	tx.Message.SetVersion(solana.MessageVersionV0)
	msgBytes, err := tx.Message.MarshalBinary()
	if err != nil {
		t.Fatalf("marshal msg: %v", err)
	}
	sig, err := payer.Sign(msgBytes)
	if err != nil {
		t.Fatalf("sign msg: %v", err)
	}
	idx, err := tx.GetAccountIndex(payer.PublicKey())
	if err != nil {
		t.Fatalf("get account index: %v", err)
	}
	tx.Signatures = make([]solana.Signature, tx.Message.Header.NumRequiredSignatures)
	tx.Signatures[idx] = sig

	encodedTx, err := svm.EncodeTransaction(tx)
	if err != nil {
		t.Fatalf("encode tx: %v", err)
	}

	reqs := types.PaymentRequirements{
		Scheme:            svm.SchemeExact,
		Network:           svm.SolanaDevnetCAIP2,
		Asset:             mint.String(),
		Amount:            "1000000",
		PayTo:             payTo.String(),
		MaxTimeoutSeconds: 60,
		Extra: map[string]interface{}{
			"feePayer": feePayer.String(),
			"memo":     "invoice-required-123",
		},
	}

	payload := types.PaymentPayload{
		X402Version: 2,
		Accepted:    reqs,
		Payload:     (&svm.ExactSvmPayload{Transaction: encodedTx}).ToMap(),
	}

	scheme := exactfacilitator.NewExactSvmScheme(&finding19FacilitatorSigner{feePayer: feePayer})
	resp, err := scheme.Verify(context.Background(), payload, reqs, nil)
	if err == nil && resp != nil && resp.IsValid {
		t.Fatalf("expected Verify to reject 3-instruction transaction that omitted required extra.memo=%q, but it returned IsValid=true", reqs.Extra["memo"])
	}
}
