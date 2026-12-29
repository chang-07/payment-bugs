package ach

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

// Iterator.NextEntry returns each EntryDetail record once. When an entry has more than one
// Addenda05 record, the iterator returns the same entry again after each addenda line
// after the first, so consumers would process that entry (and its amount) more than once.
func TestFinding08IteratorReturnsEachEntryOnce(t *testing.T) {
	bs, err := os.ReadFile("test/testdata/two-micro-deposits.ach")
	if err != nil {
		t.Fatal(err)
	}

	// Duplicate the first addenda record so that its entry has two addenda records.
	var lines []string
	duplicated := false
	for _, l := range strings.Split(string(bs), "\n") {
		lines = append(lines, l)
		if !duplicated && strings.HasPrefix(l, "705") {
			lines = append(lines, l)
			duplicated = true
		}
	}
	if !duplicated {
		t.Fatal("fixture has no addenda record to duplicate")
	}
	text := strings.Join(lines, "\n")

	iter := NewIterator(bytes.NewReader([]byte(text)))
	iter.SetValidation(&ValidateOpts{SkipAll: true})

	seen := map[*EntryDetail]int{}
	total := 0
	for {
		bh, ed, err := iter.NextEntry()
		if err != nil {
			t.Fatalf("NextEntry: %v", err)
		}
		if bh == nil && ed == nil {
			break
		}
		total++
		seen[ed]++
	}

	// two-micro-deposits.ach has 6 entries; duplicating an addenda record must not add entries.
	if total != 6 {
		t.Fatalf("NextEntry returned %d entries, want 6", total)
	}
	for ed, n := range seen {
		if n != 1 {
			t.Fatalf("entry %s returned %d times, want 1", ed.TraceNumber, n)
		}
	}
}
