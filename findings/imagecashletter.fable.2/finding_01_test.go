package imagecashletter

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

// Reader.parseRoutingNumberSummary parses a Routing Number Summary (type 85) record
// but never stores the parsed record, so the cash letter that is returned by Read
// holds a nil/empty summary instead of the routing number, amount and item count
// that are in the file.
func TestFinding01_ReaderKeepsRoutingNumberSummary(t *testing.T) {
	cl := f01CashLetter("A1")

	first := NewRoutingNumberSummary()
	first.CashLetterRoutingNumber = "231380104"
	first.RoutingNumberTotalAmount = 100000
	first.RoutingNumberItemCount = 1
	first.UserField = "FIRST"
	cl.AddRoutingNumberSummary(first)

	second := NewRoutingNumberSummary()
	second.CashLetterRoutingNumber = "121042882"
	second.RoutingNumberTotalAmount = 2500
	second.RoutingNumberItemCount = 2
	second.UserField = "SECOND"
	cl.AddRoutingNumberSummary(second)

	lines := f01Lines(t, f01File(t, cl))

	read, err := f01Read(lines)
	if err != nil {
		t.Fatalf("reading a file that the Writer produced: %v", err)
	}
	if len(read.CashLetters) != 1 {
		t.Fatalf("got %d cash letters, want 1", len(read.CashLetters))
	}
	got := read.CashLetters[0].GetRoutingNumberSummary()
	if len(got) != 2 {
		t.Fatalf("got %d routing number summaries, want 2", len(got))
	}
	for i, want := range []*RoutingNumberSummary{first, second} {
		if got[i] == nil {
			t.Fatalf("routing number summary %d is nil after Read", i)
		}
		if got[i].CashLetterRoutingNumber != want.CashLetterRoutingNumber {
			t.Errorf("summary %d: CashLetterRoutingNumber = %q, want %q", i, got[i].CashLetterRoutingNumber, want.CashLetterRoutingNumber)
		}
		if got[i].RoutingNumberTotalAmount != want.RoutingNumberTotalAmount {
			t.Errorf("summary %d: RoutingNumberTotalAmount = %d, want %d", i, got[i].RoutingNumberTotalAmount, want.RoutingNumberTotalAmount)
		}
		if got[i].RoutingNumberItemCount != want.RoutingNumberItemCount {
			t.Errorf("summary %d: RoutingNumberItemCount = %d, want %d", i, got[i].RoutingNumberItemCount, want.RoutingNumberItemCount)
		}
		if got[i].UserField != want.UserField {
			t.Errorf("summary %d: UserField = %q, want %q", i, got[i].UserField, want.UserField)
		}
	}
}

// ---- self-contained fixtures (exported API only) ----

var f01Date = time.Date(2024, time.March, 5, 15, 23, 0, 0, time.UTC)

func f01FileHeader() FileHeader {
	fh := NewFileHeader()
	fh.StandardLevel = "35"
	fh.TestFileIndicator = "T"
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = f01Date
	fh.FileCreationTime = f01Date
	fh.ResendIndicator = "N"
	fh.ImmediateDestinationName = "Citadel"
	fh.ImmediateOriginName = "Wells Fargo"
	fh.CountryCode = "US"
	return fh
}

func f01CashLetterHeader(id string) *CashLetterHeader {
	clh := NewCashLetterHeader()
	clh.CollectionTypeIndicator = "01"
	clh.DestinationRoutingNumber = "231380104"
	clh.ECEInstitutionRoutingNumber = "121042882"
	clh.CashLetterBusinessDate = f01Date
	clh.CashLetterCreationDate = f01Date
	clh.CashLetterCreationTime = f01Date
	clh.RecordTypeIndicator = "I"
	clh.DocumentationTypeIndicator = "G"
	clh.CashLetterID = id
	clh.OriginatorContactName = "Contact Name"
	clh.OriginatorContactPhoneNumber = "5558675552"
	return clh
}

func f01BundleHeader() *BundleHeader {
	bh := NewBundleHeader()
	bh.CollectionTypeIndicator = "01"
	bh.DestinationRoutingNumber = "231380104"
	bh.ECEInstitutionRoutingNumber = "121042882"
	bh.BundleBusinessDate = f01Date
	bh.BundleCreationDate = f01Date
	bh.BundleID = "9999"
	bh.BundleSequenceNumber = "1"
	bh.CycleNumber = "01"
	return bh
}

func f01ImageViewDetail() ImageViewDetail {
	ivDetail := NewImageViewDetail()
	ivDetail.ImageIndicator = 1
	ivDetail.ImageCreatorRoutingNumber = "031300012"
	ivDetail.ImageCreatorDate = f01Date
	ivDetail.ImageViewFormatIndicator = "00"
	ivDetail.ImageViewCompressionAlgorithm = "00"
	ivDetail.ImageViewDataSize = "0000000"
	ivDetail.ViewSideIndicator = 0
	ivDetail.ViewDescriptor = "00"
	ivDetail.DigitalSignatureIndicator = 0
	ivDetail.DigitalSignatureMethod = "00"
	ivDetail.OverrideIndicator = "0"
	return ivDetail
}

func f01ImageViewData() ImageViewData {
	ivData := NewImageViewData()
	ivData.EceInstitutionRoutingNumber = "121042882"
	ivData.BundleBusinessDate = f01Date
	ivData.CycleNumber = "1"
	ivData.EceInstitutionItemSequenceNumber = "1"
	ivData.SecurityOriginatorName = "Sec Orig Name"
	ivData.SecurityAuthenticatorName = "Sec Auth Name"
	ivData.SecurityKeyName = "SECURE"
	ivData.LengthImageReferenceKey = "0000"
	ivData.LengthDigitalSignature = "00000"
	ivData.LengthImageData = "0000004"
	ivData.ImageData = []byte("II*!")
	return ivData
}

func f01ImageViewAnalysis() ImageViewAnalysis {
	ivAnalysis := NewImageViewAnalysis()
	ivAnalysis.GlobalImageQuality = 2
	ivAnalysis.GlobalImageUsability = 2
	ivAnalysis.ImagingBankSpecificTest = 0
	return ivAnalysis
}

// f01Check returns a forward item of 1,000.00 with one addendum and one image view.
func f01Check() *CheckDetail {
	cd := NewCheckDetail()
	cd.AuxiliaryOnUs = "123456789"
	cd.PayorBankRoutingNumber = "03130001"
	cd.PayorBankCheckDigit = "2"
	cd.OnUs = "5558881"
	cd.ItemAmount = 100000
	cd.EceInstitutionItemSequenceNumber = "1"
	cd.DocumentationTypeIndicator = "G"
	cd.ReturnAcceptanceIndicator = "D"
	cd.MICRValidIndicator = 1
	cd.BOFDIndicator = "Y"
	cd.AddendumCount = 1
	cd.ArchiveTypeIndicator = "B"

	addA := NewCheckDetailAddendumA()
	addA.RecordNumber = 1
	addA.ReturnLocationRoutingNumber = "121042882"
	addA.BOFDEndorsementDate = f01Date
	addA.BOFDItemSequenceNumber = "1"
	addA.BOFDAccountNumber = "938383"
	addA.BOFDBranchCode = "01"
	addA.PayeeName = "Test Payee"
	addA.TruncationIndicator = "Y"
	addA.BOFDConversionIndicator = "1"
	cd.AddCheckDetailAddendumA(addA)

	cd.AddImageViewDetail(f01ImageViewDetail())
	cd.AddImageViewData(f01ImageViewData())
	cd.AddImageViewAnalysis(f01ImageViewAnalysis())
	return cd
}

// f01CashLetter returns a cash letter (not yet created) holding one bundle with one check.
func f01CashLetter(id string) CashLetter {
	bundle := NewBundle(f01BundleHeader())
	bundle.AddCheckDetail(f01Check())
	cl := NewCashLetter(f01CashLetterHeader(id))
	cl.AddBundle(bundle)
	return cl
}

// f01File creates every cash letter and then the file.
func f01File(t *testing.T, cls ...CashLetter) *File {
	t.Helper()
	file := NewFile().SetHeader(f01FileHeader())
	for i := range cls {
		if err := cls[i].Create(); err != nil {
			t.Fatalf("setup: CashLetter.Create: %v", err)
		}
		file.AddCashLetter(cls[i])
	}
	if err := file.Create(); err != nil {
		t.Fatalf("setup: File.Create: %v", err)
	}
	return file
}

// f01Lines writes the file with the default (newline delimited ASCII) writer and returns its records.
func f01Lines(t *testing.T, file *File) []string {
	t.Helper()
	var buf bytes.Buffer
	if err := NewWriter(&buf).Write(file); err != nil {
		t.Fatalf("setup: Writer.Write: %v", err)
	}
	return strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
}

func f01Read(lines []string) (File, error) {
	return NewReader(strings.NewReader(strings.Join(lines, "\n") + "\n")).Read()
}
