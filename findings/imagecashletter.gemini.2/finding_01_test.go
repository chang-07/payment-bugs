package imagecashletter

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFinding01_RoutingNumberSummaryParseItemCount(t *testing.T) {
	orig := NewRoutingNumberSummary()
	orig.CashLetterRoutingNumber = "231380104"
	orig.RoutingNumberTotalAmount = 100000
	orig.RoutingNumberItemCount = 123456
	orig.UserField = "SUMMARY"
	require.NoError(t, orig.Validate())

	line := orig.String()
	require.Len(t, line, 80)

	parsed := NewRoutingNumberSummary()
	parsed.Parse(line)
	require.NoError(t, parsed.Validate())

	require.Equal(t, 123456, parsed.RoutingNumberItemCount)
}
