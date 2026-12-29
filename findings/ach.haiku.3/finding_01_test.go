package ach

import "testing"

// Addenda99.IATAddendaInformationField documents characters 10-44 of AddendaInformation,
// but slices from index 9, so it returns the last digit of the payment amount and
// drops the final character of the IAT addenda information text.
func TestFinding01IATAddendaInformationFieldReturnsCharacters10To44(t *testing.T) {
	var a Addenda99
	a.IATPaymentAmount("12345")
	a.IATAddendaInformation("abc")

	if len(a.AddendaInformation) != 44 {
		t.Fatalf("AddendaInformation length = %d, want 44", len(a.AddendaInformation))
	}
	got := a.IATAddendaInformationField()
	want := a.AddendaInformation[10:44]
	if got != want {
		t.Fatalf("IATAddendaInformationField() = %q, want characters 10-44 %q", got, want)
	}
	if len(got) != 34 {
		t.Fatalf("IATAddendaInformationField() length = %d, want 34", len(got))
	}
}
