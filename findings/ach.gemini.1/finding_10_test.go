package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Finding 10: IATEntryDetail.Parse discards positions 77 and 78 and hardcodes
// OFACScreeningIndicator and SecondaryOFACScreeningIndicator to spaces, losing
// OFAC sanctions screening data when reading IAT files.
func TestFinding10_IATEntryDetailParsePreservesOFACIndicators(t *testing.T) {
	orig := mockIATEntryDetail()
	orig.OFACScreeningIndicator = "1"
	orig.SecondaryOFACScreeningIndicator = "0"

	line := orig.String()
	require.Len(t, line, 94)

	parsed := NewIATEntryDetail()
	parsed.Parse(line)

	require.Equal(t, "1", parsed.OFACScreeningIndicator)
	require.Equal(t, "0", parsed.SecondaryOFACScreeningIndicator)
	require.Equal(t, line, parsed.String())
}
