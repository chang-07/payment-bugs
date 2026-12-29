package imagecashletter

import (
	"bytes"
	"encoding/base64"
	"strings"
	"testing"
	"time"
)

// Finding 03: ImageViewData.DecodeImageData returns extra zero bytes for padded base64.
//
// Base64 text that ends with "=" padding decodes to fewer bytes than the buffer that
// DecodeImageData allocates. The unused tail must not be part of the result, or the
// check image that is written to the file gets extra NUL bytes.
func TestFinding03_DecodeImageDataPaddedBase64(t *testing.T) {
	for _, want := range []string{"hello", "hell", "check image bytes!"} {
		encoded := []byte(base64.StdEncoding.EncodeToString([]byte(want)))
		ivData := NewImageViewData()
		ivData.ImageData = encoded

		got, err := ivData.DecodeImageData()
		if err != nil {
			t.Fatalf("DecodeImageData(%q): %v", encoded, err)
		}
		if !bytes.Equal(got, []byte(want)) {
			t.Errorf("DecodeImageData(%q) = %q, want %q", encoded, got, want)
		}
	}
}

func TestFinding03_WrittenImageHasNoExtraBytes(t *testing.T) {
	ivData := NewImageViewData()
	ivData.EceInstitutionRoutingNumber = "121042882"
	ivData.BundleBusinessDate = time.Date(2024, 3, 5, 0, 0, 0, 0, time.UTC)
	ivData.CycleNumber = "1"
	ivData.LengthImageReferenceKey = "0000"
	ivData.LengthDigitalSignature = "0"
	ivData.LengthImageData = "0000005"
	ivData.ImageData = []byte(base64.StdEncoding.EncodeToString([]byte("hello"))) // aGVsbG8=

	record := ivData.String()
	if strings.Contains(record, "\x00") {
		t.Errorf("record contains NUL bytes that are not part of the image: %q", record)
	}
	if !strings.HasSuffix(record, "0000005hello") {
		t.Errorf("record must end with the 5 image bytes, got tail %q", record[len(record)-16:])
	}
}
