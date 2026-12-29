package client

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"context"

	bin "github.com/gagliardetto/binary"
	solana "github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/programs/token"
	"github.com/stretchr/testify/require"

	x402 "github.com/x402-foundation/x402/go/v2"
	"github.com/x402-foundation/x402/go/v2/mechanisms/svm"
	"github.com/x402-foundation/x402/go/v2/types"
)

func token2022RPC(t *testing.T) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Method string      `json:"method"`
			ID     interface{} `json:"id"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		w.Header().Set("Content-Type", "application/json")
		write := func(result interface{}) {
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"jsonrpc": "2.0", "id": req.ID, "result": result})
		}
		switch req.Method {
		case "getAccountInfo":
			mint := token.Mint{Supply: 1000000000000, Decimals: 6, IsInitialized: true}
			buf := new(bytes.Buffer)
			require.NoError(t, mint.MarshalWithEncoder(bin.NewBinEncoder(buf)))
			write(map[string]interface{}{
				"context": map[string]interface{}{"slot": 1},
				"value": map[string]interface{}{
					"data":       []interface{}{base64.StdEncoding.EncodeToString(buf.Bytes()), "base64"},
					"executable": false,
					"lamports":   1000000000,
					"owner":      solana.Token2022ProgramID.String(),
					"rentEpoch":  0,
				},
			})
		default:
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"jsonrpc": "2.0", "id": req.ID,
				"error": map[string]interface{}{"code": -32601, "message": "not found"},
			})
		}
	}
}

// For a Token-2022 mint (PYUSD, USDG, CASH are default assets) the transfer must
// target the Token-2022 program and use Token-2022 associated token accounts,
// otherwise the facilitator rejects the payment (or funds go to a wrong account).
func TestFinding03_Token2022MintUsesToken2022ProgramAndATAs(t *testing.T) {
	server := httptest.NewServer(token2022RPC(t))
	defer server.Close()

	signer := &mockClientSigner{keypair: solana.NewWallet().PrivateKey}
	scheme := NewExactSvmScheme(signer, &svm.ClientConfig{RPCURL: server.URL})

	mint := solana.MustPublicKeyFromBase58(svm.PYUSDDevnetAddress)
	payTo := solana.NewWallet().PublicKey()
	requirements := types.PaymentRequirements{
		Scheme:            "exact",
		Network:           svm.SolanaDevnetCAIP2,
		Asset:             mint.String(),
		Amount:            "100000",
		PayTo:             payTo.String(),
		MaxTimeoutSeconds: 60,
		Extra: map[string]interface{}{
			"feePayer":        solana.NewWallet().PublicKey().String(),
			"recentBlockhash": fixedBlockhash,
		},
	}

	payload, err := scheme.CreatePaymentPayload(context.Background(), requirements, x402.PaymentPayloadContext{})
	require.NoError(t, err)

	tx, err := svm.DecodeTransaction(payload.Payload["transaction"].(string))
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(tx.Message.Instructions), 3)

	transfer := tx.Message.Instructions[2]
	programID, err := tx.Message.Program(transfer.ProgramIDIndex)
	require.NoError(t, err)
	require.Equal(t, solana.Token2022ProgramID.String(), programID.String(), "transfer must use the Token-2022 program")

	accounts, err := transfer.ResolveInstructionAccounts(&tx.Message)
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(accounts), 4)

	wantDest, _, err := solana.FindProgramAddress(
		[][]byte{payTo.Bytes(), solana.Token2022ProgramID.Bytes(), mint.Bytes()},
		solana.SPLAssociatedTokenAccountProgramID,
	)
	require.NoError(t, err)
	require.Equal(t, wantDest.String(), accounts[2].PublicKey.String(), "destination must be the Token-2022 ATA")

	wantSource, _, err := solana.FindProgramAddress(
		[][]byte{signer.Address().Bytes(), solana.Token2022ProgramID.Bytes(), mint.Bytes()},
		solana.SPLAssociatedTokenAccountProgramID,
	)
	require.NoError(t, err)
	require.Equal(t, wantSource.String(), accounts[0].PublicKey.String(), "source must be the Token-2022 ATA")
}
