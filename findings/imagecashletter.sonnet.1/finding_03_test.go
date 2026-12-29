package imagecashletter

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// RoutingNumberSummary.Parse must read the whole 6 digit item count (positions 26-31).
func TestFinding03_RoutingNumberSummaryParseItemCount(t *testing.T) {
	rns := NewRoutingNumberSummary()
	rns.CashLetterRoutingNumber = "231380104"
	rns.RoutingNumberTotalAmount = 100000
	rns.RoutingNumberItemCount = 123456
	line := rns.String()
	require.Len(t, line, 80)

	var parsed RoutingNumberSummary
	parsed.Parse(line)
	require.Equal(t, 123456, parsed.RoutingNumberItemCount)
	require.Equal(t, 100000, parsed.RoutingNumberTotalAmount)
}
