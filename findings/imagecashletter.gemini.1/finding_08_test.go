package imagecashletter

import (
	"bytes"
	"encoding/base64"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFinding08_WriterEbcdicVariableLengthWithFormattedImageData(t *testing.T) {
	// 12-byte payload (multiple of 3) so base64 decoding has no padding edge case.
	rawImage := []byte("hello, world")
	b64Image := []byte(base64.StdEncoding.EncodeToString(rawImage))

	file := NewFile().SetHeader(mockFileHeader())

	cd := mockCheckDetail()
	cd.AddendumCount = 0
	cd.AddImageViewDetail(mockImageViewDetail())

	ivData := mockImageViewData()
	ivData.LengthImageData = "0000012"
	ivData.ImageData = b64Image
	cd.AddImageViewData(ivData)
	cd.AddImageViewAnalysis(mockImageViewAnalysis())

	bundle := NewBundle(mockBundleHeader())
	bundle.AddCheckDetail(cd)

	cl := NewCashLetter(mockCashLetterHeader())
	cl.AddBundle(bundle)
	require.NoError(t, cl.Create())
	file.AddCashLetter(cl)
	require.NoError(t, file.Create())

	var buf bytes.Buffer
	w := NewWriter(&buf, WriteVariableLineLengthOption(), WriteEbcdicEncodingOption())
	require.NoError(t, w.Write(file))

	r := NewReader(bytes.NewReader(buf.Bytes()), ReadVariableLineLengthOption(), ReadEbcdicEncodingOption())
	parsed, err := r.Read()
	require.NoError(t, err)
	require.Len(t, parsed.CashLetters, 1)
	require.Len(t, parsed.CashLetters[0].Bundles, 1)
	require.Len(t, parsed.CashLetters[0].Bundles[0].Checks, 1)
	require.Len(t, parsed.CashLetters[0].Bundles[0].Checks[0].ImageViewData, 1)
	require.Equal(t, rawImage, parsed.CashLetters[0].Bundles[0].Checks[0].ImageViewData[0].ImageData)
}
