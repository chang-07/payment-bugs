package imagecashletter

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

var f02Date = time.Date(2024, 5, 6, 10, 30, 0, 0, time.UTC)

func f02FileHeader() FileHeader {
	fh := NewFileHeader()
	fh.StandardLevel = "35"
	fh.TestFileIndicator = "T"
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = f02Date
	fh.FileCreationTime = f02Date
	fh.ResendIndicator = "N"
	fh.ImmediateDestinationName = "Citadel"
	fh.ImmediateOriginName = "Wells Fargo"
	fh.CountryCode = "US"
	return fh
}

func f02CashLetterHeader(id string) *CashLetterHeader {
	clh := NewCashLetterHeader()
	clh.CollectionTypeIndicator = "01"
	clh.DestinationRoutingNumber = "231380104"
	clh.ECEInstitutionRoutingNumber = "121042882"
	clh.CashLetterBusinessDate = f02Date
	clh.CashLetterCreationDate = f02Date
	clh.CashLetterCreationTime = f02Date
	clh.RecordTypeIndicator = "E"
	clh.DocumentationTypeIndicator = "C"
	clh.CashLetterID = id
	clh.OriginatorContactName = "Contact Name"
	clh.OriginatorContactPhoneNumber = "5558675552"
	return clh
}

func f02BundleHeader() *BundleHeader {
	bh := NewBundleHeader()
	bh.CollectionTypeIndicator = "01"
	bh.DestinationRoutingNumber = "231380104"
	bh.ECEInstitutionRoutingNumber = "121042882"
	bh.BundleBusinessDate = f02Date
	bh.BundleCreationDate = f02Date
	bh.BundleID = "9999"
	bh.BundleSequenceNumber = "1"
	bh.CycleNumber = "01"
	return bh
}

// f02Check returns a forward item of $1,000.00 with one BOFD addendum.
func f02Check(seq string) *CheckDetail {
	cd := NewCheckDetail()
	cd.AuxiliaryOnUs = "123456789"
	cd.PayorBankRoutingNumber = "03130001"
	cd.PayorBankCheckDigit = "2"
	cd.OnUs = "5558881"
	cd.ItemAmount = 100000
	cd.EceInstitutionItemSequenceNumber = seq
	cd.DocumentationTypeIndicator = "C"
	cd.ReturnAcceptanceIndicator = "D"
	cd.MICRValidIndicator = 1
	cd.BOFDIndicator = "Y"
	cd.AddendumCount = 1
	cd.ArchiveTypeIndicator = "B"

	addendumA := NewCheckDetailAddendumA()
	addendumA.RecordNumber = 1
	addendumA.ReturnLocationRoutingNumber = "121042882"
	addendumA.BOFDEndorsementDate = f02Date
	addendumA.BOFDItemSequenceNumber = seq
	addendumA.BOFDAccountNumber = "938383"
	addendumA.BOFDBranchCode = "01"
	addendumA.PayeeName = "Test Payee"
	addendumA.TruncationIndicator = "Y"
	addendumA.BOFDConversionIndicator = "1"
	cd.AddCheckDetailAddendumA(addendumA)
	return cd
}

// f02File builds one cash letter with one bundle holding one check. mutate may
// change the cash letter before the control records are built.
func f02File(t *testing.T, mutate func(cl *CashLetter)) *File {
	t.Helper()
	file := NewFile().SetHeader(f02FileHeader())

	bundle := NewBundle(f02BundleHeader())
	bundle.AddCheckDetail(f02Check("1"))

	cl := NewCashLetter(f02CashLetterHeader("A1"))
	cl.AddBundle(bundle)
	if mutate != nil {
		mutate(&cl)
	}
	if err := cl.Create(); err != nil {
		t.Fatalf("creating cash letter: %v", err)
	}
	file.AddCashLetter(cl)
	if err := file.Create(); err != nil {
		t.Fatalf("creating file: %v", err)
	}
	return file
}

// f02Lines writes the file with the default (ASCII, one record per line)
// writer and returns the records.
func f02Lines(t *testing.T, file *File) []string {
	t.Helper()
	var buf bytes.Buffer
	if err := NewWriter(&buf).Write(file); err != nil {
		t.Fatalf("writing file: %v", err)
	}
	return strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
}

func f02FileWithSummary(t *testing.T) *File {
	t.Helper()
	return f02File(t, func(cl *CashLetter) {
		rns := NewRoutingNumberSummary()
		rns.CashLetterRoutingNumber = "231380104"
		rns.RoutingNumberTotalAmount = 100000
		rns.RoutingNumberItemCount = 1
		cl.AddRoutingNumberSummary(rns)
	})
}

// A Routing Number Summary record (type 85) that is present in a file must be
// available on the parsed CashLetter with the values that were in the file.
func TestFinding02_ReaderKeepsRoutingNumberSummary(t *testing.T) {
	lines := f02Lines(t, f02FileWithSummary(t))

	read, err := NewReader(strings.NewReader(strings.Join(lines, "\n"))).Read()
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if len(read.CashLetters) != 1 {
		t.Fatalf("got %d cash letters, want 1", len(read.CashLetters))
	}

	summaries := read.CashLetters[0].GetRoutingNumberSummary()
	if len(summaries) != 1 {
		t.Fatalf("got %d routing number summaries, want 1", len(summaries))
	}
	got := summaries[0]
	if got == nil {
		t.Fatal("routing number summary read from the file is nil")
	}
	if got.CashLetterRoutingNumber != "231380104" {
		t.Errorf("CashLetterRoutingNumber = %q, want %q", got.CashLetterRoutingNumber, "231380104")
	}
	if got.RoutingNumberTotalAmount != 100000 {
		t.Errorf("RoutingNumberTotalAmount = %d, want 100000", got.RoutingNumberTotalAmount)
	}
	if got.RoutingNumberItemCount != 1 {
		t.Errorf("RoutingNumberItemCount = %d, want 1", got.RoutingNumberItemCount)
	}
}

// Reading a file and writing it again must not lose the type 85 record.
func TestFinding02_RoutingNumberSummarySurvivesReadWrite(t *testing.T) {
	lines := f02Lines(t, f02FileWithSummary(t))

	var want string
	for _, line := range lines {
		if strings.HasPrefix(line, "85") {
			want = line
		}
	}
	if want == "" {
		t.Fatal("fixture error: no type 85 record was written")
	}

	read, err := NewReader(strings.NewReader(strings.Join(lines, "\n"))).Read()
	if err != nil {
		t.Fatalf("read: %v", err)
	}

	var out bytes.Buffer
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("writing the file that was just read panicked: %v", r)
			}
		}()
		if err := NewWriter(&out).Write(&read); err != nil {
			t.Fatalf("rewrite: %v", err)
		}
	}()

	found := false
	for _, line := range strings.Split(out.String(), "\n") {
		if line == want {
			found = true
		}
	}
	if !found {
		t.Fatalf("type 85 record %q is missing after read+write:\n%s", want, out.String())
	}
}
