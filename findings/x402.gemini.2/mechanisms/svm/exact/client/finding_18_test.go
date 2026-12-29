package client_test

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
	exactclient "github.com/x402-foundation/x402/go/v2/mechanisms/svm/exact/client"
	"github.com/x402-foundation/x402/go/v2/mechanisms/svm/paymentchannels"
	svmsigners "github.com/x402-foundation/x402/go/v2/signers/svm"
	"github.com/x402-foundation/x402/go/v2/types"
)

func TestFinding18_ExactSvmClientUsesToken2022ProgramAndATAsForToken2022Mint(t *testing.T) {
	payerKey := solana.NewWallet().PrivateKey
	payTo := solana.NewWallet().PublicKey()
	feePayer := solana.NewWallet().PublicKey()
	mint := solana.NewWallet().PublicKey()
	blockhash := solana.Hash(solana.NewWallet().PublicKey())

	// Minimal 82-byte SPL Mint account data with decimals=6 at byte offset 44.
	mintData := make([]byte, 82)
	mintData[44] = 6
	mintData[45] = 1 // is_initialized = true
	mintDataB64 := base64.StdEncoding.EncodeToString(mintData)

	// Local mock RPC returning a Token-2022 owned mint account.
	rpcServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID     interface{} `json:"id"`
			Method string      `json:"method"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		w.Header().Set("Content-Type", "application/json")
		switch req.Method {
		case "getAccountInfo":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"jsonrpc": "2.0",
				"id":      req.ID,
				"result": map[string]interface{}{
					"context": map[string]interface{}{"slot": 1},
					"value": map[string]interface{}{
						"data":       []string{mintDataB64, "base64"},
						"executable": false,
						"lamports":   1461600,
						"owner":      solana.Token2022ProgramID.String(),
						"rentEpoch":  0,
					},
				},
			})
		default:
			t.Errorf("unexpected RPC method: %s", req.Method)
		}
	}))
	defer rpcServer.Close()

	signer, err := svmsigners.NewClientSignerFromPrivateKey(payerKey.String())
	if err != nil {
		t.Fatalf("new client signer: %v", err)
	}
	scheme := exactclient.NewExactSvmScheme(signer, &svm.ClientConfig{RPCURL: rpcServer.URL})

	reqs := types.PaymentRequirements{
		Scheme:            svm.SchemeExact,
		Network:           svm.SolanaDevnetCAIP2,
		Asset:             mint.String(),
		Amount:            "1000000",
		PayTo:             payTo.String(),
		MaxTimeoutSeconds: 60,
		Extra: map[string]interface{}{
			"feePayer":        feePayer.String(),
			"recentBlockhash": blockhash.String(),
		},
	}

	payload, err := scheme.CreatePaymentPayload(context.Background(), reqs, x402.PaymentPayloadContext{})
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
		t.Fatalf("resolve transfer program: %v", err)
	}
	if !progID.Equals(solana.Token2022ProgramID) {
		t.Fatalf("expected TransferChecked program to be Token-2022 (%s), got %s", solana.Token2022ProgramID, progID)
	}

	accounts, err := transferIx.ResolveInstructionAccounts(&tx.Message)
	if err != nil || len(accounts) < 4 {
		t.Fatalf("resolve transfer accounts failed: %v (len=%d)", err, len(accounts))
	}

	wantSourceATA, err := paymentchannels.FindATA(payerKey.PublicKey(), mint, solana.Token2022ProgramID)
	if err != nil {
		t.Fatalf("derive source Token-2022 ATA: %v", err)
	}
	wantDestATA, err := paymentchannels.FindATA(payTo, mint, solana.Token2022ProgramID)
	if err != nil {
		t.Fatalf("derive dest Token-2022 ATA: %v", err)
	}

	if !accounts[0].PublicKey.Equals(wantSourceATA) {
		t.Fatalf("source ATA = %s, want Token-2022 ATA %s", accounts[0].PublicKey, wantSourceATA)
	}
	if !accounts[2].PublicKey.Equals(wantDestATA) {
		t.Fatalf("destination ATA = %s, want Token-2022 ATA %s", accounts[2].PublicKey, wantDestATA)
	}
}
