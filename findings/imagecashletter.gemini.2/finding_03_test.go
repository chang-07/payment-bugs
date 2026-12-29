package imagecashletter

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestFinding03_ValidateReturnItemsChecksImageViewDataAndAnalysis(t *testing.T) {
	now := time.Date(2024, 5, 10, 14, 30, 0, 0, time.UTC)

	makeValidReturnDetail := func() *ReturnDetail {
		rd := NewReturnDetail()
		rd.PayorBankRoutingNumber = "03130001"
		rd.PayorBankCheckDigit = "2"
		rd.OnUs = "5558881"
		rd.ItemAmount = 100000
		rd.ReturnReason = "A"
		rd.ForwardBundleDate = now
		rd.EceInstitutionItemSequenceNumber = "000000000000001"
		rd.ReturnNotificationIndicator = "2"

		ivd := NewImageViewDetail()
		ivd.ImageIndicator = 1
		ivd.ImageCreatorRoutingNumber = "031300012"
		ivd.ImageCreatorDate = now
		ivd.ImageViewFormatIndicator = "00"
		ivd.ImageViewCompressionAlgorithm = "00"
		ivd.ViewSideIndicator = 0
		ivd.ViewDescriptor = "00"
		rd.AddImageViewDetail(ivd)
		return rd
	}

	t.Run("invalid ImageViewData on return item is rejected", func(t *testing.T) {
		rd := makeValidReturnDetail()
		invalidData := NewImageViewData()
		invalidData.EceInstitutionRoutingNumber = "" // mandatory field missing
		rd.AddImageViewData(invalidData)

		b := NewBundle(mockBundleHeader())
		b.AddReturnDetail(rd)
		require.Error(t, b.ValidateReturnItems(rd))
	})

	t.Run("invalid ImageViewAnalysis on return item is rejected", func(t *testing.T) {
		rd := makeValidReturnDetail()
		invalidAnalysis := NewImageViewAnalysis()
		invalidAnalysis.GlobalImageQuality = 9 // invalid code (only 0, 1, 2 allowed)
		rd.AddImageViewAnalysis(invalidAnalysis)

		b := NewBundle(mockBundleHeader())
		b.AddReturnDetail(rd)
		require.Error(t, b.ValidateReturnItems(rd))
	})
}
