package client

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	solana "github.com/gagliardetto/solana-go"

	x402 "github.com/x402-foundation/x402/go/v2"
	"github.com/x402-foundation/x402/go/v2/mechanisms/svm"
	"github.com/x402-foundation/x402/go/v2/types"
)

type finding16SvmClientSigner struct {
	wallet *solana.Wallet
}

func (s *finding16SvmClientSigner) Address() solana.PublicKey {
	return s.wallet.PublicKey()
}

func (s *finding16SvmClientSigner) SignTransaction(_ context.Context, tx *solana.Transaction) error {
	_, err := tx.PartialSign(func(key solana.PublicKey) *solana.PrivateKey {
		if key.Equals(s.wallet.PublicKey()) {
			return &s.wallet.PrivateKey
		}
		return nil
	})
	return err
}

func TestFinding16_CreatePaymentPayloadUsesToken2022ProgramAndATAs(t *testing.T) {
	// Build valid 82-byte SPL Mint account data with decimals=6, isInitialized=1.
	mintData := make([]byte, 82)
	mintData[44] = 6 // Decimals
	mintData[45] = 1 // IsInitialized
	encodedMintData := base64.StdEncoding.EncodeToString(mintData)

	rpcServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID     interface{} `json:"id"`
			Method string      `json:"method"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		w.Header().Set("Content-Type", "application/json")
		resp := map[string]interface{}{
			"jsonrpc": "2.0",
			"id":      req.ID,
			"result": map[string]interface{}{
				"context": map[string]interface{}{"slot": 1},
				"value": map[string]interface{}{
					"data":       []string{encodedMintData, "base64"},
					"executable": false,
					"lamports":   1461600,
					"owner":      solana.Token2022ProgramID.String(),
					"rentEpoch":  0,
				},
			},
		}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer rpcServer.Close()

	payerWallet := solana.NewWallet()
	mintPubkey := solana.NewWallet().PublicKey()
	payToPubkey := solana.NewWallet().PublicKey()
	feePayerPubkey := solana.NewWallet().PublicKey()

	signer := &finding16SvmClientSigner{wallet: payerWallet}
	scheme := NewExactSvmScheme(signer, &svm.ClientConfig{RPCURL: rpcServer.URL})

	req := types.PaymentRequirements{
		Scheme:            svm.SchemeExact,
		Network:           svm.SolanaDevnetCAIP2,
		Asset:             mintPubkey.String(),
		Amount:            "1000000",
		PayTo:             payToPubkey.String(),
		MaxTimeoutSeconds: 300,
		Extra: map[string]interface{}{
			"feePayer":        feePayerPubkey.String(),
			"recentBlockhash": "5Tx8F3jgSHx21CbtjwmdaKPLM5tWmreWAnPrbqHomSJF",
		},
	}

	payload, err := scheme.CreatePaymentPayload(context.Background(), req, x402.PaymentPayloadContext{})
	if err != nil {
		t.Fatalf("CreatePaymentPayload failed: %v", err)
	}

	svmPayload, err := svm.PayloadFromMap(payload.Payload)
	if err != nil {
		t.Fatalf("PayloadFromMap failed: %v", err)
	}

	tx, err := svm.DecodeTransaction(svmPayload.Transaction)
	if err != nil {
		t.Fatalf("DecodeTransaction failed: %v", err)
	}

	if len(tx.Message.Instructions) < 3 {
		t.Fatalf("expected at least 3 instructions, got %d", len(tx.Message.Instructions))
	}

	transferIx := tx.Message.Instructions[2]
	progID, err := tx.Message.Program(transferIx.ProgramIDIndex)
	if err != nil {
		t.Fatalf("Program lookup failed: %v", err)
	}
	if !progID.Equals(solana.Token2022ProgramID) {
		t.Errorf("TransferChecked program ID = %s, want Token-2022 program %s", progID, solana.Token2022ProgramID)
	}

	accounts, err := transferIx.ResolveInstructionAccounts(&tx.Message)
	if err != nil {
		t.Fatalf("ResolveInstructionAccounts failed: %v", err)
	}
	wantSourceATA, _, err := solana.FindProgramAddress(
		[][]byte{payerWallet.PublicKey().Bytes(), solana.Token2022ProgramID.Bytes(), mintPubkey.Bytes()},
		solana.SPLAssociatedTokenAccountProgramID,
	)
	if err != nil {
		t.Fatalf("derive source Token-2022 ATA: %v", err)
	}
	wantDestATA, _, err := solana.FindProgramAddress(
		[][]byte{payToPubkey.Bytes(), solana.Token2022ProgramID.Bytes(), mintPubkey.Bytes()},
		solana.SPLAssociatedTokenAccountProgramID,
	)
	if err != nil {
		t.Fatalf("derive dest Token-2022 ATA: %v", err)
	}

	if !accounts[0].PublicKey.Equals(wantSourceATA) {
		t.Errorf("source ATA = %s, want Token-2022 ATA %s", accounts[0].PublicKey, wantSourceATA)
	}
	if !accounts[2].PublicKey.Equals(wantDestATA) {
		t.Errorf("destination ATA = %s, want Token-2022 ATA %s", accounts[2].PublicKey, wantDestATA)
	}
}
