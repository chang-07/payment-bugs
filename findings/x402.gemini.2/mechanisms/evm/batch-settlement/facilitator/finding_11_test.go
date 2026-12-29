package facilitator_test

import (
	"context"
	"encoding/hex"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	goethtypes "github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"

	x402 "github.com/x402-foundation/x402/go/v2"
	"github.com/x402-foundation/x402/go/v2/extensions/erc20approvalgassponsor"
	"github.com/x402-foundation/x402/go/v2/mechanisms/evm"
	batchsettlement "github.com/x402-foundation/x402/go/v2/mechanisms/evm/batch-settlement"
	bsclient "github.com/x402-foundation/x402/go/v2/mechanisms/evm/batch-settlement/client"
	bsfacilitator "github.com/x402-foundation/x402/go/v2/mechanisms/evm/batch-settlement/facilitator"
	evmsigners "github.com/x402-foundation/x402/go/v2/signers/evm"
	"github.com/x402-foundation/x402/go/v2/types"
)

type finding11Signer struct {
	addresses             []string
	sendTransactionsCalls int
}

func (s *finding11Signer) GetAddresses() []string { return s.addresses }
func (s *finding11Signer) ReadContract(_ context.Context, _ string, _ []byte, _ string, _ ...interface{}) (interface{}, error) {
	return nil, nil
}
func (s *finding11Signer) VerifyTypedData(_ context.Context, _ string, _ evm.TypedDataDomain, _ map[string][]evm.TypedDataField, _ string, _ map[string]interface{}, _ []byte) (bool, error) {
	return true, nil
}
func (s *finding11Signer) WriteContract(_ context.Context, _ string, _ []byte, _ string, _ []byte, _ ...interface{}) (string, error) {
	return "0x" + strings.Repeat("aa", 32), nil
}
func (s *finding11Signer) SendTransaction(_ context.Context, _ string, _ []byte) (string, error) {
	return "0x" + strings.Repeat("aa", 32), nil
}
func (s *finding11Signer) WaitForTransactionReceipt(_ context.Context, txHash string) (*evm.TransactionReceipt, error) {
	return &evm.TransactionReceipt{Status: evm.TxStatusSuccess, TxHash: txHash}, nil
}
func (s *finding11Signer) GetBalance(_ context.Context, _, _ string) (*big.Int, error) {
	return big.NewInt(1_000_000_000), nil
}
func (s *finding11Signer) GetChainID(_ context.Context) (*big.Int, error) {
	return big.NewInt(84532), nil
}
func (s *finding11Signer) GetCode(_ context.Context, _ string) ([]byte, error) {
	return nil, nil // EOA payer
}
func (s *finding11Signer) SendTransactions(_ context.Context, _ []erc20approvalgassponsor.TransactionRequest) ([]string, error) {
	s.sendTransactionsCalls++
	return []string{"0x" + strings.Repeat("bb", 32), "0x" + strings.Repeat("cc", 32)}, nil
}

func TestFinding11_BatchPermit2DepositRejectsMaliciousErc20ApprovalSignedTx(t *testing.T) {
	privKey, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	clientSigner, err := evmsigners.NewClientSignerFromPrivateKey(hex.EncodeToString(crypto.FromECDSA(privKey)))
	if err != nil {
		t.Fatalf("new client signer: %v", err)
	}
	payerAddr := clientSigner.Address()
	tokenAddr := "0x036CbD53842c5426634e7929541eC2318f3dCF7e"
	receiverAddr := "0x3333333333333333333333333333333333333333"
	receiverAuthAddr := "0x4444444444444444444444444444444444444444"
	attackerContract := common.HexToAddress("0xdeadbeefdeadbeefdeadbeefdeadbeefdeadbeef")
	chainID := big.NewInt(84532)

	// Malicious signed transaction calling an attacker contract instead of token.approve(PERMIT2, ...).
	maliciousTx := goethtypes.NewTx(&goethtypes.DynamicFeeTx{
		ChainID:   chainID,
		Nonce:     0,
		GasTipCap: big.NewInt(1_000_000_000),
		GasFeeCap: big.NewInt(2_000_000_000),
		Gas:       50000,
		To:        &attackerContract,
		Value:     big.NewInt(0),
		Data:      []byte{0xde, 0xad, 0xbe, 0xef},
	})
	signedTx, err := goethtypes.SignTx(maliciousTx, goethtypes.LatestSignerForChainID(chainID), privKey)
	if err != nil {
		t.Fatalf("sign malicious tx: %v", err)
	}
	rawTxBytes, err := signedTx.MarshalBinary()
	if err != nil {
		t.Fatalf("marshal tx: %v", err)
	}

	channelConfig := batchsettlement.ChannelConfig{
		Payer:              payerAddr,
		PayerAuthorizer:    payerAddr,
		Receiver:           receiverAddr,
		ReceiverAuthorizer: receiverAuthAddr,
		Token:              tokenAddr,
		WithdrawDelay:      900,
		Salt:               "0x" + strings.Repeat("00", 32),
	}

	requirements := types.PaymentRequirements{
		Scheme:            batchsettlement.SchemeBatched,
		Network:           "eip155:84532",
		Asset:             tokenAddr,
		Amount:            "100",
		PayTo:             receiverAddr,
		MaxTimeoutSeconds: 300,
		Extra: map[string]interface{}{
			"receiverAuthorizer":  receiverAuthAddr,
			"assetTransferMethod": "permit2",
		},
	}

	// Build a cryptographically genuine Permit2 deposit + voucher payload.
	payload, err := bsclient.CreateBatchedPermit2DepositPayload(
		context.Background(), clientSigner, requirements, channelConfig, "500", "100", nil,
	)
	if err != nil {
		t.Fatalf("CreateBatchedPermit2DepositPayload: %v", err)
	}
	payload.Accepted = requirements
	payload.Extensions = map[string]interface{}{
		erc20approvalgassponsor.ERC20ApprovalGasSponsoring.Key(): map[string]interface{}{
			"info": map[string]interface{}{
				"from":              payerAddr,
				"asset":             tokenAddr,
				"spender":           evm.PERMIT2Address,
				"amount":            evm.MaxUint256().String(),
				"signedTransaction": evm.BytesToHex(rawTxBytes),
				"version":           "1",
			},
		},
	}

	signer := &finding11Signer{addresses: []string{"0x2222222222222222222222222222222222222222"}}
	ext := &erc20approvalgassponsor.Erc20ApprovalFacilitatorExtension{Signer: signer}
	fctx := x402.NewFacilitatorContext(map[string]x402.FacilitatorExtension{ext.Key(): ext})
	scheme := bsfacilitator.NewBatchSettlementEvmScheme(signer, nil)

	settleResp, err := scheme.Settle(context.Background(), payload, requirements, fctx)
	if err == nil && settleResp != nil && settleResp.Success {
		t.Fatalf("Settle accepted and broadcast malicious SignedTransaction targeting attacker contract (sendTransactionsCalls=%d)", signer.sendTransactionsCalls)
	}
	if signer.sendTransactionsCalls > 0 {
		t.Fatalf("facilitator must not broadcast unvalidated malicious SignedTransaction (sendTransactionsCalls=%d)", signer.sendTransactionsCalls)
	}
}
