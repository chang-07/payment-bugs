package imagecashletter

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

// Finding 15: building a bundle throws away BundleControl.UserField.
//
// CashLetter.Create and File.Create replace the Bundle Control record with a new one that
// has the computed totals, but the user field (positions 36-55) of the old record is lost.
// FileFromJSON calls File.Create, so a "userField" in a "bundleControl" JSON object can
// never reach the file.
func TestFinding15_BundleControlUserFieldSurvivesCreate(t *testing.T) {
	b := NewBundle(f15BundleHeader("01"))
	b.AddCheckDetail(f15Check(100000))
	b.GetControl().UserField = "KEEP-THIS-FIELD"

	cl := NewCashLetter(f15CashLetterHeader("A1", "01"))
	cl.AddBundle(b)
	if err := cl.Create(); err != nil {
		t.Fatalf("CashLetter.Create: %v", err)
	}
	if got := cl.Bundles[0].GetControl().UserField; got != "KEEP-THIS-FIELD" {
		t.Errorf("BundleControl.UserField after CashLetter.Create = %q, want KEEP-THIS-FIELD", got)
	}

	// set it again, File.Create builds the bundle control one more time
	cl.Bundles[0].GetControl().UserField = "KEEP-THIS-FIELD"
	file := NewFile().SetHeader(f15FileHeader())
	file.AddCashLetter(cl)
	if err := file.Create(); err != nil {
		t.Fatalf("File.Create: %v", err)
	}
	got := file.CashLetters[0].Bundles[0].GetControl()
	if got.UserField != "KEEP-THIS-FIELD" {
		t.Errorf("BundleControl.UserField after File.Create = %q, want KEEP-THIS-FIELD", got.UserField)
	}
	if got.BundleItemsCount != 1 || got.BundleTotalAmount != 100000 {
		t.Errorf("bundle totals = %d items / %d, want 1 item / 100000", got.BundleItemsCount, got.BundleTotalAmount)
	}
}

func f15Date() time.Time { return time.Date(2024, 3, 5, 13, 45, 0, 0, time.UTC) }

func f15FileHeader() FileHeader {
	fh := NewFileHeader()
	fh.StandardLevel = "35"
	fh.TestFileIndicator = "T"
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = f15Date()
	fh.FileCreationTime = f15Date()
	fh.ResendIndicator = "N"
	fh.ImmediateDestinationName = "Citadel"
	fh.ImmediateOriginName = "Wells Fargo"
	fh.CountryCode = "US"
	return fh
}

func f15CashLetterHeader(id, collectionType string) *CashLetterHeader {
	clh := NewCashLetterHeader()
	clh.CollectionTypeIndicator = collectionType
	clh.DestinationRoutingNumber = "231380104"
	clh.ECEInstitutionRoutingNumber = "121042882"
	clh.CashLetterBusinessDate = f15Date()
	clh.CashLetterCreationDate = f15Date()
	clh.CashLetterCreationTime = f15Date()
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

func f15BundleHeader(collectionType string) *BundleHeader {
	bh := NewBundleHeader()
	bh.CollectionTypeIndicator = collectionType
	bh.DestinationRoutingNumber = "231380104"
	bh.ECEInstitutionRoutingNumber = "121042882"
	bh.BundleBusinessDate = f15Date()
	bh.BundleCreationDate = f15Date()
	bh.BundleID = "9999"
	bh.BundleSequenceNumber = "1"
	bh.CycleNumber = "01"
	return bh
}

func f15Check(amount int) *CheckDetail {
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

func f15Return(amount int) *ReturnDetail {
	rd := NewReturnDetail()
	rd.PayorBankRoutingNumber = "03130001"
	rd.PayorBankCheckDigit = "2"
	rd.OnUs = "5558881"
	rd.ItemAmount = amount
	rd.ReturnReason = "A"
	rd.AddendumCount = 0
	rd.DocumentationTypeIndicator = "G"
	rd.ForwardBundleDate = f15Date()
	rd.EceInstitutionItemSequenceNumber = ""
	rd.ReturnNotificationIndicator = "2"
	rd.ArchiveTypeIndicator = "B"
	rd.TimesReturned = 0
	return rd
}

// f15ForwardFile builds a file with one forward cash letter holding one bundle with the given checks.
// The mutate callback (optional) can add records to the cash letter before it is built.
func f15ForwardFile(t *testing.T, mutate func(cl *CashLetter, b *Bundle), amounts ...int) *File {
	t.Helper()
	file := NewFile().SetHeader(f15FileHeader())
	b := NewBundle(f15BundleHeader("01"))
	for _, a := range amounts {
		b.AddCheckDetail(f15Check(a))
	}
	cl := NewCashLetter(f15CashLetterHeader("A1", "01"))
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

// f15Lines writes the file as fixed (newline separated) ASCII records.
func f15Lines(t *testing.T, file *File) []string {
	t.Helper()
	var buf bytes.Buffer
	if err := NewWriter(&buf).Write(file); err != nil {
		t.Fatalf("setup: Write: %v", err)
	}
	return strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
}
