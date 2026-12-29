package imagecashletter

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// RoutingNumberItemCount occupies positions 26-31 (6 digits); parsing must read all 6 digits.
func TestFinding04_RoutingNumberSummaryParseItemCount(t *testing.T) {
	rns := NewRoutingNumberSummary()
	rns.CashLetterRoutingNumber = "231380104"
	rns.RoutingNumberTotalAmount = 12345678
	rns.RoutingNumberItemCount = 123456
	line := rns.String()
	require.Len(t, line, 80)

	parsed := NewRoutingNumberSummary()
	parsed.Parse(line)
	require.Equal(t, 12345678, parsed.RoutingNumberTotalAmount)
	require.Equal(t, 123456, parsed.RoutingNumberItemCount)
}
