package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFinding18_CheckRoutingNumberRejectsNonNumericWithSlash(t *testing.T) {
	// CalculateCheckDigit returns -1 for non-digit characters, and int('/') - '0' is also -1,
	// so CheckRoutingNumber must still reject non-numeric routing numbers ending in '/'.
	require.Error(t, CheckRoutingNumber("1234567A/"))
	require.Error(t, CheckRoutingNumber("AAAAAAAA/"))
}
