package imagecashletter

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// RoutingNumberSummary.Parse reads the 6 digit item count from record[26:31] instead of record[25:31],
// dropping the most significant digit.
func TestFinding03_RoutingNumberSummaryParseItemCount(t *testing.T) {
	rns := NewRoutingNumberSummary()
	rns.CashLetterRoutingNumber = "231380104"
	rns.RoutingNumberTotalAmount = 100000
	rns.RoutingNumberItemCount = 123456
	line := rns.String()
	require.Len(t, line, 80)

	var parsed RoutingNumberSummary
	parsed.Parse(line)
	require.Equal(t, 100000, parsed.RoutingNumberTotalAmount)
	require.Equal(t, 123456, parsed.RoutingNumberItemCount)

	parsed.Parse("8523138010400000000100000234567                                                 ")
	require.Equal(t, 234567, parsed.RoutingNumberItemCount)
}
