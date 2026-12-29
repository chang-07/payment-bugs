package ach

import (
	"path/filepath"
	"testing"
)

// Batches with different effective entry dates settle on different days. Merging must not
// move the payments of one IAT batch into an IAT batch with another effective entry date.
func TestFinding14_MergeKeepsIATEffectiveEntryDates(t *testing.T) {
	first, err := ReadFile(filepath.Join("test", "testdata", "iat-debit.ach"))
	if err != nil {
		t.Fatal(err)
	}
	second, err := ReadFile(filepath.Join("test", "testdata", "iat-debit.ach"))
	if err != nil {
		t.Fatal(err)
	}
	if len(first.IATBatches) != 1 || len(second.IATBatches) != 1 {
		t.Fatal("test setup: expected one IAT batch per file")
	}

	firstDate := first.IATBatches[0].GetHeader().EffectiveEntryDate
	const secondDate = "190909"
	if firstDate == "" || firstDate == secondDate {
		t.Fatalf("test setup: unexpected EffectiveEntryDate %q", firstDate)
	}

	// The second file pays on another day.
	second.IATBatches[0].Header.EffectiveEntryDate = secondDate
	for i, entry := range second.IATBatches[0].Entries {
		// a different payment, with its own trace number
		entry.SetTraceNumber(second.IATBatches[0].Header.ODFIIdentification, 100+i)
	}
	if err := second.IATBatches[0].Create(); err != nil {
		t.Fatalf("test setup: %v", err)
	}
	if err := second.Create(); err != nil {
		t.Fatalf("test setup: %v", err)
	}
	if err := second.Validate(); err != nil {
		t.Fatalf("test setup: %v", err)
	}

	wantEntries := len(first.IATBatches[0].Entries) + len(second.IATBatches[0].Entries)

	merged, err := MergeFiles([]*File{first, second})
	if err != nil {
		t.Fatalf("MergeFiles: %v", err)
	}

	entriesByDate := make(map[string]int)
	var total int
	for _, file := range merged {
		for i := range file.IATBatches {
			date := file.IATBatches[i].GetHeader().EffectiveEntryDate
			entriesByDate[date] += len(file.IATBatches[i].Entries)
			total += len(file.IATBatches[i].Entries)
		}
	}
	if total != wantEntries {
		t.Fatalf("merged files contain %d IAT entries, want %d", total, wantEntries)
	}
	if got, want := entriesByDate[firstDate], len(first.IATBatches[0].Entries); got != want {
		t.Errorf("%d entries have EffectiveEntryDate %s after merge, want %d (all: %v)", got, firstDate, want, entriesByDate)
	}
	if got, want := entriesByDate[secondDate], len(second.IATBatches[0].Entries); got != want {
		t.Errorf("%d entries have EffectiveEntryDate %s after merge, want %d (all: %v)", got, secondDate, want, entriesByDate)
	}
}
