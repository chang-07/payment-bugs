package imagecashletter

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestFinding08_FileCreateCountsRoutingNumberSummaryInTotalRecordCount(t *testing.T) {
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
	clh.CashLetterID = "CL01"

	bh := NewBundleHeader()
	bh.CollectionTypeIndicator = "01"
	bh.DestinationRoutingNumber = "231380104"
	bh.ECEInstitutionRoutingNumber = "121042882"
	bh.BundleBusinessDate = now
	bh.BundleCreationDate = now
	bh.BundleSequenceNumber = "0001"

	cd := NewCheckDetail()
	cd.PayorBankRoutingNumber = "03130001"
	cd.PayorBankCheckDigit = "2"
	cd.ItemAmount = 100000
	cd.EceInstitutionItemSequenceNumber = "000000000000001"
	cd.BOFDIndicator = "Y"

	b := NewBundle(bh)
	b.AddCheckDetail(cd)

	rns := NewRoutingNumberSummary()
	rns.CashLetterRoutingNumber = "031300012"
	rns.RoutingNumberTotalAmount = 100000
	rns.RoutingNumberItemCount = 1

	cl := NewCashLetter(clh)
	cl.AddBundle(b)
	cl.AddRoutingNumberSummary(rns)
	require.NoError(t, cl.Create())

	f := NewFile().SetHeader(fh)
	f.AddCashLetter(cl)
	require.NoError(t, f.Create())

	var buf bytes.Buffer
	require.NoError(t, NewWriter(&buf).Write(f))

	writtenRecords := strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
	require.Equal(t, len(writtenRecords), f.Control.TotalRecordCount)
}
