package imagecashletter

import (
	"testing"
	"time"
)

// Finding 03: Bundle.ValidateReturnItems iterates rd.ImageViewDetail for the
// ImageViewData and ImageViewAnalysis checks, so invalid ImageViewData and
// ImageViewAnalysis records are never validated.
func TestFinding03ValidateReturnItemsChecksImageViewDataAndAnalysis(t *testing.T) {
	ivDetail := NewImageViewDetail()
	ivDetail.ImageIndicator = 1
	ivDetail.ImageCreatorRoutingNumber = "121042882"
	ivDetail.ViewDescriptor = "00"
	ivDetail.ImageCreatorDate = time.Date(2018, 10, 3, 0, 0, 0, 0, time.UTC)
	if err := ivDetail.Validate(); err != nil {
		t.Fatalf("precondition: valid ImageViewDetail failed Validate: %v", err)
	}

	t.Run("invalid ImageViewData", func(t *testing.T) {
		iv := NewImageViewData()
		if err := iv.Validate(); err == nil {
			t.Fatal("precondition: empty ImageViewData should fail Validate")
		}
		rd := NewReturnDetail()
		rd.AddImageViewDetail(ivDetail)
		rd.AddImageViewData(iv)

		b := NewBundle(NewBundleHeader())
		if err := b.ValidateReturnItems(rd); err == nil {
			t.Error("ValidateReturnItems accepted invalid ImageViewData")
		}
	})

	t.Run("invalid ImageViewAnalysis", func(t *testing.T) {
		ia := NewImageViewAnalysis()
		ia.UserField = "bad\x01value"
		if err := ia.Validate(); err == nil {
			t.Fatal("precondition: ImageViewAnalysis with invalid UserField should fail Validate")
		}
		rd := NewReturnDetail()
		rd.AddImageViewDetail(ivDetail)
		rd.AddImageViewAnalysis(ia)

		b := NewBundle(NewBundleHeader())
		if err := b.ValidateReturnItems(rd); err == nil {
			t.Error("ValidateReturnItems accepted invalid ImageViewAnalysis")
		}
	})
}
