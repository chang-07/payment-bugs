package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Finding 08: Addenda99.IATAddendaInformationField slices AddendaInformation[9:44]
// instead of [10:44], prepending the last digit of IATPaymentAmount and dropping the
// 34th character of the IAT addenda information.
func TestFinding08_Addenda99IATAddendaInformationFieldOffByOne(t *testing.T) {
	a := NewAddenda99()
	a.IATPaymentAmount("12345")
	info := "RETURN INFORMATION FOR IAT ENTRY!!" // 34 characters
	require.Len(t, info, 34)
	a.IATAddendaInformation(info)

	require.Equal(t, 12345, a.IATPaymentAmountField())
	require.Equal(t, info, a.IATAddendaInformationField())
}
