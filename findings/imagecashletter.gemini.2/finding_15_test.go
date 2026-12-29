package imagecashletter

import (
	"bytes"
	"encoding/base64"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestFinding15_WriterEbcdicVariableLengthMatchesImageViewDataBytes(t *testing.T) {
	now := time.Date(2024, 5, 10, 14, 30, 0, 0, time.UTC)

	fh := NewFileHeader()
	fh.StandardLevel = "35"
	fh.TestFileIndicator = "T"
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = now
	fh.FileCreationTime = now
	fh.ResendIndicator = "N"
	fh.CountryCode = "US"

	clh := NewCashLetterHeader()
	clh.CollectionTypeIndicator = "01"
	clh.DestinationRoutingNumber = "231380104"
	clh.ECEInstitutionRoutingNumber = "121042882"
	clh.CashLetterBusinessDate = now
	clh.CashLetterCreationDate = now
	clh.CashLetterCreationTime = now
	clh.RecordTypeIndicator = "I"
	clh.DocumentationTypeIndicator = "G"
	clh.CashLetterID = "CL01"

	bh := NewBundleHeader()
	bh.CollectionTypeIndicator = "01"
	bh.DestinationRoutingNumber = "231380104"
	bh.ECEInstitutionRoutingNumber = "121042882"
	bh.BundleBusinessDate = now
	bh.BundleCreationDate = now
	bh.BundleSequenceNumber = "0001"

	ivDetail := NewImageViewDetail()
	ivDetail.ImageIndicator = 1
	ivDetail.ImageCreatorRoutingNumber = "031300012"
	ivDetail.ImageCreatorDate = now
	ivDetail.ImageViewFormatIndicator = "00"
	ivDetail.ImageViewCompressionAlgorithm = "00"
	ivDetail.ViewSideIndicator = 0
	ivDetail.ViewDescriptor = "00"

	// 12-byte payload (multiple of 3 so base64 has no padding); LengthImageData matches decoded length.
	rawImg := []byte("hello, world")
	ivData := NewImageViewData()
	ivData.EceInstitutionRoutingNumber = "121042882"
	ivData.BundleBusinessDate = now
	ivData.CycleNumber = "01"
	ivData.EceInstitutionItemSequenceNumber = "000000000000001"
	ivData.LengthImageReferenceKey = "0000"
	ivData.LengthDigitalSignature = "00000"
	ivData.LengthImageData = "0000012"
	ivData.ImageData = []byte(base64.StdEncoding.EncodeToString(rawImg))

	cd := NewCheckDetail()
	cd.PayorBankRoutingNumber = "03130001"
	cd.PayorBankCheckDigit = "2"
	cd.ItemAmount = 100000
	cd.EceInstitutionItemSequenceNumber = "000000000000001"
	cd.BOFDIndicator = "Y"
	cd.AddImageViewDetail(ivDetail)
	cd.AddImageViewData(ivData)

	b := NewBundle(bh)
	b.AddCheckDetail(cd)

	cl := NewCashLetter(clh)
	cl.AddBundle(b)
	require.NoError(t, cl.Create())

	f := NewFile().SetHeader(fh)
	f.AddCashLetter(cl)
	require.NoError(t, f.Create())

	var buf bytes.Buffer
	w := NewWriter(&buf, WriteVariableLineLengthOption(), WriteEbcdicEncodingOption())
	require.NoError(t, w.Write(f))

	// Reading back the EBCDIC variable-length file must succeed with intact image bytes.
	readFile, err := NewReader(bytes.NewReader(buf.Bytes()), ReadVariableLineLengthOption(), ReadEbcdicEncodingOption()).Read()
	require.NoError(t, err)
	require.Equal(t, rawImg, readFile.CashLetters[0].Bundles[0].Checks[0].ImageViewData[0].ImageData)
}
