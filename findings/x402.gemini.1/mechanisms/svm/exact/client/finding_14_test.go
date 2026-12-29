package client_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	bin "github.com/gagliardetto/binary"
	solana "github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/programs/token"

	x402 "github.com/x402-foundation/x402/go/v2"
	"github.com/x402-foundation/x402/go/v2/mechanisms/svm"
	exactclient "github.com/x402-foundation/x402/go/v2/mechanisms/svm/exact/client"
	svmsigners "github.com/x402-foundation/x402/go/v2/signers/svm"
	"github.com/x402-foundation/x402/go/v2/types"
)

func TestFinding14_ExactSvmClientUsesToken2022ProgramAndATAs(t *testing.T) {
	clientKey, err := solana.NewRandomPrivateKey()
	if err != nil {
		t.Fatalf("generate client key: %v", err)
	}
	feePayerKey, err := solana.NewRandomPrivateKey()
	if err != nil {
		t.Fatalf("generate fee payer key: %v", err)
	}
	payToKey, err := solana.NewRandomPrivateKey()
	if err != nil {
		t.Fatalf("generate payTo key: %v", err)
	}
	mintKey, err := solana.NewRandomPrivateKey()
	if err != nil {
		t.Fatalf("generate mint key: %v", err)
	}

	// Encode a valid SPL Mint owned by Token-2022.
	var mintBuf bytes.Buffer
	mintData := token.Mint{Decimals: 6, IsInitialized: true}
	if err := bin.NewBinEncoder(&mintBuf).Encode(mintData); err != nil {
		t.Fatalf("encode mint: %v", err)
	}
	mintB64 := base64.StdEncoding.EncodeToString(mintBuf.Bytes())

	rpcServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Method string      `json:"method"`
			ID     interface{} `json:"id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("decode rpc request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch req.Method {
		case "getAccountInfo":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"jsonrpc": "2.0",
				"id":      req.ID,
				"result": map[string]interface{}{
					"context": map[string]interface{}{"slot": 100},
					"value": map[string]interface{}{
						"owner":      solana.Token2022ProgramID.String(),
						"lamports":   1461600,
						"executable": false,
						"data":       []string{mintB64, "base64"},
					},
				},
			})
		case "getLatestBlockhash":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"jsonrpc": "2.0",
				"id":      req.ID,
				"result": map[string]interface{}{
					"context": map[string]interface{}{"slot": 100},
					"value": map[string]interface{}{
						"blockhash":            "5Tx8F3jgSHx21CbtjwmdaKPLM5tWmreWAnPrbqHomSJF",
						"lastValidBlockHeight": 1000,
					},
				},
			})
		default:
			t.Fatalf("unexpected rpc method: %s", req.Method)
		}
	}))
	defer rpcServer.Close()

	signer, err := svmsigners.NewClientSignerFromPrivateKey(clientKey.String())
	if err != nil {
		t.Fatalf("new client signer: %v", err)
	}

	scheme := exactclient.NewExactSvmScheme(signer, &svm.ClientConfig{RPCURL: rpcServer.URL})
	req := types.PaymentRequirements{
		Scheme:  svm.SchemeExact,
		Network: svm.SolanaDevnetCAIP2,
		Asset:   mintKey.PublicKey().String(),
		Amount:  "1000000",
		PayTo:   payToKey.PublicKey().String(),
		Extra: map[string]interface{}{
			"feePayer": feePayerKey.PublicKey().String(),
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

	transferIx := tx.Message.Instructions[2]
	progID, err := tx.Message.Program(transferIx.ProgramIDIndex)
	if err != nil {
		t.Fatalf("resolve transfer program: %v", err)
	}
	if !progID.Equals(solana.Token2022ProgramID) {
		t.Fatalf("transfer instruction program = %s, want Token-2022 program %s", progID, solana.Token2022ProgramID)
	}

	expectedSourceATA, _, err := solana.FindProgramAddress(
		[][]byte{clientKey.PublicKey().Bytes(), solana.Token2022ProgramID.Bytes(), mintKey.PublicKey().Bytes()},
		solana.SPLAssociatedTokenAccountProgramID,
	)
	if err != nil {
		t.Fatalf("derive source ATA: %v", err)
	}
	expectedDestATA, _, err := solana.FindProgramAddress(
		[][]byte{payToKey.PublicKey().Bytes(), solana.Token2022ProgramID.Bytes(), mintKey.PublicKey().Bytes()},
		solana.SPLAssociatedTokenAccountProgramID,
	)
	if err != nil {
		t.Fatalf("derive dest ATA: %v", err)
	}

	accounts, err := transferIx.ResolveInstructionAccounts(&tx.Message)
	if err != nil {
		t.Fatalf("resolve transfer accounts: %v", err)
	}
	if !accounts[0].PublicKey.Equals(expectedSourceATA) {
		t.Fatalf("source ATA = %s, want Token-2022 ATA %s", accounts[0].PublicKey, expectedSourceATA)
	}
	if !accounts[2].PublicKey.Equals(expectedDestATA) {
		t.Fatalf("destination ATA = %s, want Token-2022 ATA %s", accounts[2].PublicKey, expectedDestATA)
	}
}
