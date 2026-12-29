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

// Finding 09: ExactSvmScheme.CreatePaymentPayload looks up the mint's token
// program (Token vs Token-2022) but then ignores it: the TransferChecked
// instruction is always addressed to the legacy SPL Token program and the
// source/destination associated token accounts are always derived with the
// legacy program id. For a Token-2022 mint (e.g. PYUSD) the payment moves no
// funds / is rejected by the facilitator as a recipient mismatch.

type finding09Signer struct {
	key solana.PrivateKey
}

func (s *finding09Signer) Address() solana.PublicKey { return s.key.PublicKey() }

func (s *finding09Signer) SignTransaction(_ context.Context, tx *solana.Transaction) error {
	messageBytes, err := tx.Message.MarshalBinary()
	if err != nil {
		return err
	}
	signature, err := s.key.Sign(messageBytes)
	if err != nil {
		return err
	}
	if len(tx.Signatures) < int(tx.Message.Header.NumRequiredSignatures) {
		tx.Signatures = make([]solana.Signature, tx.Message.Header.NumRequiredSignatures)
	}
	for i := 0; i < int(tx.Message.Header.NumRequiredSignatures); i++ {
		if tx.Message.AccountKeys[i].Equals(s.key.PublicKey()) {
			tx.Signatures[i] = signature
		}
	}
	return nil
}

// finding09MintRPC serves getAccountInfo for a mint owned by the given token program.
func finding09MintRPC(t *testing.T, owner solana.PublicKey) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Method string      `json:"method"`
			ID     interface{} `json:"id"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		w.Header().Set("Content-Type", "application/json")

		if req.Method != "getAccountInfo" {
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"jsonrpc": "2.0", "id": req.ID,
				"error": map[string]interface{}{"code": -32601, "message": "Method not found: " + req.Method},
			})
			return
		}

		// SPL mint layout (82 bytes): decimals at offset 44, isInitialized at 45.
		mintData := make([]byte, 82)
		mintData[36] = 0x40 // supply (little endian), arbitrary non-zero
		mintData[44] = 6
		mintData[45] = 1
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"jsonrpc": "2.0", "id": req.ID,
			"result": map[string]interface{}{
				"context": map[string]interface{}{"slot": 1234},
				"value": map[string]interface{}{
					"data":       []interface{}{base64.StdEncoding.EncodeToString(mintData), "base64"},
					"executable": false,
					"lamports":   1000000000,
					"owner":      owner.String(),
					"rentEpoch":  0,
				},
			},
		})
	}))
}

func finding09ATA(t *testing.T, owner, mint, tokenProgram solana.PublicKey) solana.PublicKey {
	t.Helper()
	ata, _, err := solana.FindProgramAddress(
		[][]byte{owner.Bytes(), tokenProgram.Bytes(), mint.Bytes()},
		solana.SPLAssociatedTokenAccountProgramID,
	)
	if err != nil {
		t.Fatalf("derive ATA: %v", err)
	}
	return ata
}

func TestFinding09_Token2022MintUsesToken2022ProgramAndATAs(t *testing.T) {
	rpcServer := finding09MintRPC(t, solana.Token2022ProgramID)
	defer rpcServer.Close()

	payerKey, err := solana.NewRandomPrivateKey()
	if err != nil {
		t.Fatal(err)
	}
	feePayerKey, err := solana.NewRandomPrivateKey()
	if err != nil {
		t.Fatal(err)
	}
	payToKey, err := solana.NewRandomPrivateKey()
	if err != nil {
		t.Fatal(err)
	}
	mintKey, err := solana.NewRandomPrivateKey()
	if err != nil {
		t.Fatal(err)
	}
	payer := payerKey.PublicKey()
	payTo := payToKey.PublicKey()
	mint := mintKey.PublicKey()

	scheme := NewExactSvmScheme(&finding09Signer{key: payerKey}, &svm.ClientConfig{RPCURL: rpcServer.URL})

	requirements := types.PaymentRequirements{
		Scheme:            svm.SchemeExact,
		Network:           svm.SolanaDevnetCAIP2,
		Asset:             mint.String(),
		Amount:            "1000000",
		PayTo:             payTo.String(),
		MaxTimeoutSeconds: 300,
		Extra: map[string]interface{}{
			"feePayer":        feePayerKey.PublicKey().String(),
			"recentBlockhash": "5Tx8F3jgSHx21CbtjwmdaKPLM5tWmreWAnPrbqHomSJF",
		},
	}

	payload, err := scheme.CreatePaymentPayload(context.Background(), requirements, x402.PaymentPayloadContext{})
	if err != nil {
		t.Fatalf("CreatePaymentPayload: %v", err)
	}
	encodedTx, _ := payload.Payload["transaction"].(string)
	tx, err := svm.DecodeTransaction(encodedTx)
	if err != nil {
		t.Fatalf("decode transaction: %v", err)
	}
	if len(tx.Message.Instructions) < 3 {
		t.Fatalf("expected at least 3 instructions, got %d", len(tx.Message.Instructions))
	}

	// Locate the token transfer instruction (the one touching the mint).
	var (
		found      bool
		programID  solana.PublicKey
		sourceATA  solana.PublicKey
		destATA    solana.PublicKey
		mintInInst solana.PublicKey
	)
	for _, inst := range tx.Message.Instructions {
		accounts, resolveErr := inst.ResolveInstructionAccounts(&tx.Message)
		if resolveErr != nil || len(accounts) < 4 {
			continue
		}
		if !accounts[1].PublicKey.Equals(mint) {
			continue
		}
		progID, progErr := tx.Message.Program(inst.ProgramIDIndex)
		if progErr != nil {
			t.Fatalf("resolve program: %v", progErr)
		}
		found = true
		programID = progID
		sourceATA = accounts[0].PublicKey
		mintInInst = accounts[1].PublicKey
		destATA = accounts[2].PublicKey
		break
	}
	if !found {
		t.Fatal("no transfer instruction referencing the mint was found")
	}
	if !mintInInst.Equals(mint) {
		t.Fatalf("unexpected mint in transfer: %s", mintInInst)
	}

	if !programID.Equals(solana.Token2022ProgramID) {
		t.Errorf("transfer for a Token-2022 mint must call the Token-2022 program %s, got %s",
			solana.Token2022ProgramID, programID)
	}

	wantSource := finding09ATA(t, payer, mint, solana.Token2022ProgramID)
	wantDest := finding09ATA(t, payTo, mint, solana.Token2022ProgramID)
	if !sourceATA.Equals(wantSource) {
		t.Errorf("source token account: got %s, want Token-2022 ATA %s", sourceATA, wantSource)
	}
	if !destATA.Equals(wantDest) {
		t.Errorf("destination token account: got %s, want Token-2022 ATA %s (payTo would not be paid)", destATA, wantDest)
	}
}
