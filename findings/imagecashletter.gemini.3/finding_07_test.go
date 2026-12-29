package imagecashletter

import (
	"bytes"
	"encoding/base64"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFinding07_WriterEBCDICVariableLengthImageData(t *testing.T) {
	// 12-byte payload (multiple of 3 so base64 has no padding).
	rawImage := []byte("hello, world")
	encodedImage := []byte(base64.StdEncoding.EncodeToString(rawImage))

	cd := mockCheckDetail()
	cd.AddendumCount = 0
	cd.AddImageViewDetail(mockImageViewDetail())

	ivData := mockImageViewData()
	ivData.LengthImageData = "0000012"
	ivData.ImageData = encodedImage
	cd.AddImageViewData(ivData)

	bundle := NewBundle(mockBundleHeader())
	bundle.AddCheckDetail(cd)

	cl := NewCashLetter(mockCashLetterHeader())
	cl.AddBundle(bundle)
	require.NoError(t, cl.Create())

	file := NewFile().SetHeader(mockFileHeader())
	file.AddCashLetter(cl)
	require.NoError(t, file.Create())

	var buf bytes.Buffer
	w := NewWriter(&buf, WriteVariableLineLengthOption(), WriteEbcdicEncodingOption())
	require.NoError(t, w.Write(file))

	readFile, err := NewReader(&buf, ReadVariableLineLengthOption(), ReadEbcdicEncodingOption()).Read()
	require.NoError(t, err)
	require.Len(t, readFile.CashLetters, 1)
	require.Len(t, readFile.CashLetters[0].Bundles, 1)
	require.Len(t, readFile.CashLetters[0].Bundles[0].Checks, 1)
	require.Len(t, readFile.CashLetters[0].Bundles[0].Checks[0].ImageViewData, 1)
	require.Equal(t, rawImage, readFile.CashLetters[0].Bundles[0].Checks[0].ImageViewData[0].ImageData)
}
