package imagecashletter

import (
	"encoding/base64"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFinding07_DecodeImageDataDoesNotIncludePaddingNullBytes(t *testing.T) {
	cases := []struct {
		name string
		raw  []byte
	}{
		{"len mod 3 == 1", []byte("check-img1")}, // 10 bytes -> "==" padding
		{"len mod 3 == 2", []byte("hello")},      // 5 bytes -> "=" padding
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			encoded := []byte(base64.StdEncoding.EncodeToString(tc.raw))
			ivData := mockImageViewData()
			ivData.LengthImageData = fmt.Sprintf("%07d", len(tc.raw))
			ivData.ImageData = encoded

			decoded, err := ivData.DecodeImageData()
			require.NoError(t, err)
			require.Equal(t, tc.raw, decoded)
			require.Equal(t, string(tc.raw), ivData.ImageDataField())
		})
	}
}
