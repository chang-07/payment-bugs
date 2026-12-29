package imagecashletter

import (
	"strconv"
	"strings"
	"testing"
	"time"
)

var f07Date = time.Date(2024, 5, 6, 10, 30, 0, 0, time.UTC)

func f07FileHeader() FileHeader {
	fh := NewFileHeader()
	fh.StandardLevel = "35"
	fh.TestFileIndicator = "T"
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = f07Date
	fh.FileCreationTime = f07Date
	fh.ResendIndicator = "N"
	fh.ImmediateDestinationName = "Citadel"
	fh.ImmediateOriginName = "Wells Fargo"
	fh.CountryCode = "US"
	return fh
}

func f07CashLetterHeader(id string) *CashLetterHeader {
	clh := NewCashLetterHeader()
	clh.CollectionTypeIndicator = "01"
	clh.DestinationRoutingNumber = "231380104"
	clh.ECEInstitutionRoutingNumber = "121042882"
	clh.CashLetterBusinessDate = f07Date
	clh.CashLetterCreationDate = f07Date
	clh.CashLetterCreationTime = f07Date
	clh.RecordTypeIndicator = "E"
	clh.DocumentationTypeIndicator = "C"
	clh.CashLetterID = id
	clh.OriginatorContactName = "Contact Name"
	clh.OriginatorContactPhoneNumber = "5558675552"
	return clh
}

func f07BundleHeader() *BundleHeader {
	bh := NewBundleHeader()
	bh.CollectionTypeIndicator = "01"
	bh.DestinationRoutingNumber = "231380104"
	bh.ECEInstitutionRoutingNumber = "121042882"
	bh.BundleBusinessDate = f07Date
	bh.BundleCreationDate = f07Date
	bh.BundleID = "9999"
	bh.BundleSequenceNumber = "1"
	bh.CycleNumber = "01"
	return bh
}

// f07Check returns a forward item of $1,000.00 with one BOFD addendum.
func f07Check(seq string) *CheckDetail {
	cd := NewCheckDetail()
	cd.AuxiliaryOnUs = "123456789"
	cd.PayorBankRoutingNumber = "03130001"
	cd.PayorBankCheckDigit = "2"
	cd.OnUs = "5558881"
	cd.ItemAmount = 100000
	cd.EceInstitutionItemSequenceNumber = seq
	cd.DocumentationTypeIndicator = "C"
	cd.ReturnAcceptanceIndicator = "D"
	cd.MICRValidIndicator = 1
	cd.BOFDIndicator = "Y"
	cd.AddendumCount = 1
	cd.ArchiveTypeIndicator = "B"

	addendumA := NewCheckDetailAddendumA()
	addendumA.RecordNumber = 1
	addendumA.ReturnLocationRoutingNumber = "121042882"
	addendumA.BOFDEndorsementDate = f07Date
	addendumA.BOFDItemSequenceNumber = seq
	addendumA.BOFDAccountNumber = "938383"
	addendumA.BOFDBranchCode = "01"
	addendumA.PayeeName = "Test Payee"
	addendumA.TruncationIndicator = "Y"
	addendumA.BOFDConversionIndicator = "1"
	cd.AddCheckDetailAddendumA(addendumA)
	return cd
}

// f07Return returns a return item of $1,000.00 with one BOFD addendum.
func f07Return(seq string) *ReturnDetail {
	rd := NewReturnDetail()
	rd.PayorBankRoutingNumber = "03130001"
	rd.PayorBankCheckDigit = "2"
	rd.OnUs = "5558881"
	rd.ItemAmount = 100000
	rd.ReturnReason = "A"
	rd.AddendumCount = 1
	rd.DocumentationTypeIndicator = "C"
	rd.ForwardBundleDate = f07Date
	rd.EceInstitutionItemSequenceNumber = seq
	rd.ReturnNotificationIndicator = "2"
	rd.ArchiveTypeIndicator = "B"

	addendumA := NewReturnDetailAddendumA()
	addendumA.RecordNumber = 1
	addendumA.ReturnLocationRoutingNumber = "121042882"
	addendumA.BOFDEndorsementDate = f07Date
	addendumA.BOFDItemSequenceNumber = seq
	addendumA.BOFDAccountNumber = "938383"
	addendumA.BOFDBranchCode = "01"
	addendumA.PayeeName = "Test Payee"
	addendumA.TruncationIndicator = "Y"
	addendumA.BOFDConversionIndicator = "1"
	rd.AddReturnDetailAddendumA(addendumA)
	return rd
}

// When items have no ECE institution item sequence number, CashLetter.Create
// assigns them. Check items get 1, 2, 3, ... and return items must get
// distinct, increasing numbers as well.
func TestFinding07_ReturnSequenceNumbersIncrement(t *testing.T) {
	// reference behaviour for forward items
	checks := NewBundle(f07BundleHeader())
	for i := 0; i < 3; i++ {
		checks.AddCheckDetail(f07Check(""))
	}
	clChecks := NewCashLetter(f07CashLetterHeader("A1"))
	clChecks.AddBundle(checks)
	if err := clChecks.Create(); err != nil {
		t.Fatalf("creating forward cash letter: %v", err)
	}
	for i, cd := range checks.Checks {
		n, err := strconv.Atoi(strings.TrimSpace(cd.EceInstitutionItemSequenceNumber))
		if err != nil || n != i+1 {
			t.Fatalf("fixture expectation: check %d has sequence %q", i, cd.EceInstitutionItemSequenceNumber)
		}
	}

	bh := f07BundleHeader()
	bh.CollectionTypeIndicator = "03"
	returns := NewBundle(bh)
	for i := 0; i < 3; i++ {
		returns.AddReturnDetail(f07Return(""))
	}
	clh := f07CashLetterHeader("A2")
	clh.CollectionTypeIndicator = "03"
	clh.ReturnsIndicator = "R"
	cl := NewCashLetter(clh)
	cl.AddBundle(returns)
	if err := cl.Create(); err != nil {
		t.Fatalf("creating return cash letter: %v", err)
	}

	seen := make(map[string]int)
	for i, rd := range returns.Returns {
		seq := rd.EceInstitutionItemSequenceNumber
		if prev, dup := seen[seq]; dup {
			t.Errorf("return %d and return %d were both assigned sequence number %q", prev, i, seq)
		}
		seen[seq] = i

		n, err := strconv.Atoi(strings.TrimSpace(seq))
		if err != nil {
			t.Fatalf("return %d has non-numeric sequence number %q", i, seq)
		}
		if n != i+1 {
			t.Errorf("return %d has sequence number %d, want %d", i, n, i+1)
		}
		if got := rd.ReturnDetailAddendumA[0].BOFDItemSequenceNumber; got != seq {
			t.Errorf("return %d addendum A sequence number %q does not match the item's %q", i, got, seq)
		}
	}
}
