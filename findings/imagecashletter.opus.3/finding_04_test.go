package imagecashletter

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Bundle.ValidateReturnItems iterates ImageViewDetail three times instead of
// validating ImageViewData and ImageViewAnalysis, so invalid image data/analysis
// records on return items are accepted.
func TestFinding04_ValidateReturnItemsChecksImageViewData(t *testing.T) {
	ivData := mockImageViewData()
	ivData.EceInstitutionRoutingNumber = "" // mandatory field
	require.Error(t, ivData.Validate())

	rd := mockReturnDetail()
	rd.AddendumCount = 0
	rd.AddImageViewDetail(mockImageViewDetail())
	rd.AddImageViewData(ivData)
	rd.AddImageViewAnalysis(mockImageViewAnalysis())

	b := NewBundle(mockBundleHeader())
	b.AddReturnDetail(rd)
	require.Error(t, b.ValidateReturnItems(rd))
	require.Error(t, b.build())
}

func TestFinding04_ValidateReturnItemsChecksImageViewAnalysis(t *testing.T) {
	ivAnalysis := mockImageViewAnalysis()
	ivAnalysis.GlobalImageQuality = 7 // not a valid value
	require.Error(t, ivAnalysis.Validate())

	rd := mockReturnDetail()
	rd.AddendumCount = 0
	rd.AddImageViewDetail(mockImageViewDetail())
	rd.AddImageViewData(mockImageViewData())
	rd.AddImageViewAnalysis(ivAnalysis)

	b := NewBundle(mockBundleHeader())
	b.AddReturnDetail(rd)
	require.Error(t, b.ValidateReturnItems(rd))
}
