package ach

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFinding03_IATAddendaInformationFieldOffByOne(t *testing.T) {
	a99 := NewAddenda99()
	a99.IATPaymentAmount("12345")
	a99.IATAddendaInformation("Authorization Revoked")

	require.Equal(t, 12345, a99.IATPaymentAmountField())
	got := a99.IATAddendaInformationField()
	require.Len(t, got, 34)
	require.Equal(t, "Authorization Revoked", strings.TrimSpace(got))
}
