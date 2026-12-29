package imagecashletter

import (
	"encoding/base64"
	"testing"

	"github.com/stretchr/testify/require"
)

// Finding 05: ImageViewData.DecodeImageData returns the full decode buffer instead of the
// n bytes actually decoded, so padded base64 gets trailing NUL bytes appended.
func TestFinding05_DecodeImageDataReturnsExactBytes(t *testing.T) {
	ivData := ImageViewData{ImageData: []byte(base64.StdEncoding.EncodeToString([]byte("hello")))}

	decoded, err := ivData.DecodeImageData()
	require.NoError(t, err)
	require.Equal(t, []byte("hello"), decoded)
}
