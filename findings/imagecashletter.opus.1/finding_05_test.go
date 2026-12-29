package imagecashletter

import (
	"bytes"
	"encoding/base64"
	"testing"

	"github.com/stretchr/testify/require"
)

// ImageViewData.DecodeImageData returns the whole DecodedLen buffer instead of only the
// bytes actually decoded, so base64 input with padding gains trailing NUL bytes that are
// then written into the image record.
func TestFinding05_DecodeImageDataNoTrailingBytes(t *testing.T) {
	raw := []byte("hello, world")   // 12 bytes -> no padding
	raw2 := []byte("check image!!") // 13 bytes -> padding "=="

	for _, img := range [][]byte{raw, raw2, []byte("ab")} {
		ivData := mockImageViewData()
		ivData.ImageData = []byte(base64.StdEncoding.EncodeToString(img))
		decoded, err := ivData.DecodeImageData()
		require.NoError(t, err)
		require.Equal(t, img, decoded)
		require.Equal(t, string(img), ivData.ImageDataField())
	}
}

func TestFinding05_WrittenImageHasNoTrailingNUL(t *testing.T) {
	img := []byte("ab")
	ivData := mockImageViewData()
	ivData.LengthImageData = "2"
	ivData.ImageData = []byte(base64.StdEncoding.EncodeToString(img))
	line := ivData.String()
	require.True(t, bytes.HasSuffix([]byte(line), img), "%q", line)
	require.NotContains(t, line, "\x00")
}
