package imagecashletter

import (
	"testing"
)

// Finding 05: Bundle.ValidateReturnItems validates rd.ImageViewDetail three
// times instead of validating rd.ImageViewData and rd.ImageViewAnalysis, so
// invalid image view data / analysis records attached to return items are
// never rejected (the same records attached to check items are rejected).
func TestFinding05ReturnImageViewDataValidated(t *testing.T) {
	badData := NewImageViewData() // missing mandatory ECE routing number and bundle business date
	if badData.Validate() == nil {
		t.Fatal("test setup: expected invalid ImageViewData")
	}

	rd := mockReturnDetail()
	rd.AddendumCount = 0
	rd.AddImageViewDetail(mockImageViewDetail())
	rd.AddImageViewData(badData)

	b := NewBundle(mockBundleHeader())
	b.AddReturnDetail(rd)
	if err := b.ValidateReturnItems(rd); err == nil {
		t.Error("ValidateReturnItems accepted a return with an invalid ImageViewData record")
	}

	clh := mockCashLetterHeader()
	clh.CollectionTypeIndicator = "03"
	clh.ReturnsIndicator = "R"
	cl := NewCashLetter(clh)
	cl.AddBundle(b)
	if err := cl.Create(); err == nil {
		t.Error("CashLetter.Create accepted a return with an invalid ImageViewData record")
	}
}

func TestFinding05ReturnImageViewAnalysisValidated(t *testing.T) {
	badAnalysis := mockImageViewAnalysis()
	badAnalysis.GlobalImageQuality = 7 // only blank, 0, 1, 2 are valid
	if badAnalysis.Validate() == nil {
		t.Fatal("test setup: expected invalid ImageViewAnalysis")
	}

	rd := mockReturnDetail()
	rd.AddendumCount = 0
	rd.AddImageViewDetail(mockImageViewDetail())
	rd.AddImageViewAnalysis(badAnalysis)

	b := NewBundle(mockBundleHeader())
	if err := b.ValidateReturnItems(rd); err == nil {
		t.Error("ValidateReturnItems accepted a return with an invalid ImageViewAnalysis record")
	}
}
