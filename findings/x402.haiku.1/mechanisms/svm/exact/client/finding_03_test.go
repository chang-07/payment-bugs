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
	"github.com/stretchr/testify/require"

	x402 "github.com/x402-foundation/x402/go/v2"
	"github.com/x402-foundation/x402/go/v2/mechanisms/svm"
	"github.com/x402-foundation/x402/go/v2/types"
)

// A Token-2022 mint must be paid with the Token-2022 program and with
// associated token accounts derived under that program. The client discovers
// the mint owner but must actually use it when building the transfer.
func TestFinding03Token2022PaymentUsesMintTokenProgram(t *testing.T) {
	mint := solana.NewWallet().PublicKey()
	payTo := solana.NewWallet().PublicKey()
	feePayer := solana.NewWallet().PublicKey()
	signerKey := solana.NewWallet().PrivateKey

	srv := httptest.NewServer(token2022RPCHandler(t))
	defer srv.Close()

	scheme := NewExactSvmScheme(&mockClientSigner{keypair: signerKey}, &svm.ClientConfig{RPCURL: srv.URL})
	requirements := types.PaymentRequirements{
		Scheme:  svm.SchemeExact,
		Network: svm.SolanaDevnetCAIP2,
		Asset:   mint.String(),
		Amount:  "1000",
		PayTo:   payTo.String(),
		Extra: map[string]interface{}{
			"feePayer":        feePayer.String(),
			"recentBlockhash": fixedBlockhash,
		},
	}

	payload, err := scheme.CreatePaymentPayload(context.Background(), requirements, x402.PaymentPayloadContext{})
	require.NoError(t, err)

	encoded, ok := payload.Payload["transaction"].(string)
	require.True(t, ok)
	tx, err := svm.DecodeTransaction(encoded)
	require.NoError(t, err)

	var transferProgram solana.PublicKey
	var sourceATA solana.PublicKey
	found := false
	for _, ix := range tx.Message.Instructions {
		prog, err := tx.Message.Program(ix.ProgramIDIndex)
		require.NoError(t, err)
		if prog == solana.TokenProgramID || prog == solana.Token2022ProgramID {
			accounts, err := ix.ResolveInstructionAccounts(&tx.Message)
			require.NoError(t, err)
			transferProgram = prog
			sourceATA = accounts[0].PublicKey
			found = true
		}
	}
	require.True(t, found, "transaction has no token transfer instruction")

	require.Equal(t, solana.Token2022ProgramID.String(), transferProgram.String(),
		"Token-2022 mint must be transferred by the Token-2022 program")

	wantSource := findATAForProgram(t, signerKey.PublicKey(), mint, solana.Token2022ProgramID)
	require.Equal(t, wantSource.String(), sourceATA.String(),
		"source account must be the Token-2022 associated token account of the payer")
}

// findATAForProgram derives the associated token account of wallet for mint
// under the given token program, using the same seeds as the ATA program.
func findATAForProgram(t *testing.T, wallet, mint, program solana.PublicKey) solana.PublicKey {
	t.Helper()
	addr, _, err := solana.FindProgramAddress(
		[][]byte{wallet.Bytes(), program.Bytes(), mint.Bytes()},
		solana.SPLAssociatedTokenAccountProgramID,
	)
	require.NoError(t, err)
	return addr
}

// token2022RPCHandler answers getAccountInfo with a mint owned by Token-2022 and
// getLatestBlockhash with a fixed blockhash.
func token2022RPCHandler(t *testing.T) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Method string `json:"method"`
			ID     any    `json:"id"`
		}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&req))
		w.Header().Set("Content-Type", "application/json")

		var result any
		switch req.Method {
		case "getAccountInfo":
			mint := token.Mint{Decimals: 6, IsInitialized: true}
			buf := new(bytes.Buffer)
			require.NoError(t, mint.MarshalWithEncoder(bin.NewBinEncoder(buf)))
			result = map[string]any{
				"context": map[string]any{"slot": 1},
				"value": map[string]any{
					"data":       []any{base64.StdEncoding.EncodeToString(buf.Bytes()), "base64"},
					"executable": false,
					"lamports":   1000000000,
					"owner":      solana.Token2022ProgramID.String(),
					"rentEpoch":  0,
				},
			}
		case "getLatestBlockhash":
			result = map[string]any{
				"context": map[string]any{"slot": 1},
				"value":   map[string]any{"blockhash": fixedBlockhash, "lastValidBlockHeight": 1},
			}
		default:
			http.Error(w, "unexpected method", http.StatusBadRequest)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": result})
	}
}
