package imagecashletter

import (
	"testing"
	"time"
)

// CashLetter.Create (build) makes a new CashLetterControl and keeps only
// ECEInstitutionName from the old one. The SettlementDate that the caller (or the
// file that was read) gave is replaced with today's date.
func TestFinding09_CreateKeepsSettlementDate(t *testing.T) {
	settlement := time.Date(2024, time.March, 7, 0, 0, 0, 0, time.UTC)

	cl := f09CashLetter("A1")
	cl.GetControl().ECEInstitutionName = "Wells Fargo"
	cl.GetControl().SettlementDate = settlement

	if err := cl.Create(); err != nil {
		t.Fatalf("CashLetter.Create: %v", err)
	}

	if got := cl.GetControl().ECEInstitutionName; got != "Wells Fargo" {
		t.Fatalf("setup: ECEInstitutionName = %q, want %q", got, "Wells Fargo")
	}
	if got := cl.GetControl().SettlementDateField(); got != "20240307" {
		t.Errorf("SettlementDate after Create = %s, want 20240307", got)
	}
}

// Reading a cash letter control record and creating the cash letter again must
// not move the settlement date.
func TestFinding09_CreateKeepsParsedSettlementDate(t *testing.T) {
	cl := f09CashLetter("A1")
	cl.GetControl().Parse("900000010000000100000000100000000000001Wells Fargo       202403070              ")
	if got := cl.GetControl().SettlementDateField(); got != "20240307" {
		t.Fatalf("setup: parsed SettlementDate = %s, want 20240307", got)
	}

	if err := cl.Create(); err != nil {
		t.Fatalf("CashLetter.Create: %v", err)
	}
	if got := cl.GetControl().SettlementDateField(); got != "20240307" {
		t.Errorf("SettlementDate after Create = %s, want 20240307", got)
	}
}

var f09Date = time.Date(2024, time.March, 5, 15, 23, 0, 0, time.UTC)

func f09CashLetter(id string) CashLetter {
	clh := NewCashLetterHeader()
	clh.CollectionTypeIndicator = "01"
	clh.DestinationRoutingNumber = "231380104"
	clh.ECEInstitutionRoutingNumber = "121042882"
	clh.CashLetterBusinessDate = f09Date
	clh.CashLetterCreationDate = f09Date
	clh.CashLetterCreationTime = f09Date
	clh.RecordTypeIndicator = "E"
	clh.DocumentationTypeIndicator = "K"
	clh.CashLetterID = id

	bh := NewBundleHeader()
	bh.CollectionTypeIndicator = "01"
	bh.DestinationRoutingNumber = "231380104"
	bh.ECEInstitutionRoutingNumber = "121042882"
	bh.BundleBusinessDate = f09Date
	bh.BundleCreationDate = f09Date
	bh.BundleID = "9999"
	bh.BundleSequenceNumber = "1"
	bh.CycleNumber = "01"

	cd := NewCheckDetail()
	cd.PayorBankRoutingNumber = "03130001"
	cd.PayorBankCheckDigit = "2"
	cd.OnUs = "5558881"
	cd.ItemAmount = 100000
	cd.EceInstitutionItemSequenceNumber = "1"
	cd.DocumentationTypeIndicator = "K"
	cd.MICRValidIndicator = 1
	cd.BOFDIndicator = "Y"
	cd.AddendumCount = 0

	bundle := NewBundle(bh)
	bundle.AddCheckDetail(cd)
	cl := NewCashLetter(clh)
	cl.AddBundle(bundle)
	return cl
}
