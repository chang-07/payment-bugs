package imagecashletter

import (
	"encoding/base64"
	"testing"

	"github.com/stretchr/testify/require"
)

// DecodeImageData returns the whole DecodedLen sized buffer instead of only the n decoded bytes,
// so base64 data whose length is not a multiple of 3 gets trailing NUL bytes appended.
func TestFinding05_DecodeImageDataNoTrailingBytes(t *testing.T) {
	for _, plain := range []string{"hello", "hi", "image!!", "a"} {
		ivData := NewImageViewData()
		ivData.ImageData = []byte(base64.StdEncoding.EncodeToString([]byte(plain)))

		decoded, err := ivData.DecodeImageData()
		require.NoError(t, err)
		require.Equal(t, plain, string(decoded))
	}
}

// the same defect ends up in the written record: ImageDataField carries extra NUL bytes.
func TestFinding05_ImageDataFieldNoTrailingBytes(t *testing.T) {
	ivData := mockImageViewData()
	ivData.ImageData = []byte(base64.StdEncoding.EncodeToString([]byte("hello")))
	ivData.LengthImageData = "0000005"

	require.Equal(t, "hello", ivData.ImageDataField())
}
