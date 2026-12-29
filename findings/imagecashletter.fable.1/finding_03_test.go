package imagecashletter

import (
	"testing"
	"time"
)

func f03Return() *ReturnDetail {
	rd := NewReturnDetail()
	rd.PayorBankRoutingNumber = "03130001"
	rd.PayorBankCheckDigit = "2"
	rd.OnUs = "5558881"
	rd.ItemAmount = 100000
	rd.ReturnReason = "A"
	rd.AddendumCount = 0
	rd.DocumentationTypeIndicator = "G"
	rd.ForwardBundleDate = time.Date(2024, 5, 6, 0, 0, 0, 0, time.UTC)
	rd.EceInstitutionItemSequenceNumber = "1"
	rd.ReturnNotificationIndicator = "2"
	rd.ArchiveTypeIndicator = "B"
	return rd
}

func f03ImageViewDetail() ImageViewDetail {
	ivDetail := NewImageViewDetail()
	ivDetail.ImageIndicator = 1
	ivDetail.ImageCreatorRoutingNumber = "031300012"
	ivDetail.ImageCreatorDate = time.Date(2024, 5, 6, 0, 0, 0, 0, time.UTC)
	ivDetail.ImageViewFormatIndicator = "00"
	ivDetail.ImageViewCompressionAlgorithm = "00"
	ivDetail.ImageViewDataSize = "0000000"
	ivDetail.ViewSideIndicator = 0
	ivDetail.ViewDescriptor = "00"
	return ivDetail
}

func f03ImageViewData() ImageViewData {
	ivData := NewImageViewData()
	ivData.EceInstitutionRoutingNumber = "121042882"
	ivData.BundleBusinessDate = time.Date(2024, 5, 6, 0, 0, 0, 0, time.UTC)
	ivData.CycleNumber = "1"
	ivData.EceInstitutionItemSequenceNumber = "1"
	ivData.LengthImageReferenceKey = "0000"
	ivData.LengthDigitalSignature = "00000"
	ivData.LengthImageData = "0000004"
	ivData.ImageData = []byte{0x49, 0x49, 0x2a, 0x00}
	return ivData
}

// ValidateReturnItems must validate the ImageViewData of a return item,
// exactly like ValidateForwardItems does for a check item.
func TestFinding03_ValidateReturnItemsChecksImageViewData(t *testing.T) {
	// sanity: the fixtures are valid on their own
	good := f03Return()
	good.AddImageViewDetail(f03ImageViewDetail())
	good.AddImageViewData(f03ImageViewData())
	good.AddImageViewAnalysis(NewImageViewAnalysis())
	b := &Bundle{}
	if err := b.ValidateReturnItems(good); err != nil {
		t.Fatalf("valid return item was rejected: %v", err)
	}

	badData := f03ImageViewData()
	badData.EceInstitutionRoutingNumber = "" // mandatory field
	if err := badData.Validate(); err == nil {
		t.Fatal("fixture error: ImageViewData without routing number should be invalid")
	}

	rd := f03Return()
	rd.AddImageViewDetail(f03ImageViewDetail())
	rd.AddImageViewData(badData)
	rd.AddImageViewAnalysis(NewImageViewAnalysis())

	if err := b.ValidateReturnItems(rd); err == nil {
		t.Fatal("ValidateReturnItems accepted a return with an invalid ImageViewData record")
	}
}

// ValidateReturnItems must validate the ImageViewAnalysis of a return item.
func TestFinding03_ValidateReturnItemsChecksImageViewAnalysis(t *testing.T) {
	badAnalysis := NewImageViewAnalysis()
	badAnalysis.GlobalImageQuality = 7 // only 0, 1 and 2 are defined
	if err := badAnalysis.Validate(); err == nil {
		t.Fatal("fixture error: ImageViewAnalysis with quality 7 should be invalid")
	}

	rd := f03Return()
	rd.AddImageViewDetail(f03ImageViewDetail())
	rd.AddImageViewData(f03ImageViewData())
	rd.AddImageViewAnalysis(badAnalysis)

	b := &Bundle{}
	if err := b.ValidateReturnItems(rd); err == nil {
		t.Fatal("ValidateReturnItems accepted a return with an invalid ImageViewAnalysis record")
	}
}
