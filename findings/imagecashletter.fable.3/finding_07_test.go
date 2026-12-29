package imagecashletter

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

// Finding 07: File.Create does not count Credit records (type 61) in
// FileControl.TotalRecordCount.
//
// TotalRecordCount is "the total number of records of all types sent in the file,
// including the FileControl". CreditItem records (type 62) are counted, Credit records
// (type 61) are written to the file but are not counted.
func TestFinding07_TotalRecordCountIncludesCreditRecords(t *testing.T) {
	file := f07ForwardFile(t, func(cl *CashLetter, _ *Bundle) {
		cr := NewCredit()
		cr.AuxiliaryOnUs = "010910999940910"
		cr.PayorBankRoutingNumber = "999920060"
		cr.CreditAccountNumberOnUs = "50920060509383521210"
		cr.ItemAmount = 102088
		cr.DocumentationTypeIndicator = "G"
		cr.AccountTypeCode = "1"
		cr.SourceWorkCode = "3"
		cl.AddCredit(cr)
	}, 100000)

	lines := f07Lines(t, file)
	credits := 0
	for _, l := range lines {
		if strings.HasPrefix(l, "61") {
			credits++
		}
	}
	if credits != 1 {
		t.Fatalf("setup: writer emitted %d type 61 records, want 1", credits)
	}
	// 01, 10, 61, 20, 25, 70, 90, 99
	if len(lines) != 8 {
		t.Fatalf("setup: writer emitted %d records, want 8", len(lines))
	}
	if file.Control.TotalRecordCount != len(lines) {
		t.Errorf("FileControl.TotalRecordCount = %d, but the file has %d records", file.Control.TotalRecordCount, len(lines))
	}
}

func f07Date() time.Time { return time.Date(2024, 3, 5, 13, 45, 0, 0, time.UTC) }

func f07FileHeader() FileHeader {
	fh := NewFileHeader()
	fh.StandardLevel = "35"
	fh.TestFileIndicator = "T"
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = f07Date()
	fh.FileCreationTime = f07Date()
	fh.ResendIndicator = "N"
	fh.ImmediateDestinationName = "Citadel"
	fh.ImmediateOriginName = "Wells Fargo"
	fh.CountryCode = "US"
	return fh
}

func f07CashLetterHeader(id, collectionType string) *CashLetterHeader {
	clh := NewCashLetterHeader()
	clh.CollectionTypeIndicator = collectionType
	clh.DestinationRoutingNumber = "231380104"
	clh.ECEInstitutionRoutingNumber = "121042882"
	clh.CashLetterBusinessDate = f07Date()
	clh.CashLetterCreationDate = f07Date()
	clh.CashLetterCreationTime = f07Date()
	clh.RecordTypeIndicator = "I"
	clh.DocumentationTypeIndicator = "G"
	clh.CashLetterID = id
	clh.OriginatorContactName = "Contact Name"
	clh.OriginatorContactPhoneNumber = "5558675552"
	if collectionType == "03" {
		clh.ReturnsIndicator = "R"
	}
	return clh
}

func f07BundleHeader(collectionType string) *BundleHeader {
	bh := NewBundleHeader()
	bh.CollectionTypeIndicator = collectionType
	bh.DestinationRoutingNumber = "231380104"
	bh.ECEInstitutionRoutingNumber = "121042882"
	bh.BundleBusinessDate = f07Date()
	bh.BundleCreationDate = f07Date()
	bh.BundleID = "9999"
	bh.BundleSequenceNumber = "1"
	bh.CycleNumber = "01"
	return bh
}

func f07Check(amount int) *CheckDetail {
	cd := NewCheckDetail()
	cd.AuxiliaryOnUs = "123456789"
	cd.PayorBankRoutingNumber = "03130001"
	cd.PayorBankCheckDigit = "2"
	cd.OnUs = "5558881"
	cd.ItemAmount = amount
	cd.EceInstitutionItemSequenceNumber = ""
	cd.DocumentationTypeIndicator = "G"
	cd.ReturnAcceptanceIndicator = "D"
	cd.MICRValidIndicator = 1
	cd.BOFDIndicator = "Y"
	cd.AddendumCount = 0
	cd.CorrectionIndicator = 0
	cd.ArchiveTypeIndicator = "B"
	return cd
}

func f07Return(amount int) *ReturnDetail {
	rd := NewReturnDetail()
	rd.PayorBankRoutingNumber = "03130001"
	rd.PayorBankCheckDigit = "2"
	rd.OnUs = "5558881"
	rd.ItemAmount = amount
	rd.ReturnReason = "A"
	rd.AddendumCount = 0
	rd.DocumentationTypeIndicator = "G"
	rd.ForwardBundleDate = f07Date()
	rd.EceInstitutionItemSequenceNumber = ""
	rd.ReturnNotificationIndicator = "2"
	rd.ArchiveTypeIndicator = "B"
	rd.TimesReturned = 0
	return rd
}

// f07ForwardFile builds a file with one forward cash letter holding one bundle with the given checks.
// The mutate callback (optional) can add records to the cash letter before it is built.
func f07ForwardFile(t *testing.T, mutate func(cl *CashLetter, b *Bundle), amounts ...int) *File {
	t.Helper()
	file := NewFile().SetHeader(f07FileHeader())
	b := NewBundle(f07BundleHeader("01"))
	for _, a := range amounts {
		b.AddCheckDetail(f07Check(a))
	}
	cl := NewCashLetter(f07CashLetterHeader("A1", "01"))
	cl.AddBundle(b)
	if mutate != nil {
		mutate(&cl, b)
	}
	if err := cl.Create(); err != nil {
		t.Fatalf("setup: CashLetter.Create: %v", err)
	}
	file.AddCashLetter(cl)
	if err := file.Create(); err != nil {
		t.Fatalf("setup: File.Create: %v", err)
	}
	return file
}

// f07Lines writes the file as fixed (newline separated) ASCII records.
func f07Lines(t *testing.T, file *File) []string {
	t.Helper()
	var buf bytes.Buffer
	if err := NewWriter(&buf).Write(file); err != nil {
		t.Fatalf("setup: Write: %v", err)
	}
	return strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
}
