package ach

import "testing"

// Domestic entries reject negative amounts and amounts that overflow the 10-digit field.
// IATEntryDetail.Validate performs neither check, so a negative or oversized IAT amount is
// accepted and, when written, is silently truncated to its last 10 digits.
func TestFinding08IATEntryRejectsNegativeAmount(t *testing.T) {
	entry := f08IATEntry(-100)
	if err := entry.Validate(); err == nil {
		t.Fatal("Validate() accepted a negative IAT amount")
	}
}

func TestFinding08IATEntryRejectsAmountOverflowingField(t *testing.T) {
	entry := f08IATEntry(10_000_000_000) // 11 digits, the Amount field holds 10
	if err := entry.Validate(); err == nil {
		t.Fatal("Validate() accepted an IAT amount that does not fit the 10-digit field")
	}
}

func TestFinding08IATEntryAcceptsValidAmount(t *testing.T) {
	entry := f08IATEntry(100)
	if err := entry.Validate(); err != nil {
		t.Fatalf("Validate() rejected a valid IAT entry: %v", err)
	}
}

func f08IATEntry(amount int) *IATEntryDetail {
	entry := NewIATEntryDetail()
	entry.TransactionCode = CheckingCredit
	entry.SetRDFI("121042882")
	entry.AddendaRecords = 1
	entry.DFIAccountNumber = "123456789"
	entry.Amount = amount
	entry.AddendaRecordIndicator = 1
	entry.TraceNumber = "121042880000001"
	return entry
}
