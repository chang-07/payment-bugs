package imagecashletter

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFinding03_BundleValidateReturnItemsValidatesImageDataAndAnalysis(t *testing.T) {
	t.Run("invalid ImageViewData on ReturnDetail", func(t *testing.T) {
		rd := mockReturnDetail()
		rd.AddendumCount = 0
		rd.AddImageViewDetail(mockImageViewDetail())

		badData := mockImageViewData()
		badData.EceInstitutionRoutingNumber = "000000000"
		rd.AddImageViewData(badData)

		bundle := NewBundle(mockBundleHeader())
		bundle.AddReturnDetail(rd)

		require.Error(t, bundle.ValidateReturnItems(rd))
	})

	t.Run("invalid ImageViewAnalysis on ReturnDetail", func(t *testing.T) {
		rd := mockReturnDetail()
		rd.AddendumCount = 0
		rd.AddImageViewDetail(mockImageViewDetail())
		rd.AddImageViewData(mockImageViewData())

		badAnalysis := mockImageViewAnalysis()
		badAnalysis.GlobalImageQuality = 9
		rd.AddImageViewAnalysis(badAnalysis)

		bundle := NewBundle(mockBundleHeader())
		bundle.AddReturnDetail(rd)

		require.Error(t, bundle.ValidateReturnItems(rd))
	})
}
