package ach

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// The OFAC Screening Indicator fields of an IAT entry (positions 77 and 78) must be read.
func TestFinding06_IATEntryParseOFACIndicators(t *testing.T) {
	ed := mockIATEntryDetail()
	ed.OFACScreeningIndicator = "0"
	ed.SecondaryOFACScreeningIndicator = "1"
	line := ed.String()
	require.Len(t, line, 94)
	require.Equal(t, "0", line[76:77])
	require.Equal(t, "1", line[77:78])

	parsed := NewIATEntryDetail()
	parsed.Parse(line)
	require.Equal(t, "0", strings.TrimSpace(parsed.OFACScreeningIndicator))
	require.Equal(t, "1", strings.TrimSpace(parsed.SecondaryOFACScreeningIndicator))
	require.Equal(t, line, parsed.String())
}
