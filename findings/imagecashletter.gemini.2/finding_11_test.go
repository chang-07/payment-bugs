package imagecashletter

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestFinding11_CashLetterBuildIncrementsReturnSequenceNumbers(t *testing.T) {
	now := time.Date(2024, 5, 10, 14, 30, 0, 0, time.UTC)

	clh := NewCashLetterHeader()
	clh.CollectionTypeIndicator = "03"
	clh.DestinationRoutingNumber = "231380104"
	clh.ECEInstitutionRoutingNumber = "121042882"
	clh.CashLetterBusinessDate = now
	clh.CashLetterCreationDate = now
	clh.CashLetterCreationTime = now
	clh.RecordTypeIndicator = "E"
	clh.CashLetterID = "RET1"
	clh.ReturnsIndicator = "R"

	bh := NewBundleHeader()
	bh.CollectionTypeIndicator = "03"
	bh.DestinationRoutingNumber = "231380104"
	bh.ECEInstitutionRoutingNumber = "121042882"
	bh.BundleBusinessDate = now
	bh.BundleCreationDate = now
	bh.BundleSequenceNumber = "0001"

	makeReturn := func(amt int) *ReturnDetail {
		rd := NewReturnDetail()
		rd.PayorBankRoutingNumber = "03130001"
		rd.PayorBankCheckDigit = "2"
		rd.ItemAmount = amt
		rd.ReturnReason = "A"
		rd.ForwardBundleDate = now
		rd.EceInstitutionItemSequenceNumber = "" // auto-assigned sequentially by CashLetter.Create
		rd.ReturnNotificationIndicator = "2"
		return rd
	}

	b := NewBundle(bh)
	b.AddReturnDetail(makeReturn(10000))
	b.AddReturnDetail(makeReturn(20000))

	cl := NewCashLetter(clh)
	cl.AddBundle(b)
	require.NoError(t, cl.Create())

	require.Equal(t, "000000000000001", cl.Bundles[0].Returns[0].EceInstitutionItemSequenceNumber)
	require.Equal(t, "000000000000002", cl.Bundles[0].Returns[1].EceInstitutionItemSequenceNumber)
}
