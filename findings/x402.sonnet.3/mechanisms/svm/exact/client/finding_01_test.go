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

// A Token-2022 mint requires the transfer instruction to target the Token-2022
// program and the ATAs to be derived with the Token-2022 program id.
func TestFinding01_Token2022MintUsesToken2022ProgramAndATAs(t *testing.T) {
	const blockhash = "5Tx8F3jgSHx21CbtjwmdaKPLM5tWmreWAnPrbqHomSJF"
	mint := solana.NewWallet().PublicKey()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Method string      `json:"method"`
			ID     interface{} `json:"id"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		w.Header().Set("Content-Type", "application/json")
		var result interface{}
		switch req.Method {
		case "getAccountInfo":
			m := token.Mint{Supply: 1000, Decimals: 6, IsInitialized: true}
			buf := new(bytes.Buffer)
			require.NoError(t, m.MarshalWithEncoder(bin.NewBinEncoder(buf)))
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
				"value":   map[string]interface{}{"blockhash": blockhash, "lastValidBlockHeight": 100},
			}
		default:
			result = nil
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"jsonrpc": "2.0", "id": req.ID, "result": result})
	}))
	defer server.Close()

	signer := &mockClientSigner{keypair: solana.NewWallet().PrivateKey}
	scheme := NewExactSvmScheme(signer, &svm.ClientConfig{RPCURL: server.URL})
	payTo := solana.NewWallet().PublicKey()

	payload, err := scheme.CreatePaymentPayload(context.Background(), types.PaymentRequirements{
		Scheme:            "exact",
		Network:           "solana:EtWTRABZaYq6iMfeYKouRu166VU2xqa1",
		Asset:             mint.String(),
		Amount:            "100000",
		PayTo:             payTo.String(),
		MaxTimeoutSeconds: 3600,
		Extra:             map[string]interface{}{"feePayer": solana.NewWallet().PublicKey().String()},
	}, x402.PaymentPayloadContext{})
	require.NoError(t, err)

	tx, err := svm.DecodeTransaction(payload.Payload["transaction"].(string))
	require.NoError(t, err)

	transfer := tx.Message.Instructions[2]
	progID, err := tx.Message.Program(transfer.ProgramIDIndex)
	require.NoError(t, err)
	require.Equal(t, solana.Token2022ProgramID, progID, "transfer must target the Token-2022 program for a Token-2022 mint")

	accounts, err := transfer.ResolveInstructionAccounts(&tx.Message)
	require.NoError(t, err)

	wantDest, _, err := solana.FindProgramAddress(
		[][]byte{payTo.Bytes(), solana.Token2022ProgramID.Bytes(), mint.Bytes()},
		solana.SPLAssociatedTokenAccountProgramID,
	)
	require.NoError(t, err)
	require.Equal(t, wantDest, accounts[2].PublicKey, "destination ATA must be derived with the Token-2022 program")

	wantSrc, _, err := solana.FindProgramAddress(
		[][]byte{signer.Address().Bytes(), solana.Token2022ProgramID.Bytes(), mint.Bytes()},
		solana.SPLAssociatedTokenAccountProgramID,
	)
	require.NoError(t, err)
	require.Equal(t, wantSrc, accounts[0].PublicKey, "source ATA must be derived with the Token-2022 program")
}
