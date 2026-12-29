package imagecashletter

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"
)

// Finding 15: the ASCII writer emits the base64-decoded ImageDataField, but the EBCDIC writer
// emits the raw ImageData bytes, so the same file produces different image data per encoding.
func TestFinding15_EbcdicAndAsciiWriteSameImageData(t *testing.T) {
	b := mockBundleChecks(t)
	cd := b.Checks[0]
	cd.ImageViewDetail = []ImageViewDetail{mockImageViewDetail()}
	ivd := mockImageViewData()
	ivd.ImageData = []byte("YWJj") // base64 of "abc"
	ivd.LengthImageData = "0000003"
	cd.ImageViewData = []ImageViewData{ivd}
	cd.ImageViewAnalysis = nil

	f := NewFile()
	f.SetHeader(mockFileHeader())
	cl := NewCashLetter(mockCashLetterHeader())
	cl.AddBundle(b)
	require.NoError(t, cl.Create())
	f.AddCashLetter(cl)
	require.NoError(t, f.Create())

	var asciiBuf, ebcdicBuf bytes.Buffer
	require.NoError(t, NewWriter(&asciiBuf).Write(f))
	require.NoError(t, NewWriter(&ebcdicBuf, WriteEbcdicEncodingOption()).Write(f))

	asciiFile, err := NewReader(bytes.NewReader(asciiBuf.Bytes())).Read()
	require.NoError(t, err)
	ebcdicFile, err := NewReader(bytes.NewReader(ebcdicBuf.Bytes()), ReadEbcdicEncodingOption()).Read()
	require.NoError(t, err)

	asciiImg := asciiFile.CashLetters[0].GetBundles()[0].GetChecks()[0].ImageViewData[0].ImageData
	ebcdicImg := ebcdicFile.CashLetters[0].GetBundles()[0].GetChecks()[0].ImageViewData[0].ImageData
	require.NotEmpty(t, asciiImg)
	require.Equal(t, asciiImg, ebcdicImg)
}
