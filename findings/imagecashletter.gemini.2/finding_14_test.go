package imagecashletter

import (
	"encoding/base64"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFinding14_DecodeImageDataStripsBase64PaddingNulls(t *testing.T) {
	cases := []struct {
		name string
		raw  []byte
	}{
		{"single-padding (=)", []byte("hello")},  // len 5 -> base64 "aGVsbG8=" (DecodedLen 6, actual 5)
		{"double-padding (==)", []byte("a")},     // len 1 -> base64 "YQ==" (DecodedLen 3, actual 1)
		{"binary-non-mod3", []byte{0x49, 0x49, 0x2A, 0x00, 0x08}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			encoded := []byte(base64.StdEncoding.EncodeToString(tc.raw))
			ivData := &ImageViewData{
				ImageData: encoded,
			}

			decoded, err := ivData.DecodeImageData()
			require.NoError(t, err)
			require.Equal(t, tc.raw, decoded)
		})
	}
}
