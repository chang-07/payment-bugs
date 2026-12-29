package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// IAT return Addenda99 records carry a 10 digit Original Forward Entry
// Payment Amount followed by 34 characters of addenda information.
func TestFinding02_IATAddendaInformationField(t *testing.T) {
	a := NewAddenda99()
	a.IATPaymentAmount("0000012345")
	a.IATAddendaInformation("HELLO WORLD")

	require.Equal(t, 12345, a.IATPaymentAmountField())

	info := a.IATAddendaInformationField()
	require.Len(t, info, 34)
	require.Equal(t, "HELLO WORLD", info[:11])
	require.NotContains(t, info, "5", "payment amount digits must not leak into the addenda information")
}
