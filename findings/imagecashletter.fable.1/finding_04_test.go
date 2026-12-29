package imagecashletter

import (
	"bytes"
	"encoding/base64"
	"testing"
)

// DecodeImageData must return exactly the decoded bytes. Base64 input whose
// length is not a multiple of three is padded with '=', and the decoded
// result must not carry extra bytes for that padding.
func TestFinding04_DecodeImageDataExactLength(t *testing.T) {
	inputs := [][]byte{
		[]byte("hello"),   // 5 bytes -> one '=' of padding
		[]byte("II*\x00"), // 4 bytes -> two '=' of padding
		{0x49, 0x49, 0x2a, 0x00, 0x08, 0x00, 0x00}, // 7 bytes
	}
	for _, want := range inputs {
		ivData := NewImageViewData()
		ivData.ImageData = []byte(base64.StdEncoding.EncodeToString(want))

		got, err := ivData.DecodeImageData()
		if err != nil {
			t.Fatalf("DecodeImageData(%q): %v", ivData.ImageData, err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("DecodeImageData(%q) = %q (len %d), want %q (len %d)",
				ivData.ImageData, got, len(got), want, len(want))
		}
	}
}
