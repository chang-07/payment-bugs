package ach

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Finding 02: Addenda99.IATAddendaInformationField reads one character too early.
// IATPaymentAmount stores characters 1-10 and IATAddendaInformation appends
// starting at character 11, so the getter must start at index 10, not 9.
func TestFinding02_IATAddendaInformationFieldRoundTrip(t *testing.T) {
	addenda := NewAddenda99()
	addenda.IATPaymentAmount("0000100000")
	addenda.IATAddendaInformation("Authorization Revoked")

	require.Equal(t, 100000, addenda.IATPaymentAmountField())
	require.Equal(t, "Authorization Revoked"+strings.Repeat(" ", 34-len("Authorization Revoked")), addenda.IATAddendaInformationField())
}
