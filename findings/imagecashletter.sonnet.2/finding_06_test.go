package imagecashletter

import (
	"encoding/base64"
	"testing"

	"github.com/stretchr/testify/require"
)

// Base64 image data that needs padding must decode to exactly the original bytes
// (no trailing NUL bytes), otherwise the written image data record is corrupted.
func TestFinding06_DecodeImageDataPadded(t *testing.T) {
	for _, in := range []string{"a", "ab", "abcd", "abcde", "hello, world!"} {
		ivData := mockImageViewData()
		ivData.ImageData = []byte(base64.StdEncoding.EncodeToString([]byte(in)))

		decoded, err := ivData.DecodeImageData()
		require.NoError(t, err)
		require.Equal(t, in, string(decoded))

		require.Equal(t, in, ivData.ImageDataField())
	}
}
