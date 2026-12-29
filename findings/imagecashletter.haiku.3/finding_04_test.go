package imagecashletter

import "testing"

// ValidateReturnItems must validate ImageViewData and ImageViewAnalysis of a
// return item, not only ImageViewDetail.
func TestFinding04ValidateReturnItemsChecksImageViewDataAndAnalysis(t *testing.T) {
	t.Run("ImageViewData", func(t *testing.T) {
		ivData := mockImageViewData()
		ivData.EceInstitutionRoutingNumber = ""
		if ivData.Validate() == nil {
			t.Fatalf("precondition: ImageViewData with empty EceInstitutionRoutingNumber must fail Validate")
		}
		rd := mockReturnDetail()
		rd.AddImageViewData(ivData)
		b := NewBundle(mockBundleHeader())
		if err := b.ValidateReturnItems(rd); err == nil {
			t.Errorf("ValidateReturnItems accepted an invalid return ImageViewData record")
		}
	})
	t.Run("ImageViewAnalysis", func(t *testing.T) {
		ivAnalysis := ImageViewAnalysis{}
		if ivAnalysis.Validate() == nil {
			t.Fatalf("precondition: empty ImageViewAnalysis must fail Validate")
		}
		rd := mockReturnDetail()
		rd.AddImageViewAnalysis(ivAnalysis)
		b := NewBundle(mockBundleHeader())
		if err := b.ValidateReturnItems(rd); err == nil {
			t.Errorf("ValidateReturnItems accepted an invalid return ImageViewAnalysis record")
		}
	})
}
