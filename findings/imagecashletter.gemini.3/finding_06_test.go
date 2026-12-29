package imagecashletter

import (
	"encoding/base64"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFinding06_DecodeImageDataTrimsBase64Padding(t *testing.T) {
	cases := []struct {
		name string
		raw  []byte
	}{
		{"single padding", []byte("hello")}, // 5 bytes -> 1 '=' pad
		{"double padding", []byte("a")},     // 1 byte  -> 2 '=' pads
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			encoded := []byte(base64.StdEncoding.EncodeToString(tc.raw))
			ivData := mockImageViewData()
			ivData.ImageData = encoded
			ivData.LengthImageData = fmt.Sprintf("%07d", len(tc.raw))

			decoded, err := ivData.DecodeImageData()
			require.NoError(t, err)
			require.Equal(t, tc.raw, decoded)
			require.Equal(t, string(tc.raw), ivData.ImageDataField())
		})
	}
}
