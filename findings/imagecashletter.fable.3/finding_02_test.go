package imagecashletter

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

// Finding 02: Reader drops Routing Number Summary records (type 85).
//
// A file that the Writer produced with a Routing Number Summary must give the same
// summary back when it is read. The reader parses the record, but never stores it.
func TestFinding02_ReaderKeepsRoutingNumberSummary(t *testing.T) {
	file := f02ForwardFile(t, func(cl *CashLetter, _ *Bundle) {
		rns := NewRoutingNumberSummary()
		rns.CashLetterRoutingNumber = "231380104"
		rns.RoutingNumberTotalAmount = 100000
		rns.RoutingNumberItemCount = 1
		rns.UserField = "RNSUF"
		cl.AddRoutingNumberSummary(rns)
	}, 100000)

	lines := f02Lines(t, file)
	found := false
	for _, l := range lines {
		if strings.HasPrefix(l, "85") {
			found = true
		}
	}
	if !found {
		t.Fatalf("setup: writer did not emit a type 85 record")
	}

	read, err := NewReader(strings.NewReader(strings.Join(lines, "\n") + "\n")).Read()
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if len(read.CashLetters) != 1 {
		t.Fatalf("got %d cash letters, want 1", len(read.CashLetters))
	}
	summaries := read.CashLetters[0].GetRoutingNumberSummary()
	if len(summaries) != 1 {
		t.Fatalf("got %d routing number summaries, want 1", len(summaries))
	}
	got := summaries[0]
	if got == nil {
		t.Fatalf("routing number summary was read as nil: the record data is lost")
	}
	if got.CashLetterRoutingNumber != "231380104" {
		t.Errorf("CashLetterRoutingNumber = %q, want 231380104", got.CashLetterRoutingNumber)
	}
	if got.RoutingNumberTotalAmount != 100000 {
		t.Errorf("RoutingNumberTotalAmount = %d, want 100000", got.RoutingNumberTotalAmount)
	}
	if got.RoutingNumberItemCount != 1 {
		t.Errorf("RoutingNumberItemCount = %d, want 1", got.RoutingNumberItemCount)
	}
	if got.UserField != "RNSUF" {
		t.Errorf("UserField = %q, want RNSUF", got.UserField)
	}
}

func f02Date() time.Time { return time.Date(2024, 3, 5, 13, 45, 0, 0, time.UTC) }

func f02FileHeader() FileHeader {
	fh := NewFileHeader()
	fh.StandardLevel = "35"
	fh.TestFileIndicator = "T"
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = f02Date()
	fh.FileCreationTime = f02Date()
	fh.ResendIndicator = "N"
	fh.ImmediateDestinationName = "Citadel"
	fh.ImmediateOriginName = "Wells Fargo"
	fh.CountryCode = "US"
	return fh
}

func f02CashLetterHeader(id, collectionType string) *CashLetterHeader {
	clh := NewCashLetterHeader()
	clh.CollectionTypeIndicator = collectionType
	clh.DestinationRoutingNumber = "231380104"
	clh.ECEInstitutionRoutingNumber = "121042882"
	clh.CashLetterBusinessDate = f02Date()
	clh.CashLetterCreationDate = f02Date()
	clh.CashLetterCreationTime = f02Date()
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

func f02BundleHeader(collectionType string) *BundleHeader {
	bh := NewBundleHeader()
	bh.CollectionTypeIndicator = collectionType
	bh.DestinationRoutingNumber = "231380104"
	bh.ECEInstitutionRoutingNumber = "121042882"
	bh.BundleBusinessDate = f02Date()
	bh.BundleCreationDate = f02Date()
	bh.BundleID = "9999"
	bh.BundleSequenceNumber = "1"
	bh.CycleNumber = "01"
	return bh
}

func f02Check(amount int) *CheckDetail {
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

func f02Return(amount int) *ReturnDetail {
	rd := NewReturnDetail()
	rd.PayorBankRoutingNumber = "03130001"
	rd.PayorBankCheckDigit = "2"
	rd.OnUs = "5558881"
	rd.ItemAmount = amount
	rd.ReturnReason = "A"
	rd.AddendumCount = 0
	rd.DocumentationTypeIndicator = "G"
	rd.ForwardBundleDate = f02Date()
	rd.EceInstitutionItemSequenceNumber = ""
	rd.ReturnNotificationIndicator = "2"
	rd.ArchiveTypeIndicator = "B"
	rd.TimesReturned = 0
	return rd
}

// f02ForwardFile builds a file with one forward cash letter holding one bundle with the given checks.
// The mutate callback (optional) can add records to the cash letter before it is built.
func f02ForwardFile(t *testing.T, mutate func(cl *CashLetter, b *Bundle), amounts ...int) *File {
	t.Helper()
	file := NewFile().SetHeader(f02FileHeader())
	b := NewBundle(f02BundleHeader("01"))
	for _, a := range amounts {
		b.AddCheckDetail(f02Check(a))
	}
	cl := NewCashLetter(f02CashLetterHeader("A1", "01"))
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

// f02Lines writes the file as fixed (newline separated) ASCII records.
func f02Lines(t *testing.T, file *File) []string {
	t.Helper()
	var buf bytes.Buffer
	if err := NewWriter(&buf).Write(file); err != nil {
		t.Fatalf("setup: Write: %v", err)
	}
	return strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
}
