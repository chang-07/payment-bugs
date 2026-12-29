package client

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
	"github.com/x402-foundation/x402/go/v2/types"
)

// finding04Token2022RPC serves a mint account owned by the Token-2022 program.
func finding04Token2022RPC(t *testing.T) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Method string      `json:"method"`
			ID     interface{} `json:"id"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		w.Header().Set("Content-Type", "application/json")
		var result interface{}
		switch req.Method {
		case "getAccountInfo":
			mint := token.Mint{Supply: 1, Decimals: 6, IsInitialized: true}
			buf := new(bytes.Buffer)
			if err := mint.MarshalWithEncoder(bin.NewBinEncoder(buf)); err != nil {
				t.Errorf("encode mint: %v", err)
			}
			result = map[string]interface{}{
				"context": map[string]interface{}{"slot": 1},
				"value": map[string]interface{}{
					"data":       []interface{}{base64.StdEncoding.EncodeToString(buf.Bytes()), "base64"},
					"executable": false,
					"lamports":   1000000000,
					"owner":      solana.Token2022ProgramID.String(),
					"rentEpoch":  0,
				},
			}
		case "getLatestBlockhash":
			result = map[string]interface{}{
				"context": map[string]interface{}{"slot": 1},
				"value":   map[string]interface{}{"blockhash": "5Tx8F3jgSHx21CbtjwmdaKPLM5tWmreWAnPrbqHomSJF", "lastValidBlockHeight": 100},
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"jsonrpc": "2.0", "id": req.ID, "result": result})
	}
}

func finding04ATA(t *testing.T, owner, mint, program solana.PublicKey) solana.PublicKey {
	ata, _, err := solana.FindProgramAddress(
		[][]byte{owner.Bytes(), program.Bytes(), mint.Bytes()},
		solana.SPLAssociatedTokenAccountProgramID,
	)
	if err != nil {
		t.Fatal(err)
	}
	return ata
}

// For a Token-2022 mint (e.g. PYUSD/USDG on Solana) the transfer must be a
// Token-2022 TransferChecked between Token-2022 associated token accounts.
func TestFinding04ExactSvmClientUsesToken2022Program(t *testing.T) {
	server := httptest.NewServer(finding04Token2022RPC(t))
	defer server.Close()

	signer := &mockClientSigner{keypair: solana.NewWallet().PrivateKey}
	client := NewExactSvmScheme(signer, &svm.ClientConfig{RPCURL: server.URL})

	mint := solana.MustPublicKeyFromBase58(svm.PYUSDDevnetAddress)
	payTo := solana.NewWallet().PublicKey()
	req := types.PaymentRequirements{
		Scheme:            "exact",
		Network:           svm.SolanaDevnetCAIP2,
		Asset:             mint.String(),
		Amount:            "100000",
		PayTo:             payTo.String(),
		MaxTimeoutSeconds: 60,
		Extra: map[string]interface{}{
			"feePayer":        solana.NewWallet().PublicKey().String(),
			"recentBlockhash": "5Tx8F3jgSHx21CbtjwmdaKPLM5tWmreWAnPrbqHomSJF",
		},
	}
	payload, err := client.CreatePaymentPayload(context.Background(), req, x402.PaymentPayloadContext{})
	if err != nil {
		t.Fatalf("create payload: %v", err)
	}
	txB64, _ := payload.Payload["transaction"].(string)
	tx, err := svm.DecodeTransaction(txB64)
	if err != nil {
		t.Fatal(err)
	}
	transfer := tx.Message.Instructions[2]
	progID, err := tx.Message.Program(transfer.ProgramIDIndex)
	if err != nil {
		t.Fatal(err)
	}
	if !progID.Equals(solana.Token2022ProgramID) {
		t.Fatalf("transfer program = %s, want Token-2022 %s", progID, solana.Token2022ProgramID)
	}
	accounts, err := transfer.ResolveInstructionAccounts(&tx.Message)
	if err != nil {
		t.Fatal(err)
	}
	wantSource := finding04ATA(t, signer.Address(), mint, solana.Token2022ProgramID)
	wantDest := finding04ATA(t, payTo, mint, solana.Token2022ProgramID)
	if !accounts[0].PublicKey.Equals(wantSource) {
		t.Fatalf("source ATA = %s, want Token-2022 ATA %s", accounts[0].PublicKey, wantSource)
	}
	if !accounts[2].PublicKey.Equals(wantDest) {
		t.Fatalf("destination ATA = %s, want Token-2022 ATA %s", accounts[2].PublicKey, wantDest)
	}
}
