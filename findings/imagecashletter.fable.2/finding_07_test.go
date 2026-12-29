package imagecashletter

import (
	"bytes"
	"strconv"
	"strings"
	"testing"
	"time"
)

// File.Create does not count Routing Number Summary (type 85) records in
// FileControl.TotalRecordCount. The Writer does write them, so the record count in
// the File Control record is lower than the number of records in the file.
func TestFinding07_TotalRecordCountIncludesRoutingNumberSummary(t *testing.T) {
	cl := f07CashLetter("A1")

	rns := NewRoutingNumberSummary()
	rns.CashLetterRoutingNumber = "231380104"
	rns.RoutingNumberTotalAmount = 100000
	rns.RoutingNumberItemCount = 1
	if err := rns.Validate(); err != nil {
		t.Fatalf("setup: RoutingNumberSummary is not valid: %v", err)
	}
	cl.AddRoutingNumberSummary(rns)

	file := f07File(t, cl)
	lines := f07Lines(t, file)

	summaries := 0
	for _, line := range lines {
		if strings.HasPrefix(line, "85") {
			summaries++
		}
	}
	if summaries != 1 {
		t.Fatalf("setup: the written file has %d Routing Number Summary records, want 1", summaries)
	}

	if file.Control.TotalRecordCount != len(lines) {
		t.Errorf("FileControl.TotalRecordCount = %d, but the file has %d records", file.Control.TotalRecordCount, len(lines))
	}

	// the same number is in the File Control record of the written file
	last := lines[len(lines)-1]
	written, err := strconv.Atoi(last[8:16])
	if err != nil {
		t.Fatalf("setup: File Control record count %q: %v", last[8:16], err)
	}
	if written != len(lines) {
		t.Errorf("File Control record has total record count %d, but the file has %d records", written, len(lines))
	}
}

// ---- self-contained fixtures (exported API only) ----

var f07Date = time.Date(2024, time.March, 5, 15, 23, 0, 0, time.UTC)

func f07FileHeader() FileHeader {
	fh := NewFileHeader()
	fh.StandardLevel = "35"
	fh.TestFileIndicator = "T"
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = f07Date
	fh.FileCreationTime = f07Date
	fh.ResendIndicator = "N"
	fh.ImmediateDestinationName = "Citadel"
	fh.ImmediateOriginName = "Wells Fargo"
	fh.CountryCode = "US"
	return fh
}

func f07CashLetterHeader(id string) *CashLetterHeader {
	clh := NewCashLetterHeader()
	clh.CollectionTypeIndicator = "01"
	clh.DestinationRoutingNumber = "231380104"
	clh.ECEInstitutionRoutingNumber = "121042882"
	clh.CashLetterBusinessDate = f07Date
	clh.CashLetterCreationDate = f07Date
	clh.CashLetterCreationTime = f07Date
	clh.RecordTypeIndicator = "I"
	clh.DocumentationTypeIndicator = "G"
	clh.CashLetterID = id
	clh.OriginatorContactName = "Contact Name"
	clh.OriginatorContactPhoneNumber = "5558675552"
	return clh
}

func f07BundleHeader() *BundleHeader {
	bh := NewBundleHeader()
	bh.CollectionTypeIndicator = "01"
	bh.DestinationRoutingNumber = "231380104"
	bh.ECEInstitutionRoutingNumber = "121042882"
	bh.BundleBusinessDate = f07Date
	bh.BundleCreationDate = f07Date
	bh.BundleID = "9999"
	bh.BundleSequenceNumber = "1"
	bh.CycleNumber = "01"
	return bh
}

func f07ImageViewDetail() ImageViewDetail {
	ivDetail := NewImageViewDetail()
	ivDetail.ImageIndicator = 1
	ivDetail.ImageCreatorRoutingNumber = "031300012"
	ivDetail.ImageCreatorDate = f07Date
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

func f07ImageViewData() ImageViewData {
	ivData := NewImageViewData()
	ivData.EceInstitutionRoutingNumber = "121042882"
	ivData.BundleBusinessDate = f07Date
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

func f07ImageViewAnalysis() ImageViewAnalysis {
	ivAnalysis := NewImageViewAnalysis()
	ivAnalysis.GlobalImageQuality = 2
	ivAnalysis.GlobalImageUsability = 2
	ivAnalysis.ImagingBankSpecificTest = 0
	return ivAnalysis
}

// f07Check returns a forward item of 1,000.00 with one addendum and one image view.
func f07Check() *CheckDetail {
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
	addA.BOFDEndorsementDate = f07Date
	addA.BOFDItemSequenceNumber = "1"
	addA.BOFDAccountNumber = "938383"
	addA.BOFDBranchCode = "01"
	addA.PayeeName = "Test Payee"
	addA.TruncationIndicator = "Y"
	addA.BOFDConversionIndicator = "1"
	cd.AddCheckDetailAddendumA(addA)

	cd.AddImageViewDetail(f07ImageViewDetail())
	cd.AddImageViewData(f07ImageViewData())
	cd.AddImageViewAnalysis(f07ImageViewAnalysis())
	return cd
}

// f07CashLetter returns a cash letter (not yet created) holding one bundle with one check.
func f07CashLetter(id string) CashLetter {
	bundle := NewBundle(f07BundleHeader())
	bundle.AddCheckDetail(f07Check())
	cl := NewCashLetter(f07CashLetterHeader(id))
	cl.AddBundle(bundle)
	return cl
}

// f07File creates every cash letter and then the file.
func f07File(t *testing.T, cls ...CashLetter) *File {
	t.Helper()
	file := NewFile().SetHeader(f07FileHeader())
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

// f07Lines writes the file with the default (newline delimited ASCII) writer and returns its records.
func f07Lines(t *testing.T, file *File) []string {
	t.Helper()
	var buf bytes.Buffer
	if err := NewWriter(&buf).Write(file); err != nil {
		t.Fatalf("setup: Writer.Write: %v", err)
	}
	return strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
}

func f07Read(lines []string) (File, error) {
	return NewReader(strings.NewReader(strings.Join(lines, "\n") + "\n")).Read()
}
