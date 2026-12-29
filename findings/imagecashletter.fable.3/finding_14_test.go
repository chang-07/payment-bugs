package imagecashletter

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

// Finding 14: CashLetter.Create throws away the SettlementDate that the caller put in the
// CashLetterControl and writes the current date.
//
// NewCashLetter gives the cash letter a CashLetterControl so that the caller can set the
// fields that cannot be computed. ECEInstitutionName survives Create, SettlementDate does not.
func TestFinding14_CreateKeepsSettlementDate(t *testing.T) {
	b := NewBundle(f14BundleHeader("01"))
	b.AddCheckDetail(f14Check(100000))

	cl := NewCashLetter(f14CashLetterHeader("A1", "01"))
	cl.GetControl().ECEInstitutionName = "Wells Fargo"
	cl.GetControl().SettlementDate = time.Date(2020, 1, 2, 0, 0, 0, 0, time.UTC)
	cl.AddBundle(b)

	if err := cl.Create(); err != nil {
		t.Fatalf("CashLetter.Create: %v", err)
	}

	if got := cl.GetControl().ECEInstitutionName; got != "Wells Fargo" {
		t.Fatalf("ECEInstitutionName = %q, want Wells Fargo", got)
	}
	if got := cl.GetControl().SettlementDateField(); got != "20200102" {
		t.Errorf("SettlementDate after Create = %s, want 20200102", got)
	}
	if record := cl.GetControl().String(); record[57:65] != "20200102" {
		t.Errorf("settlement date in the Cash Letter Control record = %q, want 20200102", record[57:65])
	}
}

func f14Date() time.Time { return time.Date(2024, 3, 5, 13, 45, 0, 0, time.UTC) }

func f14FileHeader() FileHeader {
	fh := NewFileHeader()
	fh.StandardLevel = "35"
	fh.TestFileIndicator = "T"
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = f14Date()
	fh.FileCreationTime = f14Date()
	fh.ResendIndicator = "N"
	fh.ImmediateDestinationName = "Citadel"
	fh.ImmediateOriginName = "Wells Fargo"
	fh.CountryCode = "US"
	return fh
}

func f14CashLetterHeader(id, collectionType string) *CashLetterHeader {
	clh := NewCashLetterHeader()
	clh.CollectionTypeIndicator = collectionType
	clh.DestinationRoutingNumber = "231380104"
	clh.ECEInstitutionRoutingNumber = "121042882"
	clh.CashLetterBusinessDate = f14Date()
	clh.CashLetterCreationDate = f14Date()
	clh.CashLetterCreationTime = f14Date()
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

func f14BundleHeader(collectionType string) *BundleHeader {
	bh := NewBundleHeader()
	bh.CollectionTypeIndicator = collectionType
	bh.DestinationRoutingNumber = "231380104"
	bh.ECEInstitutionRoutingNumber = "121042882"
	bh.BundleBusinessDate = f14Date()
	bh.BundleCreationDate = f14Date()
	bh.BundleID = "9999"
	bh.BundleSequenceNumber = "1"
	bh.CycleNumber = "01"
	return bh
}

func f14Check(amount int) *CheckDetail {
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

func f14Return(amount int) *ReturnDetail {
	rd := NewReturnDetail()
	rd.PayorBankRoutingNumber = "03130001"
	rd.PayorBankCheckDigit = "2"
	rd.OnUs = "5558881"
	rd.ItemAmount = amount
	rd.ReturnReason = "A"
	rd.AddendumCount = 0
	rd.DocumentationTypeIndicator = "G"
	rd.ForwardBundleDate = f14Date()
	rd.EceInstitutionItemSequenceNumber = ""
	rd.ReturnNotificationIndicator = "2"
	rd.ArchiveTypeIndicator = "B"
	rd.TimesReturned = 0
	return rd
}

// f14ForwardFile builds a file with one forward cash letter holding one bundle with the given checks.
// The mutate callback (optional) can add records to the cash letter before it is built.
func f14ForwardFile(t *testing.T, mutate func(cl *CashLetter, b *Bundle), amounts ...int) *File {
	t.Helper()
	file := NewFile().SetHeader(f14FileHeader())
	b := NewBundle(f14BundleHeader("01"))
	for _, a := range amounts {
		b.AddCheckDetail(f14Check(a))
	}
	cl := NewCashLetter(f14CashLetterHeader("A1", "01"))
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

// f14Lines writes the file as fixed (newline separated) ASCII records.
func f14Lines(t *testing.T, file *File) []string {
	t.Helper()
	var buf bytes.Buffer
	if err := NewWriter(&buf).Write(file); err != nil {
		t.Fatalf("setup: Write: %v", err)
	}
	return strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
}
