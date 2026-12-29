package imagecashletter

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// ValidateReturnItems iterates ImageViewDetail three times instead of ImageViewDetail,
// ImageViewData and ImageViewAnalysis, so invalid data/analysis records on a return are accepted.
func TestFinding02_ValidateReturnItemsValidatesImageViewData(t *testing.T) {
	rd := mockReturnDetail()
	rd.AddendumCount = 0
	rd.AddImageViewDetail(mockImageViewDetail())
	badData := mockImageViewData()
	badData.EceInstitutionRoutingNumber = "" // mandatory field missing
	require.Error(t, badData.Validate())
	rd.AddImageViewData(badData)

	b := NewBundle(mockBundleHeader())
	b.AddReturnDetail(rd)

	require.Error(t, b.ValidateReturnItems(rd))
	require.Error(t, b.build())
}

func TestFinding02_ValidateReturnItemsValidatesImageViewAnalysis(t *testing.T) {
	rd := mockReturnDetail()
	rd.AddendumCount = 0
	rd.AddImageViewDetail(mockImageViewDetail())
	badAnalysis := mockImageViewAnalysis()
	badAnalysis.GlobalImageQuality = 5 // only 0,1,2 are defined
	require.Error(t, badAnalysis.Validate())
	rd.AddImageViewAnalysis(badAnalysis)

	b := NewBundle(mockBundleHeader())
	b.AddReturnDetail(rd)

	require.Error(t, b.ValidateReturnItems(rd))
	require.Error(t, b.build())
}
