package imagecashletter

import (
	"bytes"
	"encoding/base64"
	"strings"
	"testing"
	"time"
)

// ImageViewData.ImageData may hold Base64 text; it is decoded when the record is
// written. With WriteEbcdicEncodingOption the Writer does not use the decoded image:
// it writes the raw Base64 text, while the record length in front of the record is
// that of the record with the decoded image. The lengths do not agree, so the file
// is corrupt and cannot be read.
func TestFinding18_EbcdicWriterDecodesBase64ImageData(t *testing.T) {
	image := "hello, world" // 12 bytes

	for _, tc := range []struct {
		name  string
		write []WriterOption
		read  []ReaderOption
	}{
		{
			name:  "ASCII", // control case
			write: []WriterOption{WriteVariableLineLengthOption()},
			read:  []ReaderOption{ReadVariableLineLengthOption()},
		},
		{
			name:  "EBCDIC",
			write: []WriterOption{WriteVariableLineLengthOption(), WriteEbcdicEncodingOption()},
			read:  []ReaderOption{ReadVariableLineLengthOption(), ReadEbcdicEncodingOption()},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cl := f18CashLetter("A1")
			ivData := &cl.Bundles[0].Checks[0].ImageViewData[0]
			ivData.ImageData = []byte(base64.StdEncoding.EncodeToString([]byte(image)))
			ivData.LengthImageData = "0000012"
			file := f18File(t, cl)

			var buf bytes.Buffer
			if err := NewWriter(&buf, tc.write...).Write(file); err != nil {
				t.Fatalf("Writer.Write: %v", err)
			}

			read, err := NewReader(bytes.NewReader(buf.Bytes()), tc.read...).Read()
			if err != nil {
				t.Fatalf("Read could not read the file that the Writer produced: %v", err)
			}
			if len(read.CashLetters) != 1 || len(read.CashLetters[0].Bundles) != 1 ||
				len(read.CashLetters[0].Bundles[0].Checks) != 1 ||
				len(read.CashLetters[0].Bundles[0].Checks[0].ImageViewData) != 1 {
				t.Fatalf("the image was not read back")
			}
			got := read.CashLetters[0].Bundles[0].Checks[0].ImageViewData[0].ImageData
			if string(got) != image {
				t.Errorf("image data in the written file = %q, want %q", got, image)
			}
		})
	}
}

// ---- self-contained fixtures (exported API only) ----

var f18Date = time.Date(2024, time.March, 5, 15, 23, 0, 0, time.UTC)

func f18FileHeader() FileHeader {
	fh := NewFileHeader()
	fh.StandardLevel = "35"
	fh.TestFileIndicator = "T"
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = f18Date
	fh.FileCreationTime = f18Date
	fh.ResendIndicator = "N"
	fh.ImmediateDestinationName = "Citadel"
	fh.ImmediateOriginName = "Wells Fargo"
	fh.CountryCode = "US"
	return fh
}

func f18CashLetterHeader(id string) *CashLetterHeader {
	clh := NewCashLetterHeader()
	clh.CollectionTypeIndicator = "01"
	clh.DestinationRoutingNumber = "231380104"
	clh.ECEInstitutionRoutingNumber = "121042882"
	clh.CashLetterBusinessDate = f18Date
	clh.CashLetterCreationDate = f18Date
	clh.CashLetterCreationTime = f18Date
	clh.RecordTypeIndicator = "I"
	clh.DocumentationTypeIndicator = "G"
	clh.CashLetterID = id
	clh.OriginatorContactName = "Contact Name"
	clh.OriginatorContactPhoneNumber = "5558675552"
	return clh
}

func f18BundleHeader() *BundleHeader {
	bh := NewBundleHeader()
	bh.CollectionTypeIndicator = "01"
	bh.DestinationRoutingNumber = "231380104"
	bh.ECEInstitutionRoutingNumber = "121042882"
	bh.BundleBusinessDate = f18Date
	bh.BundleCreationDate = f18Date
	bh.BundleID = "9999"
	bh.BundleSequenceNumber = "1"
	bh.CycleNumber = "01"
	return bh
}

func f18ImageViewDetail() ImageViewDetail {
	ivDetail := NewImageViewDetail()
	ivDetail.ImageIndicator = 1
	ivDetail.ImageCreatorRoutingNumber = "031300012"
	ivDetail.ImageCreatorDate = f18Date
	ivDetail.ImageViewFormatIndicator = "00"
	ivDetail.ImageViewCompressionAlgorithm = "00"
	ivDetail.ImageViewDataSize = "0000000"
	ivDetail.ViewSideIndicator = 0
	ivDetail.ViewDescriptor = "00"
	ivDetail.DigitalSignatureIndicator = 0
	ivDetail.DigitalSignatureMethod = "00"
	ivDetail.OverrideIndicator = "0"
	return ivDetail
}

func f18ImageViewData() ImageViewData {
	ivData := NewImageViewData()
	ivData.EceInstitutionRoutingNumber = "121042882"
	ivData.BundleBusinessDate = f18Date
	ivData.CycleNumber = "1"
	ivData.EceInstitutionItemSequenceNumber = "1"
	ivData.SecurityOriginatorName = "Sec Orig Name"
	ivData.SecurityAuthenticatorName = "Sec Auth Name"
	ivData.SecurityKeyName = "SECURE"
	ivData.LengthImageReferenceKey = "0000"
	ivData.LengthDigitalSignature = "00000"
	ivData.LengthImageData = "0000004"
	ivData.ImageData = []byte("II*!")
	return ivData
}

func f18ImageViewAnalysis() ImageViewAnalysis {
	ivAnalysis := NewImageViewAnalysis()
	ivAnalysis.GlobalImageQuality = 2
	ivAnalysis.GlobalImageUsability = 2
	ivAnalysis.ImagingBankSpecificTest = 0
	return ivAnalysis
}

// f18Check returns a forward item of 1,000.00 with one addendum and one image view.
func f18Check() *CheckDetail {
	cd := NewCheckDetail()
	cd.AuxiliaryOnUs = "123456789"
	cd.PayorBankRoutingNumber = "03130001"
	cd.PayorBankCheckDigit = "2"
	cd.OnUs = "5558881"
	cd.ItemAmount = 100000
	cd.EceInstitutionItemSequenceNumber = "1"
	cd.DocumentationTypeIndicator = "G"
	cd.ReturnAcceptanceIndicator = "D"
	cd.MICRValidIndicator = 1
	cd.BOFDIndicator = "Y"
	cd.AddendumCount = 1
	cd.ArchiveTypeIndicator = "B"

	addA := NewCheckDetailAddendumA()
	addA.RecordNumber = 1
	addA.ReturnLocationRoutingNumber = "121042882"
	addA.BOFDEndorsementDate = f18Date
	addA.BOFDItemSequenceNumber = "1"
	addA.BOFDAccountNumber = "938383"
	addA.BOFDBranchCode = "01"
	addA.PayeeName = "Test Payee"
	addA.TruncationIndicator = "Y"
	addA.BOFDConversionIndicator = "1"
	cd.AddCheckDetailAddendumA(addA)

	cd.AddImageViewDetail(f18ImageViewDetail())
	cd.AddImageViewData(f18ImageViewData())
	cd.AddImageViewAnalysis(f18ImageViewAnalysis())
	return cd
}

// f18CashLetter returns a cash letter (not yet created) holding one bundle with one check.
func f18CashLetter(id string) CashLetter {
	bundle := NewBundle(f18BundleHeader())
	bundle.AddCheckDetail(f18Check())
	cl := NewCashLetter(f18CashLetterHeader(id))
	cl.AddBundle(bundle)
	return cl
}

// f18File creates every cash letter and then the file.
func f18File(t *testing.T, cls ...CashLetter) *File {
	t.Helper()
	file := NewFile().SetHeader(f18FileHeader())
	for i := range cls {
		if err := cls[i].Create(); err != nil {
			t.Fatalf("setup: CashLetter.Create: %v", err)
		}
		file.AddCashLetter(cls[i])
	}
	if err := file.Create(); err != nil {
		t.Fatalf("setup: File.Create: %v", err)
	}
	return file
}

// f18Lines writes the file with the default (newline delimited ASCII) writer and returns its records.
func f18Lines(t *testing.T, file *File) []string {
	t.Helper()
	var buf bytes.Buffer
	if err := NewWriter(&buf).Write(file); err != nil {
		t.Fatalf("setup: Writer.Write: %v", err)
	}
	return strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
}

func f18Read(lines []string) (File, error) {
	return NewReader(strings.NewReader(strings.Join(lines, "\n") + "\n")).Read()
}
