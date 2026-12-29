package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// An Addenda98 (NOC) record is always 94 characters. Parsing a record and
// writing it back must not change its length or content.
func TestFinding06_Addenda98StringLength(t *testing.T) {
	line := "798C01091000010000001      12104288123456789                    ABCDEF         091000010000001"
	require.Len(t, line, 94)

	addenda98 := NewAddenda98()
	addenda98.Parse(line)

	out := addenda98.String()
	require.Len(t, out, RecordLength)
	require.Equal(t, line, out)
}
