package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Finding 09: Addenda99.SetContestedAddendaInformation strips the "R" prefix from
// returnReasonCode but fails to strip it from dishonoredReturnReasonCode, truncating
// codes like "R68" to "R6" instead of "68".
func TestFinding09_SetContestedAddendaInformationDishonoredReasonCode(t *testing.T) {
	a := NewAddenda99()
	a.ReturnCode = "R73"
	a.OriginalTrace = "121042880000001"
	a.DateOfDeath = "260105"
	a.OriginalDFI = "23138010"
	a.TraceNumber = "231380100000009"
	a.SetContestedAddendaInformation(
		"015",
		"231380100000002",
		"016",
		"R01",
		"121042880000003",
		"017",
		"R68",
	)

	contested := NewAddenda99Contested()
	contested.Parse(a.String())

	require.Equal(t, "01", contested.ReturnReasonCode)
	require.Equal(t, "68", contested.DishonoredReturnReasonCode)
}
