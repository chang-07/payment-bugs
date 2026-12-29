package ach

import (
	"testing"
)

func TestFinding16_CheckRoutingNumberRejectsNonDigitsWithSlashCheckDigit(t *testing.T) {
	// CalculateCheckDigit returns -1 when any of the first 8 characters is non-digit.
	// In CheckRoutingNumber, last := int(routingNumber[8]) - 48 evaluates to -1 for '/'
	// (ASCII 47), making check == last and falsely accepting invalid routing numbers.
	invalidRoutingNumbers := []string{
		"1234567a/",
		"        /",
		"ABCDEFGH/",
	}

	for _, rtn := range invalidRoutingNumbers {
		t.Run(rtn, func(t *testing.T) {
			if err := CheckRoutingNumber(rtn); err == nil {
				t.Errorf("CheckRoutingNumber(%q) = nil; want error for non-digit routing number", rtn)
			}
		})
	}
}
