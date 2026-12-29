package imagecashletter

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// ValidateReturnItems must validate ImageViewData and ImageViewAnalysis records of a return,
// not just re-validate the ImageViewDetail records.
func TestFinding01_ValidateReturnItemsChecksImageViewData(t *testing.T) {
	rd := mockReturnDetail()
	rd.AddImageViewDetail(mockImageViewDetail())
	bad := mockImageViewData()
	bad.EceInstitutionRoutingNumber = "" // mandatory field missing
	rd.AddImageViewData(bad)

	b := &Bundle{}
	require.Error(t, b.ValidateReturnItems(rd))
}

func TestFinding01_ValidateReturnItemsChecksImageViewAnalysis(t *testing.T) {
	rd := mockReturnDetail()
	rd.AddImageViewDetail(mockImageViewDetail())
	bad := mockImageViewAnalysis()
	bad.GlobalImageQuality = 7 // only 0, 1, 2 are valid
	rd.AddImageViewAnalysis(bad)

	b := &Bundle{}
	require.Error(t, b.ValidateReturnItems(rd))
}
