package imagecashletter

import (
	"bytes"
	"strconv"
	"strings"
	"testing"
	"time"
)

// File.Create does not count Credit (type 61) records in FileControl.TotalRecordCount.
// The Writer does write them, so the record count in the File Control record is lower
// than the number of records in the file ("total number of records of all types sent
// in the file, including the FileControl").
func TestFinding06_TotalRecordCountIncludesCreditRecords(t *testing.T) {
	cl := f06CashLetter("A1")

	credit := NewCredit()
	credit.AuxiliaryOnUs = "010910999940910"
	credit.PayorBankRoutingNumber = "999920060"
	credit.CreditAccountNumberOnUs = "50920060509383521210"
	credit.ItemAmount = 100000
	credit.DocumentationTypeIndicator = "G"
	credit.AccountTypeCode = "1"
	credit.SourceWorkCode = "3"
	if err := credit.Validate(); err != nil {
		t.Fatalf("setup: Credit is not valid: %v", err)
	}
	cl.AddCredit(credit)

	file := f06File(t, cl)
	lines := f06Lines(t, file)

	credits := 0
	for _, line := range lines {
		if strings.HasPrefix(line, "61") {
			credits++
		}
	}
	if credits != 1 {
		t.Fatalf("setup: the written file has %d Credit records, want 1", credits)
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

var f06Date = time.Date(2024, time.March, 5, 15, 23, 0, 0, time.UTC)

func f06FileHeader() FileHeader {
	fh := NewFileHeader()
	fh.StandardLevel = "35"
	fh.TestFileIndicator = "T"
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = f06Date
	fh.FileCreationTime = f06Date
	fh.ResendIndicator = "N"
	fh.ImmediateDestinationName = "Citadel"
	fh.ImmediateOriginName = "Wells Fargo"
	fh.CountryCode = "US"
	return fh
}

func f06CashLetterHeader(id string) *CashLetterHeader {
	clh := NewCashLetterHeader()
	clh.CollectionTypeIndicator = "01"
	clh.DestinationRoutingNumber = "231380104"
	clh.ECEInstitutionRoutingNumber = "121042882"
	clh.CashLetterBusinessDate = f06Date
	clh.CashLetterCreationDate = f06Date
	clh.CashLetterCreationTime = f06Date
	clh.RecordTypeIndicator = "I"
	clh.DocumentationTypeIndicator = "G"
	clh.CashLetterID = id
	clh.OriginatorContactName = "Contact Name"
	clh.OriginatorContactPhoneNumber = "5558675552"
	return clh
}

func f06BundleHeader() *BundleHeader {
	bh := NewBundleHeader()
	bh.CollectionTypeIndicator = "01"
	bh.DestinationRoutingNumber = "231380104"
	bh.ECEInstitutionRoutingNumber = "121042882"
	bh.BundleBusinessDate = f06Date
	bh.BundleCreationDate = f06Date
	bh.BundleID = "9999"
	bh.BundleSequenceNumber = "1"
	bh.CycleNumber = "01"
	return bh
}

func f06ImageViewDetail() ImageViewDetail {
	ivDetail := NewImageViewDetail()
	ivDetail.ImageIndicator = 1
	ivDetail.ImageCreatorRoutingNumber = "031300012"
	ivDetail.ImageCreatorDate = f06Date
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

func f06ImageViewData() ImageViewData {
	ivData := NewImageViewData()
	ivData.EceInstitutionRoutingNumber = "121042882"
	ivData.BundleBusinessDate = f06Date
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

func f06ImageViewAnalysis() ImageViewAnalysis {
	ivAnalysis := NewImageViewAnalysis()
	ivAnalysis.GlobalImageQuality = 2
	ivAnalysis.GlobalImageUsability = 2
	ivAnalysis.ImagingBankSpecificTest = 0
	return ivAnalysis
}

// f06Check returns a forward item of 1,000.00 with one addendum and one image view.
func f06Check() *CheckDetail {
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
	addA.BOFDEndorsementDate = f06Date
	addA.BOFDItemSequenceNumber = "1"
	addA.BOFDAccountNumber = "938383"
	addA.BOFDBranchCode = "01"
	addA.PayeeName = "Test Payee"
	addA.TruncationIndicator = "Y"
	addA.BOFDConversionIndicator = "1"
	cd.AddCheckDetailAddendumA(addA)

	cd.AddImageViewDetail(f06ImageViewDetail())
	cd.AddImageViewData(f06ImageViewData())
	cd.AddImageViewAnalysis(f06ImageViewAnalysis())
	return cd
}

// f06CashLetter returns a cash letter (not yet created) holding one bundle with one check.
func f06CashLetter(id string) CashLetter {
	bundle := NewBundle(f06BundleHeader())
	bundle.AddCheckDetail(f06Check())
	cl := NewCashLetter(f06CashLetterHeader(id))
	cl.AddBundle(bundle)
	return cl
}

// f06File creates every cash letter and then the file.
func f06File(t *testing.T, cls ...CashLetter) *File {
	t.Helper()
	file := NewFile().SetHeader(f06FileHeader())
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

// f06Lines writes the file with the default (newline delimited ASCII) writer and returns its records.
func f06Lines(t *testing.T, file *File) []string {
	t.Helper()
	var buf bytes.Buffer
	if err := NewWriter(&buf).Write(file); err != nil {
		t.Fatalf("setup: Writer.Write: %v", err)
	}
	return strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
}

func f06Read(lines []string) (File, error) {
	return NewReader(strings.NewReader(strings.Join(lines, "\n") + "\n")).Read()
}
