package imagecashletter

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Finding 13: Bundle.build replaces BundleControl with a new record that does not copy
// the user's UserField, so the value is dropped from the written file.
func TestFinding13_BundleControlUserFieldIsPreserved(t *testing.T) {
	b := mockBundleChecks(t)
	bc := mockBundleControl()
	bc.UserField = "USERDATA"
	b.SetControl(bc)

	cl := NewCashLetter(mockCashLetterHeader())
	cl.AddBundle(b)
	require.NoError(t, cl.Create())
	require.Equal(t, "USERDATA", cl.Bundles[0].GetControl().UserField)
}
