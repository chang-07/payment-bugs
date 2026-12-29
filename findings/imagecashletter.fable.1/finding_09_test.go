package imagecashletter

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

var f09Date = time.Date(2024, 5, 6, 10, 30, 0, 0, time.UTC)

func f09FileHeader() FileHeader {
	fh := NewFileHeader()
	fh.StandardLevel = "35"
	fh.TestFileIndicator = "T"
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = f09Date
	fh.FileCreationTime = f09Date
	fh.ResendIndicator = "N"
	fh.ImmediateDestinationName = "Citadel"
	fh.ImmediateOriginName = "Wells Fargo"
	fh.CountryCode = "US"
	return fh
}

func f09CashLetterHeader(id string) *CashLetterHeader {
	clh := NewCashLetterHeader()
	clh.CollectionTypeIndicator = "01"
	clh.DestinationRoutingNumber = "231380104"
	clh.ECEInstitutionRoutingNumber = "121042882"
	clh.CashLetterBusinessDate = f09Date
	clh.CashLetterCreationDate = f09Date
	clh.CashLetterCreationTime = f09Date
	clh.RecordTypeIndicator = "E"
	clh.DocumentationTypeIndicator = "C"
	clh.CashLetterID = id
	clh.OriginatorContactName = "Contact Name"
	clh.OriginatorContactPhoneNumber = "5558675552"
	return clh
}

func f09BundleHeader() *BundleHeader {
	bh := NewBundleHeader()
	bh.CollectionTypeIndicator = "01"
	bh.DestinationRoutingNumber = "231380104"
	bh.ECEInstitutionRoutingNumber = "121042882"
	bh.BundleBusinessDate = f09Date
	bh.BundleCreationDate = f09Date
	bh.BundleID = "9999"
	bh.BundleSequenceNumber = "1"
	bh.CycleNumber = "01"
	return bh
}

// f09Check returns a forward item of $1,000.00 with one BOFD addendum.
func f09Check(seq string) *CheckDetail {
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
	addendumA.BOFDEndorsementDate = f09Date
	addendumA.BOFDItemSequenceNumber = seq
	addendumA.BOFDAccountNumber = "938383"
	addendumA.BOFDBranchCode = "01"
	addendumA.PayeeName = "Test Payee"
	addendumA.TruncationIndicator = "Y"
	addendumA.BOFDConversionIndicator = "1"
	cd.AddCheckDetailAddendumA(addendumA)
	return cd
}

// f09File builds one cash letter with one bundle holding one check. mutate may
// change the cash letter before the control records are built.
func f09File(t *testing.T, mutate func(cl *CashLetter)) *File {
	t.Helper()
	file := NewFile().SetHeader(f09FileHeader())

	bundle := NewBundle(f09BundleHeader())
	bundle.AddCheckDetail(f09Check("1"))

	cl := NewCashLetter(f09CashLetterHeader("A1"))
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

// f09Lines writes the file with the default (ASCII, one record per line)
// writer and returns the records.
func f09Lines(t *testing.T, file *File) []string {
	t.Helper()
	var buf bytes.Buffer
	if err := NewWriter(&buf).Write(file); err != nil {
		t.Fatalf("writing file: %v", err)
	}
	return strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
}

// FileControl.TotalRecordCount is "the total number of records of all types
// sent in the file ... regardless of the value of [CreditTotalIndicator]".
// Credit Records (type 61) are written to the file and must be counted.
func TestFinding09_TotalRecordCountIncludesCreditRecords(t *testing.T) {
	// sanity: without a credit the count matches the records written
	plain := f09File(t, nil)
	if got, want := plain.Control.TotalRecordCount, len(f09Lines(t, plain)); got != want {
		t.Fatalf("fixture error: TotalRecordCount = %d but %d records were written", got, want)
	}

	file := f09File(t, func(cl *CashLetter) {
		cr := NewCredit()
		cr.AuxiliaryOnUs = "010910999940910"
		cr.PayorBankRoutingNumber = "999920060"
		cr.CreditAccountNumberOnUs = "50920060509383521210"
		cr.ItemAmount = 100000
		cr.DocumentationTypeIndicator = "G"
		cr.AccountTypeCode = "1"
		cr.SourceWorkCode = "3"
		if err := cr.Validate(); err != nil {
			t.Fatalf("fixture error: credit is invalid: %v", err)
		}
		cl.AddCredit(cr)
	})
	lines := f09Lines(t, file)

	credits := 0
	for _, line := range lines {
		if strings.HasPrefix(line, "61") {
			credits++
		}
	}
	if credits != 1 {
		t.Fatalf("fixture error: %d type 61 records were written, want 1", credits)
	}

	if got, want := file.Control.TotalRecordCount, len(lines); got != want {
		t.Fatalf("FileControl.TotalRecordCount = %d, but the file has %d records", got, want)
	}
}
