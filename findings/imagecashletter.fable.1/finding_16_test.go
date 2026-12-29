package imagecashletter

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

var f16Date = time.Date(2024, 5, 6, 10, 30, 0, 0, time.UTC)

func f16FileHeader() FileHeader {
	fh := NewFileHeader()
	fh.StandardLevel = "35"
	fh.TestFileIndicator = "T"
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = f16Date
	fh.FileCreationTime = f16Date
	fh.ResendIndicator = "N"
	fh.ImmediateDestinationName = "Citadel"
	fh.ImmediateOriginName = "Wells Fargo"
	fh.CountryCode = "US"
	return fh
}

func f16CashLetterHeader(id string) *CashLetterHeader {
	clh := NewCashLetterHeader()
	clh.CollectionTypeIndicator = "01"
	clh.DestinationRoutingNumber = "231380104"
	clh.ECEInstitutionRoutingNumber = "121042882"
	clh.CashLetterBusinessDate = f16Date
	clh.CashLetterCreationDate = f16Date
	clh.CashLetterCreationTime = f16Date
	clh.RecordTypeIndicator = "E"
	clh.DocumentationTypeIndicator = "C"
	clh.CashLetterID = id
	clh.OriginatorContactName = "Contact Name"
	clh.OriginatorContactPhoneNumber = "5558675552"
	return clh
}

func f16BundleHeader() *BundleHeader {
	bh := NewBundleHeader()
	bh.CollectionTypeIndicator = "01"
	bh.DestinationRoutingNumber = "231380104"
	bh.ECEInstitutionRoutingNumber = "121042882"
	bh.BundleBusinessDate = f16Date
	bh.BundleCreationDate = f16Date
	bh.BundleID = "9999"
	bh.BundleSequenceNumber = "1"
	bh.CycleNumber = "01"
	return bh
}

// f16Check returns a forward item of $1,000.00 with one BOFD addendum.
func f16Check(seq string) *CheckDetail {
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
	addendumA.BOFDEndorsementDate = f16Date
	addendumA.BOFDItemSequenceNumber = seq
	addendumA.BOFDAccountNumber = "938383"
	addendumA.BOFDBranchCode = "01"
	addendumA.PayeeName = "Test Payee"
	addendumA.TruncationIndicator = "Y"
	addendumA.BOFDConversionIndicator = "1"
	cd.AddCheckDetailAddendumA(addendumA)
	return cd
}

// f16File builds one cash letter with one bundle holding one check. mutate may
// change the cash letter before the control records are built.
func f16File(t *testing.T, mutate func(cl *CashLetter)) *File {
	t.Helper()
	file := NewFile().SetHeader(f16FileHeader())

	bundle := NewBundle(f16BundleHeader())
	bundle.AddCheckDetail(f16Check("1"))

	cl := NewCashLetter(f16CashLetterHeader("A1"))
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

// f16Lines writes the file with the default (ASCII, one record per line)
// writer and returns the records.
func f16Lines(t *testing.T, file *File) []string {
	t.Helper()
	var buf bytes.Buffer
	if err := NewWriter(&buf).Write(file); err != nil {
		t.Fatalf("writing file: %v", err)
	}
	return strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
}

func f16CreditItem(t *testing.T) *CreditItem {
	t.Helper()
	ci := NewCreditItem()
	ci.AuxiliaryOnUs = "123456789"
	ci.PostingBankRoutingNumber = "031300012"
	ci.OnUs = "5558881"
	ci.ItemAmount = 100000
	ci.CreditItemSequenceNumber = "1"
	ci.DocumentationTypeIndicator = "G"
	ci.AccountTypeCode = "1"
	ci.SourceWorkCode = "01"
	if err := ci.Validate(); err != nil {
		t.Fatalf("fixture error: credit item is invalid: %v", err)
	}
	return ci
}

// The item count of the File Control Record must agree with the item counts
// of the Cash Letter Control Records of the same file. Both records carry a
// CreditTotalIndicator that says whether credit items are part of the totals,
// so with the same indicator value the two levels must count the same items.
func TestFinding16_FileItemCountMatchesCashLetterItemCount(t *testing.T) {
	// sanity: without credit items both levels agree
	plain := f16File(t, nil)
	if got, want := plain.Control.TotalItemCount, plain.CashLetters[0].CashLetterControl.CashLetterItemsCount; got != want {
		t.Fatalf("fixture error: file item count %d, cash letter item count %d", got, want)
	}

	file := f16File(t, func(cl *CashLetter) {
		cl.AddCreditItem(f16CreditItem(t))
	})

	lines := f16Lines(t, file)
	creditItems := 0
	for _, line := range lines {
		if strings.HasPrefix(line, "62") {
			creditItems++
		}
	}
	if creditItems != 1 {
		t.Fatalf("fixture error: %d type 62 records were written, want 1", creditItems)
	}

	clc := file.CashLetters[0].CashLetterControl
	if file.Control.CreditTotalIndicator != clc.CreditTotalIndicator {
		t.Fatalf("CreditTotalIndicator differs: file control %d, cash letter control %d",
			file.Control.CreditTotalIndicator, clc.CreditTotalIndicator)
	}
	if file.Control.TotalItemCount != clc.CashLetterItemsCount {
		t.Errorf("FileControl.TotalItemCount = %d but the only cash letter reports %d items (CreditTotalIndicator %d on both)",
			file.Control.TotalItemCount, clc.CashLetterItemsCount, clc.CreditTotalIndicator)
	}
}
