package model

const (
	FormatAztec = BarcodeFormat(iota)

	FormatCodabar

	FormatCode39

	FormatCode93

	FormatCode128

	FormatDataMatrix

	FormatEAN8

	FormatEAN13

	FormatITF

	FormatMaxiCode

	FormatPDF417

	FormatQRCode

	FormatRSS14

	FormatRSSExpanded

	FormatUPCA

	FormatUPCE

	FormatUPCEANExtension

	DecodeHintOther DecodeHintType = iota - 17

	DecodeHintPureBarcode

	DecodeHintPossibleFormats

	DecodeHintTryHarder

	DecodeHintCharacterSet

	DecodeHintAllowedLengths

	DecodeHintAssumeCode39CheckDigit

	DecodeHintAssumeGS1

	DecodeHintReturnCodabarStartEnd

	DecodeHintNeedResultPointCallback

	DecodeHintAllowedEANExtensions

	DecodeHintAlsoInverted

	EncodeHintErrorCorrection = iota - 29

	EncodeHintCharacterSet

	EncodeHintDataMatrixShape

	EncodeHintMinSize

	EncodeHintMaxSize

	EncodeHintMargin

	EncodeHintPDF417Compact

	EncodeHintPDF417Compaction

	EncodeHintPDF417Dimensions

	EncodeHintAztecLayers

	EncodeHintQRVersion

	EncodeHintQRMaskPattern

	EncodeHintGS1Format

	EncodeHintForceCodeSet

	MetadataOther = ResultMetadataType(iota - 43)

	MetadataOrientation

	MetadataByteSegments

	MetadataErrorCorrectionLevel

	MetadataIssueNumber

	MetadataSuggestedPrice

	MetadataPossibleCountry

	MetadataUPCEANExtension

	MetadataPDF417ExtraMetadata

	MetadataStructuredAppendSequence

	MetadataStructuredAppendParity

	MetadataSymbologyIdentifier
)

type BarcodeFormat int

type BarcodeFormats []BarcodeFormat

func PossibleFormats(hints DecodeHints) []BarcodeFormat {
	switch formats := hints[DecodeHintPossibleFormats].(type) {
	case []BarcodeFormat:
		return formats
	case BarcodeFormats:
		return formats
	}
	return nil
}

func (f BarcodeFormat) String() string {
	switch f {
	case FormatAztec:
		return "AZTEC"
	case FormatCodabar:
		return "CODABAR"
	case FormatCode39:
		return "CODE_39"
	case FormatCode93:
		return "CODE_93"
	case FormatCode128:
		return "CODE_128"
	case FormatDataMatrix:
		return "DATA_MATRIX"
	case FormatEAN8:
		return "EAN_8"
	case FormatEAN13:
		return "EAN_13"
	case FormatITF:
		return "ITF"
	case FormatMaxiCode:
		return "MAXICODE"
	case FormatPDF417:
		return "PDF_417"
	case FormatQRCode:
		return "QR_CODE"
	case FormatRSS14:
		return "RSS_14"
	case FormatRSSExpanded:
		return "RSS_EXPANDED"
	case FormatUPCA:
		return "UPC_A"
	case FormatUPCE:
		return "UPC_E"
	case FormatUPCEANExtension:
		return "UPC_EAN_EXTENSION"
	default:
		return "unknown format"
	}
}

func (barcodes BarcodeFormats) Contains(c BarcodeFormat) bool {
	for _, bc := range barcodes {
		if bc == c {
			return true
		}
	}
	return false
}

type DecodeHintType int

func (t DecodeHintType) String() string {
	switch t {
	case DecodeHintOther:
		return "OTHER"
	case DecodeHintPureBarcode:
		return "PURE_BARCODE"
	case DecodeHintPossibleFormats:
		return "POSSIBLE_FORMATS"
	case DecodeHintTryHarder:
		return "TRY_HARDER"
	case DecodeHintCharacterSet:
		return "CHARACTER_SET"
	case DecodeHintAllowedLengths:
		return "ALLOWED_LENGTHS"
	case DecodeHintAssumeCode39CheckDigit:
		return "ASSUME_CODE_39_CHECK_DIGIT"
	case DecodeHintAssumeGS1:
		return "ASSUME_GS1"
	case DecodeHintReturnCodabarStartEnd:
		return "RETURN_CODABAR_START_END"
	case DecodeHintNeedResultPointCallback:
		return "NEED_RESULT_POINT_CALLBACK"
	case DecodeHintAllowedEANExtensions:
		return "ALLOWED_EAN_EXTENSIONS"
	case DecodeHintAlsoInverted:
		return "ALSO_INVERTED"
	}
	return "Unknown DecodeHintType"
}

type EncodeHintType int

func (this EncodeHintType) String() string {
	switch this {
	case EncodeHintErrorCorrection:
		return "ERROR_CORRECTION"
	case EncodeHintCharacterSet:
		return "CHARACTER_SET"
	case EncodeHintDataMatrixShape:
		return "DATA_MATRIX_SHAPE"
	case EncodeHintMinSize:
		return "MIN_SIZE"
	case EncodeHintMaxSize:
		return "MAX_SIZE"
	case EncodeHintMargin:
		return "MARGIN"
	case EncodeHintPDF417Compact:
		return "PDF417_COMPACT"
	case EncodeHintPDF417Compaction:
		return "PDF417_COMPACTION"
	case EncodeHintPDF417Dimensions:
		return "PDF417_DIMENSIONS"
	case EncodeHintAztecLayers:
		return "AZTEC_LAYERS"
	case EncodeHintQRVersion:
		return "QR_VERSION"
	case EncodeHintQRMaskPattern:
		return "QR_MASK_PATTERN"
	case EncodeHintGS1Format:
		return "GS1_FORMAT"
	case EncodeHintForceCodeSet:
		return "FORCE_CODE_SET"
	}
	return ""
}

type ResultMetadataType int

func (t ResultMetadataType) String() string {
	switch t {
	case MetadataOther:
		return "OTHER"
	case MetadataOrientation:
		return "ORIENTATION"
	case MetadataByteSegments:
		return "BYTE_SEGMENTS"
	case MetadataErrorCorrectionLevel:
		return "ERROR_CORRECTION_LEVEL"
	case MetadataIssueNumber:
		return "ISSUE_NUMBER"
	case MetadataSuggestedPrice:
		return "SUGGESTED_PRICE"
	case MetadataPossibleCountry:
		return "POSSIBLE_COUNTRY"
	case MetadataUPCEANExtension:
		return "UPC_EAN_EXTENSION"
	case MetadataPDF417ExtraMetadata:
		return "PDF417_EXTRA_METADATA"
	case MetadataStructuredAppendSequence:
		return "STRUCTURED_APPEND_SEQUENCE"
	case MetadataStructuredAppendParity:
		return "STRUCTURED_APPEND_PARITY"
	case MetadataSymbologyIdentifier:
		return "SYMBOLOGY_IDENTIFIER"
	default:
		return "unknown metadata type"
	}
}

type DecodeHints map[DecodeHintType]interface{}

type EncodeHints map[EncodeHintType]interface{}
