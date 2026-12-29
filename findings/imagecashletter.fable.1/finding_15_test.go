package imagecashletter

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

var f15Date = time.Date(2024, 5, 6, 10, 30, 0, 0, time.UTC)

func f15FileHeader() FileHeader {
	fh := NewFileHeader()
	fh.StandardLevel = "35"
	fh.TestFileIndicator = "T"
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = f15Date
	fh.FileCreationTime = f15Date
	fh.ResendIndicator = "N"
	fh.ImmediateDestinationName = "Citadel"
	fh.ImmediateOriginName = "Wells Fargo"
	fh.CountryCode = "US"
	return fh
}

func f15CashLetterHeader(id string) *CashLetterHeader {
	clh := NewCashLetterHeader()
	clh.CollectionTypeIndicator = "01"
	clh.DestinationRoutingNumber = "231380104"
	clh.ECEInstitutionRoutingNumber = "121042882"
	clh.CashLetterBusinessDate = f15Date
	clh.CashLetterCreationDate = f15Date
	clh.CashLetterCreationTime = f15Date
	clh.RecordTypeIndicator = "E"
	clh.DocumentationTypeIndicator = "C"
	clh.CashLetterID = id
	clh.OriginatorContactName = "Contact Name"
	clh.OriginatorContactPhoneNumber = "5558675552"
	return clh
}

func f15BundleHeader() *BundleHeader {
	bh := NewBundleHeader()
	bh.CollectionTypeIndicator = "01"
	bh.DestinationRoutingNumber = "231380104"
	bh.ECEInstitutionRoutingNumber = "121042882"
	bh.BundleBusinessDate = f15Date
	bh.BundleCreationDate = f15Date
	bh.BundleID = "9999"
	bh.BundleSequenceNumber = "1"
	bh.CycleNumber = "01"
	return bh
}

// f15Check returns a forward item of $1,000.00 with one BOFD addendum.
func f15Check(seq string) *CheckDetail {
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
	addendumA.BOFDEndorsementDate = f15Date
	addendumA.BOFDItemSequenceNumber = seq
	addendumA.BOFDAccountNumber = "938383"
	addendumA.BOFDBranchCode = "01"
	addendumA.PayeeName = "Test Payee"
	addendumA.TruncationIndicator = "Y"
	addendumA.BOFDConversionIndicator = "1"
	cd.AddCheckDetailAddendumA(addendumA)
	return cd
}

// f15File builds one cash letter with one bundle holding one check. mutate may
// change the cash letter before the control records are built.
func f15File(t *testing.T, mutate func(cl *CashLetter)) *File {
	t.Helper()
	file := NewFile().SetHeader(f15FileHeader())

	bundle := NewBundle(f15BundleHeader())
	bundle.AddCheckDetail(f15Check("1"))

	cl := NewCashLetter(f15CashLetterHeader("A1"))
	cl.AddBundle(bundle)
	if mutate != nil {
		mutate(&cl)
	}
	if err := cl.Create(); err != nil {
		t.Fatalf("creating cash letter: %v", err)
	}
	file.AddCashLetter(cl)
	if err := file.Create(); err != nil {
		t.Fatalf("creating file: %v", err)
	}
	return file
}

// f15Lines writes the file with the default (ASCII, one record per line)
// writer and returns the records.
func f15Lines(t *testing.T, file *File) []string {
	t.Helper()
	var buf bytes.Buffer
	if err := NewWriter(&buf).Write(file); err != nil {
		t.Fatalf("writing file: %v", err)
	}
	return strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
}

// BundleControl.UserField (positions 36-55 of the type 70 record) "is used at
// the discretion of users of the standard". Building the control totals must
// not erase the value that the caller put there.
func TestFinding15_BundleBuildKeepsControlUserField(t *testing.T) {
	file := f15File(t, func(cl *CashLetter) {
		cl.Bundles[0].BundleControl.UserField = "USERDATA"
	})

	control := file.CashLetters[0].Bundles[0].BundleControl
	if control.BundleItemsCount != 1 || control.BundleTotalAmount != 100000 {
		t.Fatalf("fixture expectation: bundle control totals are %d items / %d",
			control.BundleItemsCount, control.BundleTotalAmount)
	}
	if control.UserField != "USERDATA" {
		t.Errorf("BundleControl.UserField = %q after Create, want %q", control.UserField, "USERDATA")
	}

	var record string
	for _, line := range f15Lines(t, file) {
		if strings.HasPrefix(line, "70") {
			record = line
		}
	}
	if len(record) != 80 {
		t.Fatalf("fixture error: bundle control record is %q", record)
	}
	if got := strings.TrimSpace(record[35:55]); got != "USERDATA" {
		t.Errorf("user field written in the type 70 record = %q, want %q", got, "USERDATA")
	}
}
