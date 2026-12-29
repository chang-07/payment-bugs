package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Contested Dishonored Return addenda information (positions 36-79):
//
//	original settlement date (3), return trace number (15), return settlement date (3),
//	return reason code (2), dishonored return trace number (15),
//	dishonored return settlement date (3), dishonored return reason code (2), reserved (1)
//
// Both 2-character reason code fields drop the leading "R".
func TestFinding10_SetContestedAddendaInformationTrimsDishonoredReasonCode(t *testing.T) {
	a := NewAddenda99()
	a.SetContestedAddendaInformation(
		"070",             // original settlement date
		"121145300025120", // return trace number
		"117",             // return settlement date
		"R05",             // return reason code
		"091000010000301", // dishonored return trace number
		"119",             // dishonored return settlement date
		"R69",             // dishonored return reason code
	)

	info := a.AddendaInformationField()
	require.Len(t, info, 44)
	require.Equal(t, "070", info[0:3])
	require.Equal(t, "121145300025120", info[3:18])
	require.Equal(t, "117", info[18:21])
	require.Equal(t, "05", info[21:23])
	require.Equal(t, "091000010000301", info[23:38])
	require.Equal(t, "119", info[38:41])
	require.Equal(t, "69", info[41:43])
	require.Equal(t, " ", info[43:44])
}
