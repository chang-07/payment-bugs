package imagecashletter

import (
	"testing"
	"time"
)

// Bundle.ValidateReturnItems loops three times over rd.ImageViewDetail. The
// ImageViewData and ImageViewAnalysis records of a return item are never validated
// (ValidateForwardItems does validate them for a forward item), so a bundle with an
// invalid image record on a return is built and written without an error.
func TestFinding04_ValidateReturnItemsImageViewData(t *testing.T) {
	bad := f04ImageViewData()
	bad.EceInstitutionRoutingNumber = "" // mandatory field
	if bad.Validate() == nil {
		t.Fatal("setup: the ImageViewData record must be invalid on its own")
	}

	rd := f04Return()
	rd.AddImageViewDetail(f04ImageViewDetail())
	rd.AddImageViewData(bad)
	rd.AddImageViewAnalysis(f04ImageViewAnalysis())

	bundle := NewBundle(f04BundleHeader())
	bundle.AddReturnDetail(rd)

	if err := bundle.ValidateReturnItems(rd); err == nil {
		t.Error("ValidateReturnItems accepted a return item with an invalid ImageViewData record")
	}
}

func TestFinding04_ValidateReturnItemsImageViewAnalysis(t *testing.T) {
	bad := f04ImageViewAnalysis()
	bad.GlobalImageQuality = 9 // only 0, 1 and 2 are defined
	if bad.Validate() == nil {
		t.Fatal("setup: the ImageViewAnalysis record must be invalid on its own")
	}

	rd := f04Return()
	rd.AddImageViewDetail(f04ImageViewDetail())
	rd.AddImageViewData(f04ImageViewData())
	rd.AddImageViewAnalysis(bad)

	bundle := NewBundle(f04BundleHeader())
	bundle.AddReturnDetail(rd)

	if err := bundle.ValidateReturnItems(rd); err == nil {
		t.Error("ValidateReturnItems accepted a return item with an invalid ImageViewAnalysis record")
	}
}

var f04Date = time.Date(2024, time.March, 5, 15, 23, 0, 0, time.UTC)

func f04BundleHeader() *BundleHeader {
	bh := NewBundleHeader()
	bh.CollectionTypeIndicator = "03"
	bh.DestinationRoutingNumber = "231380104"
	bh.ECEInstitutionRoutingNumber = "121042882"
	bh.BundleBusinessDate = f04Date
	bh.BundleCreationDate = f04Date
	bh.BundleID = "9999"
	bh.BundleSequenceNumber = "1"
	bh.CycleNumber = "01"
	return bh
}

func f04Return() *ReturnDetail {
	rd := NewReturnDetail()
	rd.PayorBankRoutingNumber = "03130001"
	rd.PayorBankCheckDigit = "2"
	rd.OnUs = "5558881"
	rd.ItemAmount = 100000
	rd.ReturnReason = "A"
	rd.AddendumCount = 0
	rd.DocumentationTypeIndicator = "G"
	rd.ForwardBundleDate = f04Date
	rd.EceInstitutionItemSequenceNumber = "1"
	rd.ReturnNotificationIndicator = "2"
	rd.ArchiveTypeIndicator = "B"
	return rd
}

func f04ImageViewDetail() ImageViewDetail {
	ivDetail := NewImageViewDetail()
	ivDetail.ImageIndicator = 1
	ivDetail.ImageCreatorRoutingNumber = "031300012"
	ivDetail.ImageCreatorDate = f04Date
	ivDetail.ImageViewFormatIndicator = "00"
	ivDetail.ImageViewCompressionAlgorithm = "00"
	ivDetail.ImageViewDataSize = "0000000"
	ivDetail.ViewDescriptor = "00"
	ivDetail.DigitalSignatureMethod = "00"
	ivDetail.OverrideIndicator = "0"
	return ivDetail
}

func f04ImageViewData() ImageViewData {
	ivData := NewImageViewData()
	ivData.EceInstitutionRoutingNumber = "121042882"
	ivData.BundleBusinessDate = f04Date
	ivData.CycleNumber = "1"
	ivData.EceInstitutionItemSequenceNumber = "1"
	ivData.LengthImageReferenceKey = "0000"
	ivData.LengthDigitalSignature = "00000"
	ivData.LengthImageData = "0000004"
	ivData.ImageData = []byte("II*!")
	return ivData
}

func f04ImageViewAnalysis() ImageViewAnalysis {
	ivAnalysis := NewImageViewAnalysis()
	ivAnalysis.GlobalImageQuality = 2
	ivAnalysis.GlobalImageUsability = 2
	return ivAnalysis
}
