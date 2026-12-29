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

type f01Signer struct{ key solana.PrivateKey }

func (s *f01Signer) Address() solana.PublicKey { return s.key.PublicKey() }
func (s *f01Signer) SignTransaction(_ context.Context, tx *solana.Transaction) error {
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
		ns := make([]solana.Signature, idx+1)
		copy(ns, tx.Signatures)
		tx.Signatures = ns
	}
	tx.Signatures[idx] = sig
	return nil
}

// f01Token2022RPC serves a mint account owned by the Token-2022 program.
func f01Token2022RPC(t *testing.T) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
				t.Fatalf("encode mint: %v", err)
			}
			result = map[string]interface{}{
				"context": map[string]interface{}{"slot": 1},
				"value": map[string]interface{}{
					"data":       []interface{}{base64.StdEncoding.EncodeToString(buf.Bytes()), "base64"},
					"executable": false,
					"lamports":   1000000,
					"owner":      solana.Token2022ProgramID.String(),
					"rentEpoch":  0,
				},
			}
		case "getLatestBlockhash":
			result = map[string]interface{}{
				"context": map[string]interface{}{"slot": 1},
				"value": map[string]interface{}{
					"blockhash":            "5Tx8F3jgSHx21CbtjwmdaKPLM5tWmreWAnPrbqHomSJF",
					"lastValidBlockHeight": 100,
				},
			}
		default:
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"jsonrpc": "2.0", "id": req.ID,
				"error": map[string]interface{}{"code": -32601, "message": "nope"}})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"jsonrpc": "2.0", "id": req.ID, "result": result})
	}))
}

func f01ATA(owner, mint, program solana.PublicKey) solana.PublicKey {
	ata, _, err := solana.FindProgramAddress(
		[][]byte{owner.Bytes(), program.Bytes(), mint.Bytes()},
		solana.SPLAssociatedTokenAccountProgramID,
	)
	if err != nil {
		panic(err)
	}
	return ata
}

// A Token-2022 mint (e.g. USDG/PYUSD/CASH) must be paid with a TransferChecked
// instruction for the Token-2022 program, between Token-2022 associated token
// accounts. Otherwise the payment goes to a non-existent account / wrong program.
func TestFinding01_Token2022TransferUsesToken2022ProgramAndATAs(t *testing.T) {
	srv := f01Token2022RPC(t)
	defer srv.Close()

	signer := &f01Signer{key: solana.NewWallet().PrivateKey}
	payTo := solana.NewWallet().PublicKey()
	feePayer := solana.NewWallet().PublicKey()
	mint := solana.MustPublicKeyFromBase58(svm.USDGDevnetAddress)

	scheme := NewExactSvmScheme(signer, &svm.ClientConfig{RPCURL: srv.URL})
	payload, err := scheme.CreatePaymentPayload(context.Background(), types.PaymentRequirements{
		Scheme:            svm.SchemeExact,
		Network:           svm.SolanaDevnetCAIP2,
		Asset:             mint.String(),
		Amount:            "1000",
		PayTo:             payTo.String(),
		MaxTimeoutSeconds: 60,
		Extra: map[string]interface{}{
			"feePayer":        feePayer.String(),
			"recentBlockhash": "5Tx8F3jgSHx21CbtjwmdaKPLM5tWmreWAnPrbqHomSJF",
		},
	}, x402.PaymentPayloadContext{})
	if err != nil {
		t.Fatalf("CreatePaymentPayload: %v", err)
	}
	txB64, _ := payload.Payload["transaction"].(string)
	tx, err := svm.DecodeTransaction(txB64)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(tx.Message.Instructions) < 3 {
		t.Fatalf("unexpected instruction count %d", len(tx.Message.Instructions))
	}
	transfer := tx.Message.Instructions[2]
	program, err := tx.Message.Program(transfer.ProgramIDIndex)
	if err != nil {
		t.Fatal(err)
	}
	if !program.Equals(solana.Token2022ProgramID) {
		t.Errorf("transfer program = %s, want Token-2022 %s", program, solana.Token2022ProgramID)
	}
	accounts, err := transfer.ResolveInstructionAccounts(&tx.Message)
	if err != nil {
		t.Fatal(err)
	}
	wantSource := f01ATA(signer.Address(), mint, solana.Token2022ProgramID)
	wantDest := f01ATA(payTo, mint, solana.Token2022ProgramID)
	if !accounts[0].PublicKey.Equals(wantSource) {
		t.Errorf("source ATA = %s, want Token-2022 ATA %s", accounts[0].PublicKey, wantSource)
	}
	if !accounts[2].PublicKey.Equals(wantDest) {
		t.Errorf("destination ATA = %s, want Token-2022 ATA %s", accounts[2].PublicKey, wantDest)
	}
}
