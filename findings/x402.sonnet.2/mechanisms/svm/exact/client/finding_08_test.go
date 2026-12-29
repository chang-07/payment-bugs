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

type finding08Signer struct{ key solana.PrivateKey }

func (s *finding08Signer) Address() solana.PublicKey { return s.key.PublicKey() }
func (s *finding08Signer) SignTransaction(_ context.Context, tx *solana.Transaction) error {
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
		sigs := make([]solana.Signature, idx+1)
		copy(sigs, tx.Signatures)
		tx.Signatures = sigs
	}
	tx.Signatures[idx] = sig
	return nil
}

// For a Token-2022 mint the client must build the transfer with the Token-2022
// program and the associated token accounts derived for that program; legacy
// token accounts would make the payment fail or move funds from a wrong account.
func TestFinding08_Token2022MintUsesToken2022Program(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Method string      `json:"method"`
			ID     interface{} `json:"id"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		w.Header().Set("Content-Type", "application/json")
		if req.Method != "getAccountInfo" {
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"jsonrpc": "2.0", "id": req.ID,
				"error": map[string]interface{}{"code": -32601, "message": "not found"}})
			return
		}
		buf := new(bytes.Buffer)
		mint := token.Mint{Supply: 1000000, Decimals: 6, IsInitialized: true}
		if err := mint.MarshalWithEncoder(bin.NewBinEncoder(buf)); err != nil {
			t.Errorf("encode mint: %v", err)
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"jsonrpc": "2.0", "id": req.ID,
			"result": map[string]interface{}{
				"context": map[string]interface{}{"slot": 1},
				"value": map[string]interface{}{
					"data":       []interface{}{base64.StdEncoding.EncodeToString(buf.Bytes()), "base64"},
					"executable": false,
					"lamports":   1000000000,
					"owner":      solana.Token2022ProgramID.String(),
					"rentEpoch":  0,
				},
			}})
	}))
	defer srv.Close()

	payer, _ := solana.NewRandomPrivateKey()
	feePayer, _ := solana.NewRandomPrivateKey()
	payTo, _ := solana.NewRandomPrivateKey()
	mint, _ := solana.NewRandomPrivateKey()

	scheme := NewExactSvmScheme(&finding08Signer{key: payer}, &svm.ClientConfig{RPCURL: srv.URL})
	payload, err := scheme.CreatePaymentPayload(context.Background(), types.PaymentRequirements{
		Scheme:  svm.SchemeExact,
		Network: "solana:5eykt4UsFv8P8NJdTREpY1vzqKqZKvdp",
		Asset:   mint.PublicKey().String(),
		PayTo:   payTo.PublicKey().String(),
		Amount:  "1000",
		Extra: map[string]interface{}{
			"feePayer":        feePayer.PublicKey().String(),
			"recentBlockhash": "5Tx8F3jgSHx21CbtjwmdaKPLM5tWmreWAnPrbqHomSJF",
		},
	}, x402.PaymentPayloadContext{})
	if err != nil {
		t.Fatal(err)
	}
	tx, err := svm.DecodeTransaction(payload.Payload["transaction"].(string))
	if err != nil {
		t.Fatal(err)
	}

	findATA := func(owner solana.PublicKey) solana.PublicKey {
		ata, _, err := solana.FindProgramAddress(
			[][]byte{owner.Bytes(), solana.Token2022ProgramID.Bytes(), mint.PublicKey().Bytes()},
			solana.SPLAssociatedTokenAccountProgramID,
		)
		if err != nil {
			t.Fatal(err)
		}
		return ata
	}

	var found bool
	for _, ix := range tx.Message.Instructions {
		program := tx.Message.AccountKeys[ix.ProgramIDIndex]
		if program != solana.TokenProgramID && program != solana.Token2022ProgramID {
			continue
		}
		found = true
		if program != solana.Token2022ProgramID {
			t.Errorf("transfer uses program %s, want Token-2022 %s", program, solana.Token2022ProgramID)
		}
		source := tx.Message.AccountKeys[ix.Accounts[0]]
		dest := tx.Message.AccountKeys[ix.Accounts[2]]
		if source != findATA(payer.PublicKey()) {
			t.Errorf("source token account %s is not the payer's Token-2022 ATA", source)
		}
		if dest != findATA(payTo.PublicKey()) {
			t.Errorf("destination token account %s is not the payee's Token-2022 ATA", dest)
		}
	}
	if !found {
		t.Fatal("no token transfer instruction found")
	}
}
