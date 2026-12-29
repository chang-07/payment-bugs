package imagecashletter

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestFinding12_CashLetterCreatePreservesSettlementDate(t *testing.T) {
	businessDate := time.Date(2024, 5, 10, 14, 30, 0, 0, time.UTC)
	expectedSettlement := time.Date(2024, 5, 13, 0, 0, 0, 0, time.UTC)

	clh := NewCashLetterHeader()
	clh.CollectionTypeIndicator = "01"
	clh.DestinationRoutingNumber = "231380104"
	clh.ECEInstitutionRoutingNumber = "121042882"
	clh.CashLetterBusinessDate = businessDate
	clh.CashLetterCreationDate = businessDate
	clh.CashLetterCreationTime = businessDate
	clh.RecordTypeIndicator = "E"
	clh.CashLetterID = "CL01"

	bh := NewBundleHeader()
	bh.CollectionTypeIndicator = "01"
	bh.DestinationRoutingNumber = "231380104"
	bh.ECEInstitutionRoutingNumber = "121042882"
	bh.BundleBusinessDate = businessDate
	bh.BundleCreationDate = businessDate
	bh.BundleSequenceNumber = "0001"

	cd := NewCheckDetail()
	cd.PayorBankRoutingNumber = "03130001"
	cd.PayorBankCheckDigit = "2"
	cd.ItemAmount = 100000
	cd.EceInstitutionItemSequenceNumber = "000000000000001"
	cd.BOFDIndicator = "Y"

	b := NewBundle(bh)
	b.AddCheckDetail(cd)

	cl := NewCashLetter(clh)
	cl.CashLetterControl.SettlementDate = expectedSettlement
	cl.AddBundle(b)

	require.NoError(t, cl.Create())
	require.Equal(t, "20240513", cl.CashLetterControl.SettlementDateField())
}
