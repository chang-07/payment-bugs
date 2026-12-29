package imagecashletter

import (
	"encoding/base64"
	"testing"

	"github.com/stretchr/testify/require"
)

// ImageViewData.DecodeImageData returns the whole DecodedLen buffer instead of
// only the n decoded bytes, appending NUL bytes to the image.
func TestFinding05_DecodeImageDataExactBytes(t *testing.T) {
	ivData := NewImageViewData()
	ivData.ImageData = []byte(base64.StdEncoding.EncodeToString([]byte("ab")))

	decoded, err := ivData.DecodeImageData()
	require.NoError(t, err)
	require.Equal(t, []byte("ab"), decoded)
}

func TestFinding05_ImageDataFieldNoPadding(t *testing.T) {
	ivData := NewImageViewData()
	ivData.ImageData = []byte(base64.StdEncoding.EncodeToString([]byte("hello, world!")))
	ivData.LengthImageData = "0000013"
	require.Equal(t, "hello, world!", ivData.ImageDataField())
}
