package imagecashletter

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"
)

// The EBCDIC writer must emit the same image bytes as the ASCII writer (and as the record's
// String()) so that the variable line length prefix matches the written record.
func TestFinding16_EbcdicWriterImageDataMatchesRecordLength(t *testing.T) {
	cd := mockCheckDetail()
	cd.AddCheckDetailAddendumA(mockCheckDetailAddendumA())
	cd.AddCheckDetailAddendumB(mockCheckDetailAddendumB())
	cd.AddCheckDetailAddendumC(mockCheckDetailAddendumC())
	cd.AddImageViewDetail(mockImageViewDetail())
	ivData := mockImageViewData()
	ivData.ImageData = base64Encode("hello, world")
	ivData.LengthImageData = "0000012"
	cd.AddImageViewData(ivData)
	cd.AddImageViewAnalysis(mockImageViewAnalysis())

	bundle := NewBundle(mockBundleHeader())
	bundle.AddCheckDetail(cd)
	cl := NewCashLetter(mockCashLetterHeader())
	cl.AddBundle(bundle)
	require.NoError(t, cl.Create())
	file := NewFile()
	file.SetHeader(mockFileHeader())
	file.AddCashLetter(cl)
	require.NoError(t, file.Create())

	var asciiBuf, ebcdicBuf bytes.Buffer
	require.NoError(t, NewWriter(&asciiBuf, WriteVariableLineLengthOption()).Write(file))
	require.NoError(t, NewWriter(&ebcdicBuf, WriteVariableLineLengthOption(), WriteEbcdicEncodingOption()).Write(file))
	// both encodings map one byte to one byte so the files must have the same size
	require.Equal(t, asciiBuf.Len(), ebcdicBuf.Len())

	fromAscii, err := NewReader(&asciiBuf, ReadVariableLineLengthOption()).Read()
	require.NoError(t, err)
	fromEbcdic, err := NewReader(&ebcdicBuf, ReadVariableLineLengthOption(), ReadEbcdicEncodingOption()).Read()
	require.NoError(t, err)

	want := fromAscii.CashLetters[0].Bundles[0].Checks[0].ImageViewData[0]
	got := fromEbcdic.CashLetters[0].Bundles[0].Checks[0].ImageViewData[0]
	require.Equal(t, string(want.ImageData), string(got.ImageData))
}
