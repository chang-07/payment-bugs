package imagecashletter

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// RoutingNumberSummary.Parse reads the item count (positions 26-31, six
// digits) from record[26:31], dropping the most significant digit.
func TestFinding02_RoutingNumberSummaryItemCountPosition(t *testing.T) {
	line := "8523138010400000000100000123456                                                 "
	var rns RoutingNumberSummary
	rns.Parse(line)
	require.Equal(t, 100000, rns.RoutingNumberTotalAmount)
	require.Equal(t, 123456, rns.RoutingNumberItemCount)
}

func TestFinding02_RoutingNumberSummaryRoundTrip(t *testing.T) {
	in := NewRoutingNumberSummary()
	in.CashLetterRoutingNumber = "231380104"
	in.RoutingNumberTotalAmount = 42
	in.RoutingNumberItemCount = 200001
	var out RoutingNumberSummary
	out.Parse(in.String())
	require.Equal(t, 200001, out.RoutingNumberItemCount)
}
