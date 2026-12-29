package imagecashletter

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Bundle.ValidateReturnItems validates the ImageViewDetail records three times and never
// validates the ImageViewData / ImageViewAnalysis records attached to a return, so invalid
// image data on returns is silently accepted (forward items are checked properly).
func TestFinding04_ReturnImageViewDataValidated(t *testing.T) {
	ivData := mockImageViewData()
	ivData.EceInstitutionRoutingNumber = "" // mandatory field
	require.Error(t, ivData.Validate())

	rd := mockReturnDetail()
	rd.AddendumCount = 0
	rd.AddImageViewDetail(mockImageViewDetail())
	rd.AddImageViewData(ivData)
	rd.AddImageViewAnalysis(mockImageViewAnalysis())

	b := NewBundle(mockBundleHeader())
	require.Error(t, b.ValidateReturnItems(rd))

	b.AddReturnDetail(rd)
	require.Error(t, b.build())
}

func TestFinding04_ReturnImageViewAnalysisValidated(t *testing.T) {
	ivAnalysis := mockImageViewAnalysis()
	ivAnalysis.GlobalImageQuality = 7
	require.Error(t, ivAnalysis.Validate())

	rd := mockReturnDetail()
	rd.AddendumCount = 0
	rd.AddImageViewDetail(mockImageViewDetail())
	rd.AddImageViewData(mockImageViewData())
	rd.AddImageViewAnalysis(ivAnalysis)

	b := NewBundle(mockBundleHeader())
	require.Error(t, b.ValidateReturnItems(rd))
}
