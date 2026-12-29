package imagecashletter

import (
	"os"
	"testing"
)

// Finding 16: Bundle.build replaces the BundleControl with NewBundleControl and
// does not carry over the caller's UserField. A user-supplied value is lost
// when the bundle is built.
func TestFinding16BundleBuildKeepsUserField(t *testing.T) {
	bs, err := os.ReadFile("test/testdata/icl-valid.json")
	if err != nil {
		t.Fatal(err)
	}
	f, err := FileFromJSON(bs)
	if err != nil {
		t.Fatalf("FileFromJSON: %v", err)
	}
	b := f.CashLetters[0].Bundles[0]
	bc := NewBundleControl()
	bc.UserField = "UF"
	b.SetControl(bc)

	if err := b.build(); err != nil {
		t.Fatalf("build() error: %v", err)
	}
	if got := b.GetControl().UserField; got != "UF" {
		t.Errorf("BundleControl.UserField after build() = %q, want %q", got, "UF")
	}
}
