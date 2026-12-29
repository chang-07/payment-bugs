package signinwithx

import (
	"crypto/ed25519"
	"testing"
)

// Sign-In With Solana message grammar:
//
//	message = header LF address [ LF LF statement ] [ LF advanced-fields ]
//	advanced-fields = [ LF "URI: " uri ] ...
//
// so when there is no statement exactly ONE blank line separates the address
// from "URI:". (EIP-4361 / SIWE differs and keeps two.) The Go formatter
// reused the SIWE layout and emitted two blank lines, so the message a wallet
// (or any other x402 SDK) signs is not the message the Go server reconstructs:
// a valid Solana sign-in for an already-paid resource is rejected.

func finding06CanonicalMessage(address string) string {
	return "api.example.com wants you to sign in with your Solana account:\n" +
		address + "\n\n" +
		"URI: https://api.example.com/data\n" +
		"Version: 1\n" +
		"Chain ID: 5eykt4UsFv8P8NJdTREpY1vzqKqZKvdp\n" +
		"Nonce: abc123xyz\n" +
		"Issued At: 2026-05-27T00:00:00Z\n" +
		"Expiration Time: 2026-05-27T00:05:00Z\n" +
		"Request ID: request-1\n" +
		"Resources:\n" +
		"- https://api.example.com/data"
}

func TestFinding06_SIWSMessageWithoutStatement(t *testing.T) {
	payload := testSolanaPayload()
	payload.Statement = ""

	got, err := FormatSIWSMessage(payload)
	if err != nil {
		t.Fatalf("FormatSIWSMessage() error = %v", err)
	}

	want := finding06CanonicalMessage(payload.Address)
	if got != want {
		t.Fatalf("message =\n%q\nwant =\n%q", got, want)
	}
}

func TestFinding06_VerifiesWalletSignedSIWSWithoutStatement(t *testing.T) {
	publicKey, privateKey, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatalf("GenerateKey() error = %v", err)
	}

	payload := testSolanaPayload()
	payload.Statement = ""
	payload.Address = EncodeBase58(publicKey)

	// What a standards-following wallet signs for this payload.
	message := finding06CanonicalMessage(payload.Address)
	payload.Signature = EncodeBase58(ed25519.Sign(privateKey, []byte(message)))

	result := VerifySignature(payload)
	if !result.IsValid {
		t.Fatalf("VerifySignature() rejected a valid SIWS signature without statement: %s", result.InvalidMessage)
	}
}
