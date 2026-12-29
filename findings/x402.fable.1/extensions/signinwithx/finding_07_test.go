package signinwithx

import (
	"crypto/ed25519"
	"testing"
)

// Sign-In-With-Solana message layout (SIWS / CAIP-122, the same layout every
// Solana wallet and the other x402 SDKs produce):
//
//	<domain> wants you to sign in with your Solana account:
//	<address>
//	[blank line, statement]
//	blank line
//	URI: ...
//
// i.e. when there is NO statement the address is followed by exactly ONE blank
// line before the "URI:" field. The Go formatter emits two blank lines in that
// case, so the text the server reconstructs differs from what the wallet
// signed and a perfectly valid no-statement SIWS proof is rejected.

func finding07Payload(address string) Payload {
	return Payload{
		Domain:   "api.example.com",
		Address:  address,
		URI:      "https://api.example.com/data",
		Version:  "1",
		ChainID:  SolanaMainnet,
		Type:     SignatureTypeEd25519,
		Nonce:    "abc123xyz",
		IssuedAt: "2026-05-27T00:00:00Z",
	}
}

func finding07StandardMessage(address string) string {
	return "api.example.com wants you to sign in with your Solana account:\n" +
		address + "\n" +
		"\n" +
		"URI: https://api.example.com/data\n" +
		"Version: 1\n" +
		"Chain ID: 5eykt4UsFv8P8NJdTREpY1vzqKqZKvdp\n" +
		"Nonce: abc123xyz\n" +
		"Issued At: 2026-05-27T00:00:00Z"
}

func TestFinding07_SIWSMessageWithoutStatementHasSingleBlankLine(t *testing.T) {
	const address = "6nYoFimREYaxQZZqBv7vbSd6ozGS1J8uhAAgUXPtaYy6"

	got, err := FormatSIWSMessage(finding07Payload(address))
	if err != nil {
		t.Fatalf("FormatSIWSMessage() error = %v", err)
	}
	want := finding07StandardMessage(address)
	if got != want {
		t.Fatalf("SIWS message without statement is not in the standard layout\n got: %q\nwant: %q", got, want)
	}
}

func TestFinding07_StandardSIWSSignatureWithoutStatementVerifies(t *testing.T) {
	seed := make([]byte, ed25519.SeedSize)
	for i := range seed {
		seed[i] = byte(i + 7)
	}
	priv := ed25519.NewKeyFromSeed(seed)
	pub := priv.Public().(ed25519.PublicKey)
	address := EncodeBase58(pub)

	// What a standard Solana wallet / other x402 SDK signs for this challenge.
	signature := ed25519.Sign(priv, []byte(finding07StandardMessage(address)))

	payload := finding07Payload(address)
	payload.Signature = EncodeBase58(signature)

	result := VerifySignature(payload)
	if !result.IsValid {
		t.Fatalf("valid SIWS signature over the standard no-statement message was rejected: %s (%s)",
			result.InvalidReason, result.InvalidMessage)
	}
	if result.Payer != address {
		t.Fatalf("payer = %q, want %q", result.Payer, address)
	}
}
