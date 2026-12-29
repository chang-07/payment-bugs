package imagecashletter

import (
	"encoding/base64"
	"testing"

	"github.com/stretchr/testify/require"
)

// DecodeImageData must return exactly the decoded bytes, without trailing zero bytes
// caused by base64 padding.
func TestFinding05_DecodeImageDataNoTrailingBytes(t *testing.T) {
	raw := []byte("hello")
	ivData := mockImageViewData()
	ivData.ImageData = []byte(base64.StdEncoding.EncodeToString(raw)) // "aGVsbG8=" has padding

	decoded, err := ivData.DecodeImageData()
	require.NoError(t, err)
	require.Equal(t, raw, decoded)
}
