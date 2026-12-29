package imagecashletter

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFinding01_RoutingNumberSummaryParseItemCount(t *testing.T) {
	rns := NewRoutingNumberSummary()
	rns.CashLetterRoutingNumber = "231380104"
	rns.RoutingNumberTotalAmount = 500000
	rns.RoutingNumberItemCount = 123456
	rns.UserField = "SUMMARY"

	encoded := rns.String()
	require.Len(t, encoded, 80)

	parsed := NewRoutingNumberSummary()
	parsed.Parse(encoded)

	require.Equal(t, 123456, parsed.RoutingNumberItemCount)
	require.Equal(t, "123456", parsed.RoutingNumberItemCountField())
}
