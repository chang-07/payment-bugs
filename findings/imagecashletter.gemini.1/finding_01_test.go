package imagecashletter

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFinding01_RoutingNumberSummaryParseItemCount(t *testing.T) {
	want := NewRoutingNumberSummary()
	want.CashLetterRoutingNumber = "231380104"
	want.RoutingNumberTotalAmount = 100000
	want.RoutingNumberItemCount = 123456
	want.UserField = "SUMMARY"

	line := want.String()
	require.Len(t, line, 80)

	got := NewRoutingNumberSummary()
	got.Parse(line)

	require.Equal(t, want.RoutingNumberItemCount, got.RoutingNumberItemCount)
	require.Equal(t, line, got.String())
}
