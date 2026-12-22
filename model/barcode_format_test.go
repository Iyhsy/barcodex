package model

import (
	"testing"
)

func testBarcodeFormatString(t testing.TB, format BarcodeFormat, expect string) {
	t.Helper()
	str := format.String()
	if str != expect {
		t.Fatalf("String = \"%v\", expect \"%v\"", str, expect)
	}
}

func TestBarcodeFormatStringer(t *testing.T) {
	testBarcodeFormatString(t, FormatAztec, "AZTEC")
	testBarcodeFormatString(t, FormatCodabar, "CODABAR")
	testBarcodeFormatString(t, FormatCode39, "CODE_39")
	testBarcodeFormatString(t, FormatCode93, "CODE_93")
	testBarcodeFormatString(t, FormatCode128, "CODE_128")
	testBarcodeFormatString(t, FormatDataMatrix, "DATA_MATRIX")
	testBarcodeFormatString(t, FormatEAN8, "EAN_8")
	testBarcodeFormatString(t, FormatEAN13, "EAN_13")
	testBarcodeFormatString(t, FormatITF, "ITF")
	testBarcodeFormatString(t, FormatMaxiCode, "MAXICODE")
	testBarcodeFormatString(t, FormatPDF417, "PDF_417")
	testBarcodeFormatString(t, FormatQRCode, "QR_CODE")
	testBarcodeFormatString(t, FormatRSS14, "RSS_14")
	testBarcodeFormatString(t, FormatRSSExpanded, "RSS_EXPANDED")
	testBarcodeFormatString(t, FormatUPCA, "UPC_A")
	testBarcodeFormatString(t, FormatUPCE, "UPC_E")
	testBarcodeFormatString(t, FormatUPCEANExtension, "UPC_EAN_EXTENSION")

	testBarcodeFormatString(t, -1, "unknown format")
}

func TestBarcodeFormats_Contains(t *testing.T) {
	formats := BarcodeFormats{
		FormatAztec,
		FormatCodabar,
	}

	if formats.Contains(FormatCode39) {
		t.Fatalf("CODE_39 is not contained")
	}

	if !formats.Contains(FormatCodabar) {
		t.Fatalf("CODE_CODABAR is contained")
	}
}

func testDecodeHintType_String(t testing.TB, d DecodeHintType, e string) {
	t.Helper()
	if s := d.String(); s != e {
		t.Fatalf("DecodeHintType(%d) stringified \"%s\", expect \"%s\"", d, s, e)
	}
}

func TestDecodeHintType_String(t *testing.T) {
	testDecodeHintType_String(t, DecodeHintOther, "OTHER")
	testDecodeHintType_String(t, DecodeHintPureBarcode, "PURE_BARCODE")
	testDecodeHintType_String(t, DecodeHintPossibleFormats, "POSSIBLE_FORMATS")
	testDecodeHintType_String(t, DecodeHintTryHarder, "TRY_HARDER")
	testDecodeHintType_String(t, DecodeHintCharacterSet, "CHARACTER_SET")
	testDecodeHintType_String(t, DecodeHintAllowedLengths, "ALLOWED_LENGTHS")
	testDecodeHintType_String(t, DecodeHintAssumeCode39CheckDigit, "ASSUME_CODE_39_CHECK_DIGIT")
	testDecodeHintType_String(t, DecodeHintAssumeGS1, "ASSUME_GS1")
	testDecodeHintType_String(t, DecodeHintReturnCodabarStartEnd, "RETURN_CODABAR_START_END")
	testDecodeHintType_String(t, DecodeHintNeedResultPointCallback, "NEED_RESULT_POINT_CALLBACK")
	testDecodeHintType_String(t, DecodeHintAllowedEANExtensions, "ALLOWED_EAN_EXTENSIONS")
	testDecodeHintType_String(t, DecodeHintAlsoInverted, "ALSO_INVERTED")
	testDecodeHintType_String(t, DecodeHintType(-1), "Unknown DecodeHintType")
}

func testEncodeHintType_String(t testing.TB, h EncodeHintType, e string) {
	t.Helper()
	if s := h.String(); s != e {
		t.Fatalf("DecodeHintType(%d) stringified \"%s\", expect \"%s\"", h, s, e)
	}
}

func TestEncodeHintType_String(t *testing.T) {
	testEncodeHintType_String(t, EncodeHintErrorCorrection, "ERROR_CORRECTION")
	testEncodeHintType_String(t, EncodeHintCharacterSet, "CHARACTER_SET")
	testEncodeHintType_String(t, EncodeHintDataMatrixShape, "DATA_MATRIX_SHAPE")
	testEncodeHintType_String(t, EncodeHintMinSize, "MIN_SIZE")
	testEncodeHintType_String(t, EncodeHintMaxSize, "MAX_SIZE")
	testEncodeHintType_String(t, EncodeHintMargin, "MARGIN")
	testEncodeHintType_String(t, EncodeHintPDF417Compact, "PDF417_COMPACT")
	testEncodeHintType_String(t, EncodeHintPDF417Compaction, "PDF417_COMPACTION")
	testEncodeHintType_String(t, EncodeHintPDF417Dimensions, "PDF417_DIMENSIONS")
	testEncodeHintType_String(t, EncodeHintAztecLayers, "AZTEC_LAYERS")
	testEncodeHintType_String(t, EncodeHintQRVersion, "QR_VERSION")
	testEncodeHintType_String(t, EncodeHintQRMaskPattern, "QR_MASK_PATTERN")
	testEncodeHintType_String(t, EncodeHintGS1Format, "GS1_FORMAT")
	testEncodeHintType_String(t, EncodeHintForceCodeSet, "FORCE_CODE_SET")
	testEncodeHintType_String(t, EncodeHintType(-1), "")
}

func testResultMetadataTypeString(t testing.TB, metadataType ResultMetadataType, expect string) {
	t.Helper()
	if r := metadataType.String(); r != expect {
		t.Fatalf("String = %v, expect %v", r, expect)
	}
}

func TestResultMetadataTypeString(t *testing.T) {
	testResultMetadataTypeString(t, MetadataOther, "OTHER")
	testResultMetadataTypeString(t, MetadataOrientation, "ORIENTATION")
	testResultMetadataTypeString(t, MetadataByteSegments, "BYTE_SEGMENTS")
	testResultMetadataTypeString(t, MetadataErrorCorrectionLevel, "ERROR_CORRECTION_LEVEL")
	testResultMetadataTypeString(t, MetadataIssueNumber, "ISSUE_NUMBER")
	testResultMetadataTypeString(t, MetadataSuggestedPrice, "SUGGESTED_PRICE")
	testResultMetadataTypeString(t, MetadataPossibleCountry, "POSSIBLE_COUNTRY")
	testResultMetadataTypeString(t, MetadataUPCEANExtension, "UPC_EAN_EXTENSION")
	testResultMetadataTypeString(t, MetadataPDF417ExtraMetadata, "PDF417_EXTRA_METADATA")
	testResultMetadataTypeString(t, MetadataStructuredAppendSequence, "STRUCTURED_APPEND_SEQUENCE")
	testResultMetadataTypeString(t, MetadataStructuredAppendParity, "STRUCTURED_APPEND_PARITY")
	testResultMetadataTypeString(t, MetadataSymbologyIdentifier, "SYMBOLOGY_IDENTIFIER")

	testResultMetadataTypeString(t, -1, "unknown metadata type")
}

func TestDimension(t *testing.T) {
	_, e := NewDimension(-1, 1)
	if e == nil {
		t.Fatalf("NewDimension(0,1) must be error")
	}
	_, e = NewDimension(1, -1)
	if e == nil {
		t.Fatalf("NewDimension(1,0) must be error")
	}
	d, e := NewDimension(10, 20)
	if e != nil {
		t.Fatalf("NewDimension(10, 20) returns error: %v", e)
	}
	if w := d.GetWidth(); w != 10 {
		t.Fatalf("GetWidth = %v, expect 10", w)
	}
	if h := d.GetHeight(); h != 20 {
		t.Fatalf("GetHeight = %v, expect 20", h)
	}
}

func TestDimension_Equals(t *testing.T) {
	d1, _ := NewDimension(10, 20)
	d2, _ := NewDimension(11, 20)
	if d1.Equals(d2) {
		t.Fatalf("%v not equals %v", d1, d2)
	}

	d2, _ = NewDimension(10, 19)
	if d1.Equals(d2) {
		t.Fatalf("%v not equals %v", d1, d2)
	}

	d2, _ = NewDimension(10, 20)
	if !d1.Equals(d2) {
		t.Fatalf("%v equals %v", d1, d2)
	}
}

func TestDimension_HashCode(t *testing.T) {
	d, _ := NewDimension(10, 20)
	if h := d.HashCode(); h != 327150 {
		t.Fatalf("HashCode = %v, expect 327150", h)
	}

	d, _ = NewDimension(20, 15)
	if h := d.HashCode(); h != 654275 {
		t.Fatalf("HashCode = %v, expect 654275", h)
	}
}

func TestDimension_String(t *testing.T) {
	d, _ := NewDimension(10, 20)
	if s := d.String(); s != "10x20" {
		t.Fatalf("String = \"%v\", expect \"10x20\"", s)
	}
}

func TestPossibleFormats(t *testing.T) {
	if got := PossibleFormats(nil); got != nil {
		t.Fatalf("nil hints: %v", got)
	}
	anon := []BarcodeFormat{FormatQRCode, FormatCode128}
	if got := PossibleFormats(DecodeHints{DecodeHintPossibleFormats: anon}); len(got) != 2 || got[0] != FormatQRCode {
		t.Fatalf("anonymous slice: %v", got)
	}
	if got := PossibleFormats(DecodeHints{DecodeHintPossibleFormats: BarcodeFormats{FormatAztec}}); len(got) != 1 || got[0] != FormatAztec {
		t.Fatalf("named slice: %v", got)
	}
	if got := PossibleFormats(DecodeHints{DecodeHintPossibleFormats: "QRCode"}); got != nil {
		t.Fatalf("other type: %v", got)
	}
}
