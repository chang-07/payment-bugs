package imagecashletter

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Return items must have their ImageViewData and ImageViewAnalysis records validated,
// not only the ImageViewDetail records.
func TestFinding01_ValidateReturnItemsChecksImageViewDataAndAnalysis(t *testing.T) {
	newBundle := func() (*Bundle, *ReturnDetail) {
		b := NewBundle(mockBundleHeader())
		rd := mockReturnDetail()
		rd.AddImageViewDetail(mockImageViewDetail())
		rd.AddImageViewData(mockImageViewData())
		rd.AddImageViewAnalysis(mockImageViewAnalysis())
		b.AddReturnDetail(rd)
		return b, rd
	}

	b, rd := newBundle()
	require.NoError(t, b.ValidateReturnItems(rd))

	// invalid ImageViewData (cycle number must be alphanumeric)
	b, rd = newBundle()
	rd.ImageViewData[0].CycleNumber = "!!"
	require.Error(t, b.ValidateReturnItems(rd))

	// invalid ImageViewAnalysis (flag values must be 0, 1 or 2)
	b, rd = newBundle()
	rd.ImageViewAnalysis[0].GlobalImageQuality = 7
	require.Error(t, b.ValidateReturnItems(rd))
}
