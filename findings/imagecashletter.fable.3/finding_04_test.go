package imagecashletter

import (
	"bytes"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Finding 04: CashLetter.Create gives every ReturnDetail in a bundle the same
// ECE Institution Item Sequence Number.
//
// For forward items the sequence number counts 1, 2, 3 ... inside a bundle. For return
// items the counter never moves, so all returns get number 1 and cannot be told apart.
func TestFinding04_ReturnItemSequenceNumbersIncrement(t *testing.T) {
	b := NewBundle(f04BundleHeader("03"))
	for i := 0; i < 3; i++ {
		b.AddReturnDetail(f04Return(1000 + i))
	}
	cl := NewCashLetter(f04CashLetterHeader("A1", "03"))
	cl.AddBundle(b)
	if err := cl.Create(); err != nil {
		t.Fatalf("CashLetter.Create: %v", err)
	}

	for i, rd := range cl.Bundles[0].Returns {
		got, err := strconv.Atoi(strings.TrimSpace(rd.EceInstitutionItemSequenceNumber))
		if err != nil {
			t.Fatalf("return %d: sequence number %q is not numeric", i, rd.EceInstitutionItemSequenceNumber)
		}
		if got != i+1 {
			t.Errorf("return %d: EceInstitutionItemSequenceNumber = %d, want %d", i, got, i+1)
		}
	}
}

func f04Date() time.Time { return time.Date(2024, 3, 5, 13, 45, 0, 0, time.UTC) }

func f04FileHeader() FileHeader {
	fh := NewFileHeader()
	fh.StandardLevel = "35"
	fh.TestFileIndicator = "T"
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = f04Date()
	fh.FileCreationTime = f04Date()
	fh.ResendIndicator = "N"
	fh.ImmediateDestinationName = "Citadel"
	fh.ImmediateOriginName = "Wells Fargo"
	fh.CountryCode = "US"
	return fh
}

func f04CashLetterHeader(id, collectionType string) *CashLetterHeader {
	clh := NewCashLetterHeader()
	clh.CollectionTypeIndicator = collectionType
	clh.DestinationRoutingNumber = "231380104"
	clh.ECEInstitutionRoutingNumber = "121042882"
	clh.CashLetterBusinessDate = f04Date()
	clh.CashLetterCreationDate = f04Date()
	clh.CashLetterCreationTime = f04Date()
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

func f04BundleHeader(collectionType string) *BundleHeader {
	bh := NewBundleHeader()
	bh.CollectionTypeIndicator = collectionType
	bh.DestinationRoutingNumber = "231380104"
	bh.ECEInstitutionRoutingNumber = "121042882"
	bh.BundleBusinessDate = f04Date()
	bh.BundleCreationDate = f04Date()
	bh.BundleID = "9999"
	bh.BundleSequenceNumber = "1"
	bh.CycleNumber = "01"
	return bh
}

func f04Check(amount int) *CheckDetail {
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

func f04Return(amount int) *ReturnDetail {
	rd := NewReturnDetail()
	rd.PayorBankRoutingNumber = "03130001"
	rd.PayorBankCheckDigit = "2"
	rd.OnUs = "5558881"
	rd.ItemAmount = amount
	rd.ReturnReason = "A"
	rd.AddendumCount = 0
	rd.DocumentationTypeIndicator = "G"
	rd.ForwardBundleDate = f04Date()
	rd.EceInstitutionItemSequenceNumber = ""
	rd.ReturnNotificationIndicator = "2"
	rd.ArchiveTypeIndicator = "B"
	rd.TimesReturned = 0
	return rd
}

// f04ForwardFile builds a file with one forward cash letter holding one bundle with the given checks.
// The mutate callback (optional) can add records to the cash letter before it is built.
func f04ForwardFile(t *testing.T, mutate func(cl *CashLetter, b *Bundle), amounts ...int) *File {
	t.Helper()
	file := NewFile().SetHeader(f04FileHeader())
	b := NewBundle(f04BundleHeader("01"))
	for _, a := range amounts {
		b.AddCheckDetail(f04Check(a))
	}
	cl := NewCashLetter(f04CashLetterHeader("A1", "01"))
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

// f04Lines writes the file as fixed (newline separated) ASCII records.
func f04Lines(t *testing.T, file *File) []string {
	t.Helper()
	var buf bytes.Buffer
	if err := NewWriter(&buf).Write(file); err != nil {
		t.Fatalf("setup: Write: %v", err)
	}
	return strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
}
