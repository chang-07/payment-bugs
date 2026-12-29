package imagecashletter

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

var f08Date = time.Date(2024, 5, 6, 10, 30, 0, 0, time.UTC)

func f08FileHeader() FileHeader {
	fh := NewFileHeader()
	fh.StandardLevel = "35"
	fh.TestFileIndicator = "T"
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = f08Date
	fh.FileCreationTime = f08Date
	fh.ResendIndicator = "N"
	fh.ImmediateDestinationName = "Citadel"
	fh.ImmediateOriginName = "Wells Fargo"
	fh.CountryCode = "US"
	return fh
}

func f08CashLetterHeader(id string) *CashLetterHeader {
	clh := NewCashLetterHeader()
	clh.CollectionTypeIndicator = "01"
	clh.DestinationRoutingNumber = "231380104"
	clh.ECEInstitutionRoutingNumber = "121042882"
	clh.CashLetterBusinessDate = f08Date
	clh.CashLetterCreationDate = f08Date
	clh.CashLetterCreationTime = f08Date
	clh.RecordTypeIndicator = "E"
	clh.DocumentationTypeIndicator = "C"
	clh.CashLetterID = id
	clh.OriginatorContactName = "Contact Name"
	clh.OriginatorContactPhoneNumber = "5558675552"
	return clh
}

func f08BundleHeader() *BundleHeader {
	bh := NewBundleHeader()
	bh.CollectionTypeIndicator = "01"
	bh.DestinationRoutingNumber = "231380104"
	bh.ECEInstitutionRoutingNumber = "121042882"
	bh.BundleBusinessDate = f08Date
	bh.BundleCreationDate = f08Date
	bh.BundleID = "9999"
	bh.BundleSequenceNumber = "1"
	bh.CycleNumber = "01"
	return bh
}

// f08Check returns a forward item of $1,000.00 with one BOFD addendum.
func f08Check(seq string) *CheckDetail {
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
	addendumA.BOFDEndorsementDate = f08Date
	addendumA.BOFDItemSequenceNumber = seq
	addendumA.BOFDAccountNumber = "938383"
	addendumA.BOFDBranchCode = "01"
	addendumA.PayeeName = "Test Payee"
	addendumA.TruncationIndicator = "Y"
	addendumA.BOFDConversionIndicator = "1"
	cd.AddCheckDetailAddendumA(addendumA)
	return cd
}

// f08File builds one cash letter with one bundle holding one check. mutate may
// change the cash letter before the control records are built.
func f08File(t *testing.T, mutate func(cl *CashLetter)) *File {
	t.Helper()
	file := NewFile().SetHeader(f08FileHeader())

	bundle := NewBundle(f08BundleHeader())
	bundle.AddCheckDetail(f08Check("1"))

	cl := NewCashLetter(f08CashLetterHeader("A1"))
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

// f08Lines writes the file with the default (ASCII, one record per line)
// writer and returns the records.
func f08Lines(t *testing.T, file *File) []string {
	t.Helper()
	var buf bytes.Buffer
	if err := NewWriter(&buf).Write(file); err != nil {
		t.Fatalf("writing file: %v", err)
	}
	return strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
}

// FileControl.TotalRecordCount is "the total number of records of all types
// sent in the file". Routing Number Summary records (type 85) are records of
// the file and must be counted.
func TestFinding08_TotalRecordCountIncludesRoutingNumberSummary(t *testing.T) {
	// sanity: without a summary the count matches the records written
	plain := f08File(t, nil)
	if got, want := plain.Control.TotalRecordCount, len(f08Lines(t, plain)); got != want {
		t.Fatalf("fixture error: TotalRecordCount = %d but %d records were written", got, want)
	}

	file := f08File(t, func(cl *CashLetter) {
		rns := NewRoutingNumberSummary()
		rns.CashLetterRoutingNumber = "231380104"
		rns.RoutingNumberTotalAmount = 100000
		rns.RoutingNumberItemCount = 1
		cl.AddRoutingNumberSummary(rns)
	})
	lines := f08Lines(t, file)

	summaries := 0
	for _, line := range lines {
		if strings.HasPrefix(line, "85") {
			summaries++
		}
	}
	if summaries != 1 {
		t.Fatalf("fixture error: %d type 85 records were written, want 1", summaries)
	}

	if got, want := file.Control.TotalRecordCount, len(lines); got != want {
		t.Fatalf("FileControl.TotalRecordCount = %d, but the file has %d records", got, want)
	}

	// the value that is actually written in the type 99 record (positions 9-16)
	last := lines[len(lines)-1]
	if !strings.HasPrefix(last, "99") {
		t.Fatalf("fixture error: last record is %q", last)
	}
	var written FileControl
	written.Parse(last)
	if written.TotalRecordCount != len(lines) {
		t.Fatalf("type 99 record says %d records, but the file has %d", written.TotalRecordCount, len(lines))
	}
}
