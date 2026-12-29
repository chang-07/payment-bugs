package imagecashletter

import "testing"

// A UserField set on the BundleControl must be kept when the cash letter is built.
func TestFinding11BundleControlUserFieldIsKept(t *testing.T) {
	cl := NewCashLetter(mockCashLetterHeader())
	b := NewBundle(mockBundleHeader())
	bc := NewBundleControl()
	bc.UserField = "MYUSER"
	b.SetControl(bc)
	cd := mockCheckDetail()
	cd.AddendumCount = 0
	b.AddCheckDetail(cd)
	cl.AddBundle(b)
	if err := cl.Create(); err != nil {
		t.Fatalf("CashLetter.Create: %v", err)
	}
	if got := cl.Bundles[0].GetControl().UserField; got != "MYUSER" {
		t.Errorf("BundleControl.UserField = %q, want %q", got, "MYUSER")
	}
}
