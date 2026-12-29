package imagecashletter

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestFinding02_ReaderPreservesRoutingNumberSummary(t *testing.T) {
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
	clh.RecordTypeIndicator = "E"
	clh.DocumentationTypeIndicator = "G"
	clh.CashLetterID = "CL01"

	bh := NewBundleHeader()
	bh.CollectionTypeIndicator = "01"
	bh.DestinationRoutingNumber = "231380104"
	bh.ECEInstitutionRoutingNumber = "121042882"
	bh.BundleBusinessDate = now
	bh.BundleCreationDate = now
	bh.BundleID = "B1"
	bh.BundleSequenceNumber = "0001"
	bh.CycleNumber = "01"

	cd := NewCheckDetail()
	cd.PayorBankRoutingNumber = "03130001"
	cd.PayorBankCheckDigit = "2"
	cd.OnUs = "5558881"
	cd.ItemAmount = 100000
	cd.EceInstitutionItemSequenceNumber = "000000000000001"
	cd.DocumentationTypeIndicator = "G"
	cd.MICRValidIndicator = 1
	cd.BOFDIndicator = "Y"

	bundle := NewBundle(bh)
	bundle.AddCheckDetail(cd)

	rns := NewRoutingNumberSummary()
	rns.CashLetterRoutingNumber = "031300012"
	rns.RoutingNumberTotalAmount = 100000
	rns.RoutingNumberItemCount = 1
	rns.UserField = "TESTUSER"

	cl := NewCashLetter(clh)
	cl.AddBundle(bundle)
	cl.AddRoutingNumberSummary(rns)
	require.NoError(t, cl.Create())

	file := NewFile().SetHeader(fh)
	file.AddCashLetter(cl)
	require.NoError(t, file.Create())

	var buf bytes.Buffer
	require.NoError(t, NewWriter(&buf).Write(file))

	readFile, err := NewReader(strings.NewReader(buf.String())).Read()
	require.NoError(t, err)
	require.Len(t, readFile.CashLetters, 1)
	require.Len(t, readFile.CashLetters[0].RoutingNumberSummary, 1)

	got := readFile.CashLetters[0].RoutingNumberSummary[0]
	require.NotNil(t, got)
	require.Equal(t, "031300012", got.CashLetterRoutingNumber)
	require.Equal(t, 100000, got.RoutingNumberTotalAmount)
	require.Equal(t, 1, got.RoutingNumberItemCount)
	require.Equal(t, "TESTUSER", got.UserField)
}
