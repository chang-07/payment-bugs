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

type finding02Signer struct {
	key solana.PrivateKey
}

func (s *finding02Signer) Address() solana.PublicKey { return s.key.PublicKey() }

func (s *finding02Signer) SignTransaction(_ context.Context, tx *solana.Transaction) error {
	msg, err := tx.Message.MarshalBinary()
	if err != nil {
		return err
	}
	sig, err := s.key.Sign(msg)
	if err != nil {
		return err
	}
	idx, err := tx.GetAccountIndex(s.key.PublicKey())
	if err != nil {
		return err
	}
	if len(tx.Signatures) <= int(idx) {
		grown := make([]solana.Signature, idx+1)
		copy(grown, tx.Signatures)
		tx.Signatures = grown
	}
	tx.Signatures[idx] = sig
	return nil
}

// finding02RPC serves getAccountInfo for a mint owned by mintOwner.
func finding02RPC(t *testing.T, mintOwner solana.PublicKey) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Method string      `json:"method"`
			ID     interface{} `json:"id"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		w.Header().Set("Content-Type", "application/json")

		switch req.Method {
		case "getAccountInfo":
			mint := token.Mint{Supply: 1000000000000, Decimals: 6, IsInitialized: true}
			buf := new(bytes.Buffer)
			if err := mint.MarshalWithEncoder(bin.NewBinEncoder(buf)); err != nil {
				raw := make([]byte, 82)
				raw[44] = 6
				raw[45] = 1
				buf = bytes.NewBuffer(raw)
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"jsonrpc": "2.0",
				"id":      req.ID,
				"result": map[string]interface{}{
					"context": map[string]interface{}{"slot": 1234},
					"value": map[string]interface{}{
						"data":       []interface{}{base64.StdEncoding.EncodeToString(buf.Bytes()), "base64"},
						"executable": false,
						"lamports":   1000000000,
						"owner":      mintOwner.String(),
						"rentEpoch":  0,
					},
				},
			})
		case "getLatestBlockhash":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"jsonrpc": "2.0",
				"id":      req.ID,
				"result": map[string]interface{}{
					"context": map[string]interface{}{"slot": 1234},
					"value": map[string]interface{}{
						"blockhash":            "5Tx8F3jgSHx21CbtjwmdaKPLM5tWmreWAnPrbqHomSJF",
						"lastValidBlockHeight": 12345678,
					},
				},
			})
		default:
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"jsonrpc": "2.0",
				"id":      req.ID,
				"error":   map[string]interface{}{"code": -32601, "message": "Method not found"},
			})
		}
	}))
}

func finding02ATA(t *testing.T, owner, mint, tokenProgram solana.PublicKey) solana.PublicKey {
	t.Helper()
	ata, _, err := solana.FindProgramAddress(
		[][]byte{owner.Bytes(), tokenProgram.Bytes(), mint.Bytes()},
		solana.SPLAssociatedTokenAccountProgramID,
	)
	if err != nil {
		t.Fatal(err)
	}
	return ata
}

// A mint owned by the Token-2022 program (e.g. PYUSD, USDG, CASH — all shipped
// as default assets) can only be moved by a Token-2022 TransferChecked between
// Token-2022 associated token accounts. The client must therefore build the
// transfer with the mint's owning token program.
func TestFinding02_Token2022MintUsesToken2022ProgramAndATAs(t *testing.T) {
	server := finding02RPC(t, solana.Token2022ProgramID)
	defer server.Close()

	signer := &finding02Signer{key: solana.NewWallet().PrivateKey}
	scheme := NewExactSvmScheme(signer, &svm.ClientConfig{RPCURL: server.URL})

	mint := solana.MustPublicKeyFromBase58("2b1kV6DkPAnxd5ixfnxCpjxmKwqjjaYmCZfHsFu24GXo") // PYUSD (Token-2022)
	payTo := solana.NewWallet().PublicKey()
	feePayer := solana.NewWallet().PublicKey()

	requirements := types.PaymentRequirements{
		Scheme:            svm.SchemeExact,
		Network:           svm.SolanaMainnetCAIP2,
		Asset:             mint.String(),
		Amount:            "100000",
		PayTo:             payTo.String(),
		MaxTimeoutSeconds: 300,
		Extra: map[string]interface{}{
			"feePayer":        feePayer.String(),
			"recentBlockhash": "5Tx8F3jgSHx21CbtjwmdaKPLM5tWmreWAnPrbqHomSJF",
		},
	}

	payload, err := scheme.CreatePaymentPayload(context.Background(), requirements, x402.PaymentPayloadContext{})
	if err != nil {
		t.Fatalf("CreatePaymentPayload failed: %v", err)
	}

	svmPayload, err := svm.PayloadFromMap(payload.Payload)
	if err != nil {
		t.Fatal(err)
	}
	tx, err := svm.DecodeTransaction(svmPayload.Transaction)
	if err != nil {
		t.Fatal(err)
	}

	var transferProgram solana.PublicKey
	var transferAccounts []*solana.AccountMeta
	found := false
	for _, ix := range tx.Message.Instructions {
		programID, err := tx.Message.Program(ix.ProgramIDIndex)
		if err != nil {
			t.Fatal(err)
		}
		if programID != solana.TokenProgramID && programID != solana.Token2022ProgramID {
			continue
		}
		accounts, err := ix.ResolveInstructionAccounts(&tx.Message)
		if err != nil {
			t.Fatal(err)
		}
		transferProgram = programID
		transferAccounts = accounts
		found = true
		break
	}
	if !found || len(transferAccounts) < 4 {
		t.Fatalf("no token transfer instruction found in the built transaction")
	}

	if transferProgram != solana.Token2022ProgramID {
		t.Errorf("transfer instruction targets token program %s, want Token-2022 %s (the mint's owner)",
			transferProgram, solana.Token2022ProgramID)
	}

	wantSource := finding02ATA(t, signer.Address(), mint, solana.Token2022ProgramID)
	wantDest := finding02ATA(t, payTo, mint, solana.Token2022ProgramID)
	if got := transferAccounts[0].PublicKey; got != wantSource {
		t.Errorf("source token account = %s, want Token-2022 ATA %s", got, wantSource)
	}
	if got := transferAccounts[2].PublicKey; got != wantDest {
		t.Errorf("destination token account = %s, want Token-2022 ATA of payTo %s", got, wantDest)
	}
}
