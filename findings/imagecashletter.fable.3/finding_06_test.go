package imagecashletter

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

// Finding 06: File.Create does not count Routing Number Summary records (type 85) in
// FileControl.TotalRecordCount.
//
// TotalRecordCount is "the total number of records of all types sent in the file,
// including the FileControl". It must be equal to the number of records that the
// Writer puts in the file.
func TestFinding06_TotalRecordCountIncludesRoutingNumberSummary(t *testing.T) {
	file := f06ForwardFile(t, func(cl *CashLetter, _ *Bundle) {
		for _, rt := range []string{"231380104", "031300012"} {
			rns := NewRoutingNumberSummary()
			rns.CashLetterRoutingNumber = rt
			rns.RoutingNumberTotalAmount = 100000
			rns.RoutingNumberItemCount = 1
			cl.AddRoutingNumberSummary(rns)
		}
	}, 100000)

	lines := f06Lines(t, file)
	summaries := 0
	for _, l := range lines {
		if strings.HasPrefix(l, "85") {
			summaries++
		}
	}
	if summaries != 2 {
		t.Fatalf("setup: writer emitted %d type 85 records, want 2", summaries)
	}
	// 01, 10, 20, 25, 70, 85, 85, 90, 99
	if len(lines) != 9 {
		t.Fatalf("setup: writer emitted %d records, want 9", len(lines))
	}
	if file.Control.TotalRecordCount != len(lines) {
		t.Errorf("FileControl.TotalRecordCount = %d, but the file has %d records", file.Control.TotalRecordCount, len(lines))
	}
}

func f06Date() time.Time { return time.Date(2024, 3, 5, 13, 45, 0, 0, time.UTC) }

func f06FileHeader() FileHeader {
	fh := NewFileHeader()
	fh.StandardLevel = "35"
	fh.TestFileIndicator = "T"
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = f06Date()
	fh.FileCreationTime = f06Date()
	fh.ResendIndicator = "N"
	fh.ImmediateDestinationName = "Citadel"
	fh.ImmediateOriginName = "Wells Fargo"
	fh.CountryCode = "US"
	return fh
}

func f06CashLetterHeader(id, collectionType string) *CashLetterHeader {
	clh := NewCashLetterHeader()
	clh.CollectionTypeIndicator = collectionType
	clh.DestinationRoutingNumber = "231380104"
	clh.ECEInstitutionRoutingNumber = "121042882"
	clh.CashLetterBusinessDate = f06Date()
	clh.CashLetterCreationDate = f06Date()
	clh.CashLetterCreationTime = f06Date()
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

func f06BundleHeader(collectionType string) *BundleHeader {
	bh := NewBundleHeader()
	bh.CollectionTypeIndicator = collectionType
	bh.DestinationRoutingNumber = "231380104"
	bh.ECEInstitutionRoutingNumber = "121042882"
	bh.BundleBusinessDate = f06Date()
	bh.BundleCreationDate = f06Date()
	bh.BundleID = "9999"
	bh.BundleSequenceNumber = "1"
	bh.CycleNumber = "01"
	return bh
}

func f06Check(amount int) *CheckDetail {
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

func f06Return(amount int) *ReturnDetail {
	rd := NewReturnDetail()
	rd.PayorBankRoutingNumber = "03130001"
	rd.PayorBankCheckDigit = "2"
	rd.OnUs = "5558881"
	rd.ItemAmount = amount
	rd.ReturnReason = "A"
	rd.AddendumCount = 0
	rd.DocumentationTypeIndicator = "G"
	rd.ForwardBundleDate = f06Date()
	rd.EceInstitutionItemSequenceNumber = ""
	rd.ReturnNotificationIndicator = "2"
	rd.ArchiveTypeIndicator = "B"
	rd.TimesReturned = 0
	return rd
}

// f06ForwardFile builds a file with one forward cash letter holding one bundle with the given checks.
// The mutate callback (optional) can add records to the cash letter before it is built.
func f06ForwardFile(t *testing.T, mutate func(cl *CashLetter, b *Bundle), amounts ...int) *File {
	t.Helper()
	file := NewFile().SetHeader(f06FileHeader())
	b := NewBundle(f06BundleHeader("01"))
	for _, a := range amounts {
		b.AddCheckDetail(f06Check(a))
	}
	cl := NewCashLetter(f06CashLetterHeader("A1", "01"))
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

// f06Lines writes the file as fixed (newline separated) ASCII records.
func f06Lines(t *testing.T, file *File) []string {
	t.Helper()
	var buf bytes.Buffer
	if err := NewWriter(&buf).Write(file); err != nil {
		t.Fatalf("setup: Write: %v", err)
	}
	return strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
}
