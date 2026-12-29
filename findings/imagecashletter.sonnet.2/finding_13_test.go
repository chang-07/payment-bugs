package imagecashletter

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// BundleControl.UserField is a caller supplied field; building the bundle must not discard it.
func TestFinding13_BundleBuildKeepsControlUserField(t *testing.T) {
	b := NewBundle(mockBundleHeader())
	b.AddCheckDetail(mockCheckDetail())
	b.GetControl().UserField = "USERDATA"
	require.NoError(t, b.build())

	require.Equal(t, "USERDATA", b.GetControl().UserField)
}
