package imagecashletter

import (
	"bytes"
	"encoding/base64"
	"testing"
)

// Finding 04: ImageViewData.DecodeImageData returns the whole decode buffer
// (sized by DecodedLen) instead of only the n decoded bytes, so base64
// padding becomes trailing NUL bytes appended to the check image.
func TestFinding04DecodeImageDataLength(t *testing.T) {
	raw := []byte("ab") // base64 "YWI=" has padding
	ivData := NewImageViewData()
	ivData.ImageData = []byte(base64.StdEncoding.EncodeToString(raw))
	ivData.LengthImageData = "0000002"

	decoded, err := ivData.DecodeImageData()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(decoded, raw) {
		t.Errorf("DecodeImageData = %q, want %q", decoded, raw)
	}
	if got := ivData.ImageDataField(); got != string(raw) {
		t.Errorf("ImageDataField = %q, want %q", got, string(raw))
	}
}
