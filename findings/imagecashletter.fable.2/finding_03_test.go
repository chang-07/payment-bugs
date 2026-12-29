package imagecashletter

import (
	"bytes"
	"encoding/base64"
	"testing"
)

// ImageViewData.DecodeImageData returns the whole decode buffer and not only the
// decoded bytes. When the Base64 text ends with padding ("=") the image gets one or
// two extra zero bytes at the end, so the check image that is written is not the
// image that the user gave.
func TestFinding03_DecodeImageDataPadding(t *testing.T) {
	for _, raw := range []string{"hello", "a", "ab", "check image bytes!", "hello, world"} {
		encoded := base64.StdEncoding.EncodeToString([]byte(raw))
		ivData := &ImageViewData{ImageData: []byte(encoded)}

		decoded, err := ivData.DecodeImageData()
		if err != nil {
			t.Fatalf("DecodeImageData(%q): %v", encoded, err)
		}
		if !bytes.Equal(decoded, []byte(raw)) {
			t.Errorf("DecodeImageData(%q) = %q (%d bytes), want %q (%d bytes)", encoded, decoded, len(decoded), raw, len(raw))
		}
	}
}
