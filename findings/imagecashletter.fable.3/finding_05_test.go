package imagecashletter

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

// Finding 05: Bundle.ValidateReturnItems never validates the ImageViewData and
// ImageViewAnalysis records of a return item (it validates ImageViewDetail three times).
//
// The same invalid image records are rejected for a forward item by ValidateForwardItems.

func f05Detail() ImageViewDetail {
	ivDetail := NewImageViewDetail()
	ivDetail.ImageIndicator = 1
	ivDetail.ImageCreatorRoutingNumber = "031300012"
	ivDetail.ImageCreatorDate = f05Date()
	ivDetail.ImageViewFormatIndicator = "00"
	ivDetail.ImageViewCompressionAlgorithm = "00"
	ivDetail.ImageViewDataSize = "0000000"
	ivDetail.ViewSideIndicator = 0
	ivDetail.ViewDescriptor = "00"
	ivDetail.DigitalSignatureMethod = "00"
	ivDetail.OverrideIndicator = "0"
	return ivDetail
}

func f05Data() ImageViewData {
	ivData := NewImageViewData()
	ivData.EceInstitutionRoutingNumber = "121042882"
	ivData.BundleBusinessDate = f05Date()
	ivData.CycleNumber = "1"
	ivData.LengthImageReferenceKey = "0000"
	ivData.LengthDigitalSignature = "0"
	ivData.LengthImageData = "0000001"
	ivData.ImageData = []byte(" ")
	return ivData
}

func TestFinding05_ReturnItemInvalidImageViewDataIsRejected(t *testing.T) {
	bad := f05Data()
	bad.EceInstitutionRoutingNumber = "" // mandatory field
	if bad.Validate() == nil {
		t.Fatalf("setup: the ImageViewData record must be invalid")
	}

	b := NewBundle(f05BundleHeader("03"))

	// reference: forward item
	cd := f05Check(1000)
	cd.AddImageViewDetail(f05Detail())
	cd.AddImageViewData(bad)
	if err := b.ValidateForwardItems(cd); err == nil {
		t.Fatalf("setup: forward item with an invalid ImageViewData was accepted")
	}

	rd := f05Return(1000)
	rd.AddImageViewDetail(f05Detail())
	rd.AddImageViewData(bad)
	if err := b.ValidateReturnItems(rd); err == nil {
		t.Errorf("ValidateReturnItems accepted a return item with an invalid ImageViewData record")
	}
}

func TestFinding05_ReturnItemInvalidImageViewAnalysisIsRejected(t *testing.T) {
	bad := NewImageViewAnalysis()
	bad.GlobalImageQuality = 9 // only 0, 1 and 2 are defined
	if bad.Validate() == nil {
		t.Fatalf("setup: the ImageViewAnalysis record must be invalid")
	}

	b := NewBundle(f05BundleHeader("03"))

	cd := f05Check(1000)
	cd.AddImageViewDetail(f05Detail())
	cd.AddImageViewData(f05Data())
	cd.AddImageViewAnalysis(bad)
	if err := b.ValidateForwardItems(cd); err == nil {
		t.Fatalf("setup: forward item with an invalid ImageViewAnalysis was accepted")
	}

	rd := f05Return(1000)
	rd.AddImageViewDetail(f05Detail())
	rd.AddImageViewData(f05Data())
	rd.AddImageViewAnalysis(bad)
	if err := b.ValidateReturnItems(rd); err == nil {
		t.Errorf("ValidateReturnItems accepted a return item with an invalid ImageViewAnalysis record")
	}
}

func f05Date() time.Time { return time.Date(2024, 3, 5, 13, 45, 0, 0, time.UTC) }

func f05FileHeader() FileHeader {
	fh := NewFileHeader()
	fh.StandardLevel = "35"
	fh.TestFileIndicator = "T"
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = f05Date()
	fh.FileCreationTime = f05Date()
	fh.ResendIndicator = "N"
	fh.ImmediateDestinationName = "Citadel"
	fh.ImmediateOriginName = "Wells Fargo"
	fh.CountryCode = "US"
	return fh
}

func f05CashLetterHeader(id, collectionType string) *CashLetterHeader {
	clh := NewCashLetterHeader()
	clh.CollectionTypeIndicator = collectionType
	clh.DestinationRoutingNumber = "231380104"
	clh.ECEInstitutionRoutingNumber = "121042882"
	clh.CashLetterBusinessDate = f05Date()
	clh.CashLetterCreationDate = f05Date()
	clh.CashLetterCreationTime = f05Date()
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

func f05BundleHeader(collectionType string) *BundleHeader {
	bh := NewBundleHeader()
	bh.CollectionTypeIndicator = collectionType
	bh.DestinationRoutingNumber = "231380104"
	bh.ECEInstitutionRoutingNumber = "121042882"
	bh.BundleBusinessDate = f05Date()
	bh.BundleCreationDate = f05Date()
	bh.BundleID = "9999"
	bh.BundleSequenceNumber = "1"
	bh.CycleNumber = "01"
	return bh
}

func f05Check(amount int) *CheckDetail {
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

func f05Return(amount int) *ReturnDetail {
	rd := NewReturnDetail()
	rd.PayorBankRoutingNumber = "03130001"
	rd.PayorBankCheckDigit = "2"
	rd.OnUs = "5558881"
	rd.ItemAmount = amount
	rd.ReturnReason = "A"
	rd.AddendumCount = 0
	rd.DocumentationTypeIndicator = "G"
	rd.ForwardBundleDate = f05Date()
	rd.EceInstitutionItemSequenceNumber = ""
	rd.ReturnNotificationIndicator = "2"
	rd.ArchiveTypeIndicator = "B"
	rd.TimesReturned = 0
	return rd
}

// f05ForwardFile builds a file with one forward cash letter holding one bundle with the given checks.
// The mutate callback (optional) can add records to the cash letter before it is built.
func f05ForwardFile(t *testing.T, mutate func(cl *CashLetter, b *Bundle), amounts ...int) *File {
	t.Helper()
	file := NewFile().SetHeader(f05FileHeader())
	b := NewBundle(f05BundleHeader("01"))
	for _, a := range amounts {
		b.AddCheckDetail(f05Check(a))
	}
	cl := NewCashLetter(f05CashLetterHeader("A1", "01"))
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

// f05Lines writes the file as fixed (newline separated) ASCII records.
func f05Lines(t *testing.T, file *File) []string {
	t.Helper()
	var buf bytes.Buffer
	if err := NewWriter(&buf).Write(file); err != nil {
		t.Fatalf("setup: Write: %v", err)
	}
	return strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
}
