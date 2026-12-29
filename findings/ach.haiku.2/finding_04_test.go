package ach

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Finding 04: Iterator.NextEntry returns the same EntryDetail twice when that
// entry has two or more addenda records. Each entry should be returned once.
func TestFinding04_IteratorReturnsEntryWithTwoAddendaOnce(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("test", "testdata", "bh-ed-ad-bh-ed-ad-ed-ad.ach"))
	require.NoError(t, err)

	var lines []string
	sc := bufio.NewScanner(strings.NewReader(string(raw)))
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	require.NoError(t, sc.Err())

	// Duplicate the first addenda record (after the first entry detail) with
	// addenda sequence number 0002, so the first entry has two addenda.
	var out []string
	inserted := false
	for _, line := range lines {
		out = append(out, line)
		if !inserted && strings.HasPrefix(line, "7") {
			second := []rune(line)
			copy(second[83:87], []rune("0002"))
			out = append(out, string(second))
			inserted = true
		}
	}
	require.True(t, inserted)

	expectedEntries := 0
	for _, line := range out {
		if strings.HasPrefix(line, "6") {
			expectedEntries++
		}
	}

	iter := NewIterator(strings.NewReader(strings.Join(out, "\n") + "\n"))
	seen := make(map[*EntryDetail]bool)
	var returned int
	for {
		_, ed, err := iter.NextEntry()
		require.NoError(t, err)
		if ed == nil {
			break
		}
		returned++
		require.False(t, seen[ed], "entry %s returned more than once", ed.TraceNumber)
		seen[ed] = true
	}
	require.Equal(t, expectedEntries, returned)
}
