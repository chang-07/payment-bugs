package imagecashletter

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

// Bundle.build (called by CashLetter.Create and File.Create) makes a new
// BundleControl and copies nothing from the old one. The User Field of the Bundle
// Control record (positions 36-55) that the caller gave is lost, so it is not in
// the file that is written.
func TestFinding23_BuildKeepsBundleControlUserField(t *testing.T) {
	cl := f23CashLetter("A1")
	cl.Bundles[0].GetControl().UserField = "BUNDLE USER FIELD"

	file := f23File(t, cl) // CashLetter.Create and File.Create

	if got := file.CashLetters[0].Bundles[0].GetControl().UserField; got != "BUNDLE USER FIELD" {
		t.Errorf("BundleControl.UserField after Create = %q, want %q", got, "BUNDLE USER FIELD")
	}

	found := false
	for _, line := range f23Lines(t, file) {
		if strings.HasPrefix(line, "70") {
			found = true
			if got := strings.TrimSpace(line[35:55]); got != "BUNDLE USER FIELD" {
				t.Errorf("User Field in the written Bundle Control record = %q, want %q", got, "BUNDLE USER FIELD")
			}
		}
	}
	if !found {
		t.Fatal("setup: no Bundle Control record in the written file")
	}
}

// ---- self-contained fixtures (exported API only) ----

var f23Date = time.Date(2024, time.March, 5, 15, 23, 0, 0, time.UTC)

func f23FileHeader() FileHeader {
	fh := NewFileHeader()
	fh.StandardLevel = "35"
	fh.TestFileIndicator = "T"
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = f23Date
	fh.FileCreationTime = f23Date
	fh.ResendIndicator = "N"
	fh.ImmediateDestinationName = "Citadel"
	fh.ImmediateOriginName = "Wells Fargo"
	fh.CountryCode = "US"
	return fh
}

func f23CashLetterHeader(id string) *CashLetterHeader {
	clh := NewCashLetterHeader()
	clh.CollectionTypeIndicator = "01"
	clh.DestinationRoutingNumber = "231380104"
	clh.ECEInstitutionRoutingNumber = "121042882"
	clh.CashLetterBusinessDate = f23Date
	clh.CashLetterCreationDate = f23Date
	clh.CashLetterCreationTime = f23Date
	clh.RecordTypeIndicator = "I"
	clh.DocumentationTypeIndicator = "G"
	clh.CashLetterID = id
	clh.OriginatorContactName = "Contact Name"
	clh.OriginatorContactPhoneNumber = "5558675552"
	return clh
}

func f23BundleHeader() *BundleHeader {
	bh := NewBundleHeader()
	bh.CollectionTypeIndicator = "01"
	bh.DestinationRoutingNumber = "231380104"
	bh.ECEInstitutionRoutingNumber = "121042882"
	bh.BundleBusinessDate = f23Date
	bh.BundleCreationDate = f23Date
	bh.BundleID = "9999"
	bh.BundleSequenceNumber = "1"
	bh.CycleNumber = "01"
	return bh
}

func f23ImageViewDetail() ImageViewDetail {
	ivDetail := NewImageViewDetail()
	ivDetail.ImageIndicator = 1
	ivDetail.ImageCreatorRoutingNumber = "031300012"
	ivDetail.ImageCreatorDate = f23Date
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

func f23ImageViewData() ImageViewData {
	ivData := NewImageViewData()
	ivData.EceInstitutionRoutingNumber = "121042882"
	ivData.BundleBusinessDate = f23Date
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

func f23ImageViewAnalysis() ImageViewAnalysis {
	ivAnalysis := NewImageViewAnalysis()
	ivAnalysis.GlobalImageQuality = 2
	ivAnalysis.GlobalImageUsability = 2
	ivAnalysis.ImagingBankSpecificTest = 0
	return ivAnalysis
}

// f23Check returns a forward item of 1,000.00 with one addendum and one image view.
func f23Check() *CheckDetail {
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
	addA.BOFDEndorsementDate = f23Date
	addA.BOFDItemSequenceNumber = "1"
	addA.BOFDAccountNumber = "938383"
	addA.BOFDBranchCode = "01"
	addA.PayeeName = "Test Payee"
	addA.TruncationIndicator = "Y"
	addA.BOFDConversionIndicator = "1"
	cd.AddCheckDetailAddendumA(addA)

	cd.AddImageViewDetail(f23ImageViewDetail())
	cd.AddImageViewData(f23ImageViewData())
	cd.AddImageViewAnalysis(f23ImageViewAnalysis())
	return cd
}

// f23CashLetter returns a cash letter (not yet created) holding one bundle with one check.
func f23CashLetter(id string) CashLetter {
	bundle := NewBundle(f23BundleHeader())
	bundle.AddCheckDetail(f23Check())
	cl := NewCashLetter(f23CashLetterHeader(id))
	cl.AddBundle(bundle)
	return cl
}

// f23File creates every cash letter and then the file.
func f23File(t *testing.T, cls ...CashLetter) *File {
	t.Helper()
	file := NewFile().SetHeader(f23FileHeader())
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

// f23Lines writes the file with the default (newline delimited ASCII) writer and returns its records.
func f23Lines(t *testing.T, file *File) []string {
	t.Helper()
	var buf bytes.Buffer
	if err := NewWriter(&buf).Write(file); err != nil {
		t.Fatalf("setup: Writer.Write: %v", err)
	}
	return strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
}

func f23Read(lines []string) (File, error) {
	return NewReader(strings.NewReader(strings.Join(lines, "\n") + "\n")).Read()
}
