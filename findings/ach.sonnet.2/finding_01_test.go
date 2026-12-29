package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// IATAddendaInformationField must return the 34 characters that follow the 10 character
// payment amount that IATPaymentAmount wrote into AddendaInformation.
func TestFinding01_Addenda99IATAddendaInformationOffset(t *testing.T) {
	a := NewAddenda99()
	a.IATPaymentAmount("12345")
	a.IATAddendaInformation("ABCDEFGHIJKLMNOPQRSTUVWXYZ01234567")

	require.Equal(t, 12345, a.IATPaymentAmountField())
	require.Equal(t, "ABCDEFGHIJKLMNOPQRSTUVWXYZ01234567", a.IATAddendaInformationField())
}
