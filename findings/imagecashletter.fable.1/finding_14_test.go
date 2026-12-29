package imagecashletter

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

var f14Date = time.Date(2024, 5, 6, 10, 30, 0, 0, time.UTC)

func f14FileHeader() FileHeader {
	fh := NewFileHeader()
	fh.StandardLevel = "35"
	fh.TestFileIndicator = "T"
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = f14Date
	fh.FileCreationTime = f14Date
	fh.ResendIndicator = "N"
	fh.ImmediateDestinationName = "Citadel"
	fh.ImmediateOriginName = "Wells Fargo"
	fh.CountryCode = "US"
	return fh
}

func f14CashLetterHeader(id string) *CashLetterHeader {
	clh := NewCashLetterHeader()
	clh.CollectionTypeIndicator = "01"
	clh.DestinationRoutingNumber = "231380104"
	clh.ECEInstitutionRoutingNumber = "121042882"
	clh.CashLetterBusinessDate = f14Date
	clh.CashLetterCreationDate = f14Date
	clh.CashLetterCreationTime = f14Date
	clh.RecordTypeIndicator = "E"
	clh.DocumentationTypeIndicator = "C"
	clh.CashLetterID = id
	clh.OriginatorContactName = "Contact Name"
	clh.OriginatorContactPhoneNumber = "5558675552"
	return clh
}

func f14BundleHeader() *BundleHeader {
	bh := NewBundleHeader()
	bh.CollectionTypeIndicator = "01"
	bh.DestinationRoutingNumber = "231380104"
	bh.ECEInstitutionRoutingNumber = "121042882"
	bh.BundleBusinessDate = f14Date
	bh.BundleCreationDate = f14Date
	bh.BundleID = "9999"
	bh.BundleSequenceNumber = "1"
	bh.CycleNumber = "01"
	return bh
}

// f14Check returns a forward item of $1,000.00 with one BOFD addendum.
func f14Check(seq string) *CheckDetail {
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
	addendumA.BOFDEndorsementDate = f14Date
	addendumA.BOFDItemSequenceNumber = seq
	addendumA.BOFDAccountNumber = "938383"
	addendumA.BOFDBranchCode = "01"
	addendumA.PayeeName = "Test Payee"
	addendumA.TruncationIndicator = "Y"
	addendumA.BOFDConversionIndicator = "1"
	cd.AddCheckDetailAddendumA(addendumA)
	return cd
}

// f14File builds one cash letter with one bundle holding one check. mutate may
// change the cash letter before the control records are built.
func f14File(t *testing.T, mutate func(cl *CashLetter)) *File {
	t.Helper()
	file := NewFile().SetHeader(f14FileHeader())

	bundle := NewBundle(f14BundleHeader())
	bundle.AddCheckDetail(f14Check("1"))

	cl := NewCashLetter(f14CashLetterHeader("A1"))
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

// f14Lines writes the file with the default (ASCII, one record per line)
// writer and returns the records.
func f14Lines(t *testing.T, file *File) []string {
	t.Helper()
	var buf bytes.Buffer
	if err := NewWriter(&buf).Write(file); err != nil {
		t.Fatalf("writing file: %v", err)
	}
	return strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
}

// CashLetterControl.SettlementDate is "the date that the institution that
// creates the cash letter expects settlement". A settlement date chosen by
// the caller must survive CashLetter.Create and reach the type 90 record
// (positions 58-65) instead of being replaced by the current date.
func TestFinding14_CashLetterCreateKeepsSettlementDate(t *testing.T) {
	settlement := time.Date(2024, 5, 7, 0, 0, 0, 0, time.UTC)

	file := f14File(t, func(cl *CashLetter) {
		cl.CashLetterControl.ECEInstitutionName = "Wells Fargo"
		cl.CashLetterControl.SettlementDate = settlement
	})

	control := file.CashLetters[0].CashLetterControl
	if control.ECEInstitutionName != "Wells Fargo" {
		t.Fatalf("fixture expectation: ECEInstitutionName = %q", control.ECEInstitutionName)
	}
	if got := control.SettlementDate.Format("20060102"); got != "20240507" {
		t.Errorf("CashLetterControl.SettlementDate = %s after Create, want 20240507", got)
	}

	var record string
	for _, line := range f14Lines(t, file) {
		if strings.HasPrefix(line, "90") {
			record = line
		}
	}
	if len(record) != 80 {
		t.Fatalf("fixture error: cash letter control record is %q", record)
	}
	if got := record[57:65]; got != "20240507" {
		t.Errorf("settlement date written in the type 90 record = %q, want %q", got, "20240507")
	}
}
