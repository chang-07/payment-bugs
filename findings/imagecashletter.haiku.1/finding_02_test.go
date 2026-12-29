package imagecashletter

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Finding 02: RoutingNumberSummary.Parse reads the 6-digit item count from [26:31]
// (5 characters) instead of [25:31], so the count loses its leading digit.
func TestFinding02_RoutingNumberSummaryItemCountIsParsedInFull(t *testing.T) {
	rns := mockRoutingNumberSummary()
	rns.RoutingNumberItemCount = 123456
	line := rns.String()

	parsed := NewRoutingNumberSummary()
	parsed.Parse(line)
	require.Equal(t, "231380104", parsed.CashLetterRoutingNumber)
	require.Equal(t, 100000, parsed.RoutingNumberTotalAmount)
	require.Equal(t, 123456, parsed.RoutingNumberItemCount)
}
