package imagecashletter

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Finding 03: Bundle.ValidateReturnItems loops over rd.ImageViewDetail three times,
// so ImageViewData and ImageViewAnalysis records of a return are never validated.
func TestFinding03_ReturnImageViewDataAndAnalysisAreValidated(t *testing.T) {
	t.Run("invalid ImageViewData", func(t *testing.T) {
		b := NewBundle(mockBundleHeader())
		rd := mockReturnDetail()
		rd.AddendumCount = 0
		ivData := mockImageViewData()
		ivData.EceInstitutionRoutingNumber = ""
		require.Error(t, ivData.Validate(), "precondition: record must be invalid")
		rd.AddImageViewData(ivData)

		require.Error(t, b.ValidateReturnItems(rd))
	})

	t.Run("invalid ImageViewAnalysis", func(t *testing.T) {
		b := NewBundle(mockBundleHeader())
		rd := mockReturnDetail()
		rd.AddendumCount = 0
		ivAnalysis := mockImageViewAnalysis()
		ivAnalysis.GlobalImageQuality = 9
		require.Error(t, ivAnalysis.Validate(), "precondition: record must be invalid")
		rd.AddImageViewAnalysis(ivAnalysis)

		require.Error(t, b.ValidateReturnItems(rd))
	})
}
