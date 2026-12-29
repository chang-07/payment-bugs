package imagecashletter

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// RoutingNumberSummary.Parse reads the Routing Number Item Count from positions 27-31
// instead of 26-31, dropping the leading digit of the 6-digit count.
func TestFinding02_RoutingNumberSummaryItemCountParse(t *testing.T) {
	line := "85" + "231380104" + "00000000100000" + "123456" + strings.Repeat(" ", 24) + strings.Repeat(" ", 25)
	require.Len(t, line, 80)

	rns := NewRoutingNumberSummary()
	rns.Parse(line)
	require.Equal(t, "231380104", rns.CashLetterRoutingNumber)
	require.Equal(t, 100000, rns.RoutingNumberTotalAmount)
	require.Equal(t, 123456, rns.RoutingNumberItemCount)
	require.Equal(t, line, rns.String())
}
