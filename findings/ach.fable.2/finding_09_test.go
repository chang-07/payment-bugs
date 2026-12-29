package ach

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ValidateOpts.CustomReturnCodes allows non-standard return codes in Addenda99 records.
// The option must also apply to the Addenda99 of an IAT return entry.
func TestFinding09_CustomReturnCodesApplyToIATReturns(t *testing.T) {
	bs, err := os.ReadFile(filepath.Join("test", "testdata", "iat-addenda99.ach"))
	if err != nil {
		t.Fatal(err)
	}
	contents := string(bs)
	if strings.Count(contents, "799R") != 1 {
		t.Fatalf("test setup: expected exactly one Addenda99 record, found %d", strings.Count(contents, "799R"))
	}

	// The unchanged file reads without error.
	if _, err := NewReader(strings.NewReader(contents)).Read(); err != nil {
		t.Fatalf("test setup: %v", err)
	}

	// Use a non-standard return code.
	custom := strings.Replace(contents, "799R", "799Z", 1)

	// Without the option the non-standard code is rejected.
	if _, err := NewReader(strings.NewReader(custom)).Read(); err == nil {
		t.Fatal("test setup: expected the non-standard return code to be rejected by default")
	}

	reader := NewReader(strings.NewReader(custom))
	reader.SetValidation(&ValidateOpts{CustomReturnCodes: true})
	file, err := reader.Read()
	if err != nil {
		t.Fatalf("CustomReturnCodes was ignored for an IAT return: %v", err)
	}
	if len(file.IATBatches) != 1 || len(file.IATBatches[0].Entries) != 1 {
		t.Fatalf("expected one IAT return entry, got %d batches", len(file.IATBatches))
	}
	addenda99 := file.IATBatches[0].Entries[0].Addenda99
	if addenda99 == nil || !strings.HasPrefix(addenda99.ReturnCode, "Z") {
		t.Errorf("unexpected Addenda99 after read: %+v", addenda99)
	}
}
