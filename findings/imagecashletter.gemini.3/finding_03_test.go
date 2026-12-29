package imagecashletter

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFinding03_ValidateReturnItemsValidatesImageDataAndAnalysis(t *testing.T) {
	t.Run("invalid ImageViewData on ReturnDetail must fail validation", func(t *testing.T) {
		rd := mockReturnDetail()
		rd.AddendumCount = 0
		rd.AddImageViewDetail(mockImageViewDetail())

		badIVData := mockImageViewData()
		badIVData.EceInstitutionRoutingNumber = "000000000"
		rd.AddImageViewData(badIVData)
		rd.AddImageViewAnalysis(mockImageViewAnalysis())

		b := NewBundle(mockBundleHeader())
		b.AddReturnDetail(rd)

		require.Error(t, b.ValidateReturnItems(rd))
	})

	t.Run("invalid ImageViewAnalysis on ReturnDetail must fail validation", func(t *testing.T) {
		rd := mockReturnDetail()
		rd.AddendumCount = 0
		rd.AddImageViewDetail(mockImageViewDetail())
		rd.AddImageViewData(mockImageViewData())

		badIVAnalysis := mockImageViewAnalysis()
		badIVAnalysis.GlobalImageQuality = 9
		rd.AddImageViewAnalysis(badIVAnalysis)

		b := NewBundle(mockBundleHeader())
		b.AddReturnDetail(rd)

		require.Error(t, b.ValidateReturnItems(rd))
	})
}
