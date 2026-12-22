package qr

import (
	"fmt"
	"github.com/Iyhsy/barcodex/codec"
	"github.com/Iyhsy/barcodex/model"
	"github.com/Iyhsy/barcodex/symbology"
	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/unicode"
	"golang.org/x/text/transform"
	errors "golang.org/x/xerrors"
	"math"
	"math/bits"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	gb2312Subset = 1

	ECLevelL ErrorCorrectionLevel = 0x01
	ECLevelM ErrorCorrectionLevel = 0x00
	ECLevelQ ErrorCorrectionLevel = 0x03
	ECLevelH ErrorCorrectionLevel = 0x02

	finderPatternFinderCenterQuorum = 2
	finderPatternFinderMinSkip      = 3
	finderPatternFinderMaxModules   = 97

	NumMaskPatterns = 8

	maskUtilN1 = 3
	maskUtilN2 = 3
	maskUtilN3 = 40
	maskUtilN4 = 10

	maxModuleCountPerEdge = 180

	minModuleCountPerEdge = 9

	diffModsizeCutoffPercent = 0.05

	diffModsizeCutoff = 0.5

	maxMultiFinderPatternCenters = 96

	maxMultiPatternResults = 64

	qrcodeWriter_QUIET_ZONE_SIZE = 4
)

type Decoder struct {
	rsDecoder *codec.ReedSolomonDecoder
}

func NewDecoder() *Decoder {
	return &Decoder{
		rsDecoder: codec.NewReedSolomonDecoder(codec.GFQRCodeField256),
	}
}

func (this *Decoder) DecodeBoolMapWithoutHint(image [][]bool) (*codec.DecoderResult, error) {
	return this.DecodeBoolMap(image, nil)
}

func (this *Decoder) DecodeBoolMap(image [][]bool, hints model.DecodeHints) (*codec.DecoderResult, error) {
	bits, e := model.ParseBoolMapToBitMatrix(image)
	if e != nil {
		return nil, e
	}
	return this.Decode(bits, hints)
}

func (this *Decoder) DecodeWithoutHint(bits *model.BitMatrix) (*codec.DecoderResult, error) {
	return this.Decode(bits, nil)
}

func (this *Decoder) Decode(bits *model.BitMatrix, hints model.DecodeHints) (*codec.DecoderResult, error) {
	clone, e := cloneBitMatrix(bits)
	if e != nil {
		return nil, model.WrapFormatException(e)
	}
	parser, e := NewBitMatrixParser(clone)
	if e != nil {
		return nil, model.WrapFormatException(e)
	}
	var fece model.ReaderException

	result, e := this.decode(parser, hints)
	if e == nil {
		return result, nil
	}

	switch e.(type) {
	case model.FormatException, model.ChecksumException:
		fece = e.(model.ReaderException)
	}
	e = nil

	parser.Remask()

	parser.SetMirror(true)

	if e == nil {

		_, e = parser.ReadVersion()
	}

	if e == nil {

		_, e = parser.ReadFormatInformation()
	}

	if e == nil {

		parser.Mirror()
	}

	if e == nil {
		result, e = this.decode(parser, hints)
	}

	if e == nil {

		result.SetOther(NewDecoderMetaData(true))
		return result, nil
	}

	switch e.(type) {
	case model.FormatException, model.ChecksumException:

		return nil, fece
	default:
		return nil, e
	}
}

func cloneBitMatrix(bits *model.BitMatrix) (*model.BitMatrix, error) {
	if bits == nil {
		return nil, model.NewFormatException("nil BitMatrix")
	}
	width := bits.GetWidth()
	height := bits.GetHeight()
	clone, e := model.NewBitMatrix(width, height)
	if e != nil {
		return nil, e
	}
	row := model.NewBitArray(width)
	for y := 0; y < height; y++ {
		row = bits.GetRow(y, row)
		clone.SetRow(y, row)
	}
	return clone, nil
}

func (this *Decoder) decode(parser *BitMatrixParser, hints model.DecodeHints) (*codec.DecoderResult, error) {
	version, e := parser.ReadVersion()
	if e != nil {
		return nil, model.WrapFormatException(e)
	}
	formatinfo, e := parser.ReadFormatInformation()
	if e != nil {
		return nil, model.WrapFormatException(e)
	}
	ecLevel := formatinfo.GetErrorCorrectionLevel()

	codewords, e := parser.ReadCodewords()
	if e != nil {
		return nil, model.WrapFormatException(e)
	}

	dataBlocks, e := getDataBlocks(codewords, version, ecLevel)
	if e != nil {
		return nil, model.WrapFormatException(e)
	}

	totalBytes := 0
	for _, dataBlock := range dataBlocks {
		totalBytes += dataBlock.GetNumDataCodewords()
	}
	resultBytes := make([]byte, totalBytes)
	resultOffset := 0

	for _, dataBlock := range dataBlocks {
		codewordBytes := dataBlock.GetCodewords()
		numDataCodewords := dataBlock.GetNumDataCodewords()
		e := this.correctErrors(codewordBytes, numDataCodewords)
		if e != nil {
			return nil, e
		}
		for i := 0; i < numDataCodewords; i++ {
			resultBytes[resultOffset] = codewordBytes[i]
			resultOffset++
		}
	}

	return decodeBitStream(resultBytes, version, ecLevel, hints)
}

func (this *Decoder) correctErrors(codewordBytes []byte, numDataCodewords int) error {
	numCodewords := len(codewordBytes)

	codewordsInts := make([]int, numCodewords)
	for i := 0; i < numCodewords; i++ {
		codewordsInts[i] = int(codewordBytes[i] & 0xFF)
	}

	e := this.rsDecoder.Decode(codewordsInts, numCodewords-numDataCodewords)
	if e != nil {
		return model.WrapChecksumException(e)
	}

	for i := 0; i < numDataCodewords; i++ {
		codewordBytes[i] = byte(codewordsInts[i])
	}
	return nil
}

type BitMatrixParser struct {
	bitMatrix        *model.BitMatrix
	parsedVersion    *Version
	parsedFormatInfo *FormatInformation
	mirror           bool
}

func NewBitMatrixParser(bitMatrix *model.BitMatrix) (*BitMatrixParser, error) {
	dimension := bitMatrix.GetHeight()
	if dimension < 21 || (dimension&0x03) != 1 {
		return nil, model.NewFormatException("dimension = %v", dimension)
	}
	return &BitMatrixParser{bitMatrix: bitMatrix}, nil
}

func (this *BitMatrixParser) ReadFormatInformation() (*FormatInformation, error) {
	if this.parsedFormatInfo != nil {
		return this.parsedFormatInfo, nil
	}

	formatInfoBits1 := 0
	for i := 0; i < 6; i++ {
		formatInfoBits1 = this.copyBit(i, 8, formatInfoBits1)
	}

	formatInfoBits1 = this.copyBit(7, 8, formatInfoBits1)
	formatInfoBits1 = this.copyBit(8, 8, formatInfoBits1)
	formatInfoBits1 = this.copyBit(8, 7, formatInfoBits1)

	for j := 5; j >= 0; j-- {
		formatInfoBits1 = this.copyBit(8, j, formatInfoBits1)
	}

	dimension := this.bitMatrix.GetHeight()
	formatInfoBits2 := 0
	jMin := dimension - 7
	for j := dimension - 1; j >= jMin; j-- {
		formatInfoBits2 = this.copyBit(8, j, formatInfoBits2)
	}
	for i := dimension - 8; i < dimension; i++ {
		formatInfoBits2 = this.copyBit(i, 8, formatInfoBits2)
	}

	this.parsedFormatInfo = decodeFormatInformation(uint(formatInfoBits1), uint(formatInfoBits2))
	if this.parsedFormatInfo != nil {
		return this.parsedFormatInfo, nil
	}
	return nil, model.NewFormatException("failed to parse format info")
}

func (this *BitMatrixParser) ReadVersion() (*Version, error) {
	if this.parsedVersion != nil {
		return this.parsedVersion, nil
	}

	dimension := this.bitMatrix.GetHeight()

	provisionalVersion := (dimension - 17) / 4
	if provisionalVersion <= 6 {
		return GetVersionForNumber(provisionalVersion)
	}

	versionBits := 0
	ijMin := dimension - 11
	for j := 5; j >= 0; j-- {
		for i := dimension - 9; i >= ijMin; i-- {
			versionBits = this.copyBit(i, j, versionBits)
		}
	}
	theParsedVersion, e := decodeVersionInformation(versionBits)
	if e == nil && theParsedVersion != nil && theParsedVersion.GetDimensionForVersion() == dimension {
		this.parsedVersion = theParsedVersion
		return theParsedVersion, nil
	}

	versionBits = 0
	for i := 5; i >= 0; i-- {
		for j := dimension - 9; j >= ijMin; j-- {
			versionBits = this.copyBit(i, j, versionBits)
		}
	}
	theParsedVersion, e = decodeVersionInformation(versionBits)
	if e == nil && theParsedVersion != nil && theParsedVersion.GetDimensionForVersion() == dimension {
		this.parsedVersion = theParsedVersion
		return theParsedVersion, nil
	}

	return nil, model.WrapFormatException(e)
}

func (this *BitMatrixParser) copyBit(i, j, versionBits int) int {
	var bit bool
	if this.mirror {
		bit = this.bitMatrix.Get(j, i)
	} else {
		bit = this.bitMatrix.Get(i, j)
	}
	if bit {
		return (versionBits << 1) | 0x1
	}
	return versionBits << 1
}

func (this *BitMatrixParser) ReadCodewords() ([]byte, error) {

	formatInfo, e := this.ReadFormatInformation()
	if e != nil {
		return nil, e
	}
	version, e := this.ReadVersion()
	if e != nil {
		return nil, model.WrapFormatException(e)
	}

	dataMask := DataMaskValues[formatInfo.GetDataMask()]
	dimension := this.bitMatrix.GetHeight()
	dataMask.UnmaskBitMatrix(this.bitMatrix, dimension)

	functionPattern, e := version.buildFunctionPattern()
	if e != nil {
		return nil, model.WrapFormatException(e)
	}

	readingUp := true
	result := make([]byte, version.GetTotalCodewords())
	resultOffset := 0
	currentByte := 0
	bitsRead := 0

	for j := dimension - 1; j > 0; j -= 2 {
		if j == 6 {

			j--
		}

		for count := 0; count < dimension; count++ {
			i := count
			if readingUp {
				i = dimension - 1 - count
			}
			for col := 0; col < 2; col++ {

				if !functionPattern.Get(j-col, i) {

					bitsRead++
					currentByte <<= 1
					if this.bitMatrix.Get(j-col, i) {
						currentByte |= 1
					}

					if bitsRead == 8 {
						result[resultOffset] = byte(currentByte)
						resultOffset++
						bitsRead = 0
						currentByte = 0
					}
				}
			}
		}
		readingUp = !readingUp
	}
	if resultOffset != version.GetTotalCodewords() {
		return nil, model.NewFormatException(
			"resultOffset=%v, totalCodeWords=%v", resultOffset, version.GetTotalCodewords())
	}
	return result, nil
}

func (this *BitMatrixParser) Remask() {
	if this.parsedFormatInfo == nil {
		return
	}
	dataMask := DataMaskValues[this.parsedFormatInfo.GetDataMask()]
	dimension := this.bitMatrix.GetHeight()
	dataMask.UnmaskBitMatrix(this.bitMatrix, dimension)
}

func (this *BitMatrixParser) SetMirror(mirror bool) {
	this.parsedVersion = nil
	this.parsedFormatInfo = nil
	this.mirror = mirror
}

func (this *BitMatrixParser) Mirror() {
	for x := 0; x < this.bitMatrix.GetWidth(); x++ {
		for y := x + 1; y < this.bitMatrix.GetHeight(); y++ {
			if this.bitMatrix.Get(x, y) != this.bitMatrix.Get(y, x) {
				this.bitMatrix.Flip(y, x)
				this.bitMatrix.Flip(x, y)
			}
		}
	}
}

var alphanumericChars = []byte("0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ $%*+-./:")

func decodeBitStream(
	bytes []byte, version *Version, ecLevel ErrorCorrectionLevel,
	hints model.DecodeHints) (*codec.DecoderResult, error) {

	bits := codec.NewBitSource(bytes)
	result := make([]byte, 0, 50)
	byteSegments := make([][]byte, 0, 1)
	symbolSequence := -1
	parityData := -1
	symbologyModifier := 0

	var currentCharacterSetECI *codec.CharacterSetECI
	fc1InEffect := false
	hasFNC1first := false
	hasFNC1second := false
	var mode *Mode
	var e error

	for {

		if bits.Available() < 4 {

			mode = ModeTerminator
		} else {
			bit4, _ := bits.ReadBits(4)
			mode, e = ModeForBits(bit4)
			if e != nil {
				return nil, model.WrapFormatException(e)
			}
		}
		switch mode {
		case ModeTerminator:
		case ModeFNC1FirstPosition:
			hasFNC1first = true

			fc1InEffect = true
		case ModeFNC1SecondPosition:
			hasFNC1second = true

			fc1InEffect = true
		case ModeStructuredAppend:

			symbolSequence, e = bits.ReadBits(8)
			if e != nil {
				return nil, model.WrapFormatException(e)
			}
			parityData, e = bits.ReadBits(8)
			if e != nil {
				return nil, model.WrapFormatException(e)
			}
		case ModeECI:

			value, e := parseECIValue(bits)
			if e != nil {
				return nil, e
			}
			currentCharacterSetECI, e = codec.GetCharacterSetECIByValue(value)
			if e != nil || currentCharacterSetECI == nil {
				return nil, model.WrapFormatException(e)
			}
		case ModeHanzi:

			subset, e := bits.ReadBits(4)
			if e != nil {
				return nil, model.WrapFormatException(e)
			}
			countHanzi, e := bits.ReadBits(mode.GetCharacterCountBits(version))
			if e != nil {
				return nil, model.WrapFormatException(e)
			}
			if subset != gb2312Subset {
				return nil, model.NewFormatException("hanzi subset = %v", subset)
			}
			result, e = decodeHanziSegment(bits, result, countHanzi)
			if e != nil {
				return nil, e
			}
		default:

			count, e := bits.ReadBits(mode.GetCharacterCountBits(version))
			if e != nil {
				return nil, model.WrapFormatException(e)
			}
			switch mode {
			case ModeNumeric:
				result, e = decodeNumericSegment(bits, result, count)
				if e != nil {
					return nil, e
				}
			case ModeAlphanumeric:
				result, e = decodeAlphanumericSegment(bits, result, count, fc1InEffect)
				if e != nil {
					return nil, e
				}
			case ModeByte:
				result, byteSegments, e = decodeByteSegment(bits, result, count, currentCharacterSetECI, byteSegments, hints)
				if e != nil {
					return nil, e
				}
			case ModeKanji:
				result, e = decodeKanjiSegment(bits, result, count)
				if e != nil {
					return nil, e
				}
			default:
				return nil, model.NewFormatException("Unknown mode")
			}
			break
		}

		if mode == ModeTerminator {
			break
		}
	}

	if currentCharacterSetECI != nil {
		if hasFNC1first {
			symbologyModifier = 4
		} else if hasFNC1second {
			symbologyModifier = 6
		} else {
			symbologyModifier = 2
		}
	} else {
		if hasFNC1first {
			symbologyModifier = 3
		} else if hasFNC1second {
			symbologyModifier = 5
		} else {
			symbologyModifier = 1
		}
	}

	if len(byteSegments) == 0 {
		byteSegments = nil
	}
	return codec.NewDecoderResultWithParams(bytes,
		string(result),
		byteSegments,
		ecLevel.String(),
		symbolSequence,
		parityData,
		symbologyModifier), nil
}

func decodeHanziSegment(bits *codec.BitSource, result []byte, count int) ([]byte, error) {

	if count*13 > bits.Available() {
		return result, model.NewFormatException("bits.Available() = %v", bits.Available())
	}

	buffer := make([]byte, 2*count)
	offset := 0
	for count > 0 {

		twoBytes, _ := bits.ReadBits(13)
		assembledTwoBytes := ((twoBytes / 0x060) << 8) | (twoBytes % 0x060)
		if assembledTwoBytes < 0x00a00 {

			assembledTwoBytes += 0x0A1A1
		} else {

			assembledTwoBytes += 0x0A6A1
		}
		buffer[offset] = (byte)((assembledTwoBytes >> 8) & 0xFF)
		buffer[offset+1] = (byte)(assembledTwoBytes & 0xFF)
		offset += 2
		count--
	}

	dec := codec.GB2312Charset.NewDecoder()
	result, _, e := transform.Append(dec, result, buffer[:offset])
	if e != nil {
		return result, model.WrapFormatException(e)
	}
	return result, nil
}

func decodeKanjiSegment(bits *codec.BitSource, result []byte, count int) ([]byte, error) {

	if count*13 > bits.Available() {
		return result, model.NewFormatException("bits.Available() = %v", bits.Available())
	}

	buffer := make([]byte, 2*count)
	offset := 0
	for count > 0 {

		twoBytes, _ := bits.ReadBits(13)
		assembledTwoBytes := ((twoBytes / 0x0C0) << 8) | (twoBytes % 0x0C0)
		if assembledTwoBytes < 0x01F00 {

			assembledTwoBytes += 0x08140
		} else {

			assembledTwoBytes += 0x0C140
		}
		buffer[offset] = byte(assembledTwoBytes >> 8)
		buffer[offset+1] = byte(assembledTwoBytes)
		offset += 2
		count--
	}

	dec := codec.ShiftJISCharset.NewDecoder()
	result, _, e := transform.Append(dec, result, buffer[:offset])
	if e != nil {
		return result, model.WrapFormatException(e)
	}
	return result, nil
}

func decodeByteSegment(bits *codec.BitSource,
	result []byte, count int, currentCharacterSetECI *codec.CharacterSetECI,
	byteSegments [][]byte, hints model.DecodeHints) ([]byte, [][]byte, error) {

	if 8*count > bits.Available() {
		return result, byteSegments, model.NewFormatException("bits.Available = %v", bits.Available())
	}

	readBytes := make([]byte, count)
	for i := 0; i < count; i++ {
		b, _ := bits.ReadBits(8)
		readBytes[i] = byte(b)
	}

	var encoding encoding.Encoding
	if currentCharacterSetECI == nil {

		var err error
		encoding, err = codec.GuessCharset(readBytes, hints)
		if err != nil {
			return nil, nil, model.WrapFormatException(err)
		}
	} else {
		encoding = currentCharacterSetECI.GetCharset()
	}

	dec := encoding.NewDecoder()
	result, _, e := transform.Append(dec, result, readBytes)
	if e != nil {
		return result, byteSegments, model.WrapFormatException(e)
	}

	byteSegments = append(byteSegments, readBytes)
	return result, byteSegments, nil
}

func toAlphaNumericChar(value int) (byte, error) {
	if value >= len(alphanumericChars) {
		return 0, model.NewFormatException("%v >= len(ALPHANUMERIC_CHARS)", value)
	}
	return alphanumericChars[value], nil
}

func decodeAlphanumericSegment(bits *codec.BitSource, result []byte, count int, fc1InEffect bool) ([]byte, error) {

	start := len(result)
	for count > 1 {
		nextTwoCharsBits, e := bits.ReadBits(11)
		if e != nil {
			return result, model.WrapFormatException(e)
		}
		char, e := toAlphaNumericChar(nextTwoCharsBits / 45)
		if e != nil {
			return result, model.WrapFormatException(e)
		}
		result = append(result, char)
		char, _ = toAlphaNumericChar(nextTwoCharsBits % 45)
		result = append(result, char)
		count -= 2
	}
	if count == 1 {

		nextCharBits, e := bits.ReadBits(6)
		if e != nil {
			return result, model.WrapFormatException(e)
		}
		char, e := toAlphaNumericChar(nextCharBits)
		if e != nil {
			return result, model.WrapFormatException(e)
		}
		result = append(result, char)
	}

	if fc1InEffect {

		for i := start; i < len(result); i++ {
			if result[i] == '%' {
				if i < len(result)-1 && result[i+1] == '%' {

					result = append(result[:i], result[i+1:]...)
				} else {

					result[i] = byte(0x1D)
				}
			}
		}
	}
	return result, nil
}

func decodeNumericSegment(bits *codec.BitSource, result []byte, count int) ([]byte, error) {

	for count >= 3 {

		threeDigitsBits, e := bits.ReadBits(10)
		if e != nil {
			return result, model.WrapFormatException(e)
		}
		if threeDigitsBits >= 1000 {
			return result, model.NewFormatException("threeDigitalBits = %v", threeDigitsBits)
		}
		result = append(result, byte('0'+(threeDigitsBits/100)))
		result = append(result, byte('0'+((threeDigitsBits/10)%10)))
		result = append(result, byte('0'+(threeDigitsBits%10)))
		count -= 3
	}
	if count == 2 {

		twoDigitsBits, e := bits.ReadBits(7)
		if e != nil {
			return result, model.WrapFormatException(e)
		}
		if twoDigitsBits >= 100 {
			return result, model.NewFormatException("twoDigitsBits = %v", twoDigitsBits)
		}
		result = append(result, byte('0'+(twoDigitsBits/10)))
		result = append(result, byte('0'+(twoDigitsBits%10)))
	} else if count == 1 {

		digitBits, e := bits.ReadBits(4)
		if e != nil {
			return result, model.WrapFormatException(e)
		}
		if digitBits >= 10 {
			return result, model.NewFormatException("digitBits = %v", digitBits)
		}
		result = append(result, byte('0'+digitBits))
	}
	return result, nil
}

func parseECIValue(bits *codec.BitSource) (int, error) {
	firstByte, e := bits.ReadBits(8)
	if e != nil {
		return -1, model.WrapFormatException(e)
	}
	if (firstByte & 0x80) == 0 {

		return firstByte & 0x7F, nil
	}
	if (firstByte & 0xC0) == 0x80 {

		secondByte, e := bits.ReadBits(8)
		if e != nil {
			return -1, model.WrapFormatException(e)
		}
		return ((firstByte & 0x3F) << 8) | secondByte, nil
	}
	if (firstByte & 0xE0) == 0xC0 {

		secondThirdBytes, e := bits.ReadBits(16)
		if e != nil {
			return -1, model.WrapFormatException(e)
		}
		return ((firstByte & 0x1F) << 16) | secondThirdBytes, nil
	}
	return -1, model.NewFormatException()
}

type DataBlock struct {
	numDataCodewords int
	codewords        []byte
}

func NewDataBlock(numDataCodewords int, codewords []byte) *DataBlock {
	return &DataBlock{
		numDataCodewords: numDataCodewords,
		codewords:        codewords,
	}
}

func getDataBlocks(rawCodewords []byte, version *Version, ecLevel ErrorCorrectionLevel) ([]*DataBlock, error) {
	if len(rawCodewords) != version.GetTotalCodewords() {
		return nil, errors.Errorf(
			"IllegalArgumentException: len(rawCodewords)=%v, totalCodewords=%v",
			len(rawCodewords), version.GetTotalCodewords())
	}

	ecBlocks := version.GetECBlocksForLevel(ecLevel)

	totalBlocks := 0
	ecBlockArray := ecBlocks.GetECBlocks()
	for _, ecBlock := range ecBlockArray {
		totalBlocks += ecBlock.GetCount()
	}

	result := make([]*DataBlock, totalBlocks)
	numResultBlocks := 0
	for _, ecBlock := range ecBlockArray {
		for i := 0; i < ecBlock.GetCount(); i++ {
			numDataCodewords := ecBlock.GetDataCodewords()
			numBlockCodewords := ecBlocks.GetECCodewordsPerBlock() + numDataCodewords
			result[numResultBlocks] = NewDataBlock(numDataCodewords, make([]byte, numBlockCodewords))
			numResultBlocks++
		}
	}

	shorterBlocksTotalCodewords := len(result[0].codewords)
	longerBlocksStartAt := len(result) - 1
	for longerBlocksStartAt >= 0 {
		numCodewords := len(result[longerBlocksStartAt].codewords)
		if numCodewords == shorterBlocksTotalCodewords {
			break
		}
		longerBlocksStartAt--
	}
	longerBlocksStartAt++

	shorterBlocksNumDataCodewords := shorterBlocksTotalCodewords - ecBlocks.GetECCodewordsPerBlock()

	rawCodewordsOffset := 0
	for i := 0; i < shorterBlocksNumDataCodewords; i++ {
		for j := 0; j < numResultBlocks; j++ {
			result[j].codewords[i] = rawCodewords[rawCodewordsOffset]
			rawCodewordsOffset++
		}
	}

	for j := longerBlocksStartAt; j < numResultBlocks; j++ {
		result[j].codewords[shorterBlocksNumDataCodewords] = rawCodewords[rawCodewordsOffset]
		rawCodewordsOffset++
	}

	max := len(result[0].codewords)
	for i := shorterBlocksNumDataCodewords; i < max; i++ {
		for j := 0; j < numResultBlocks; j++ {
			iOffset := i
			if j >= longerBlocksStartAt {
				iOffset = i + 1
			}
			result[j].codewords[iOffset] = rawCodewords[rawCodewordsOffset]
			rawCodewordsOffset++
		}
	}
	return result, nil
}

func (this *DataBlock) GetNumDataCodewords() int {
	return this.numDataCodewords
}

func (this *DataBlock) GetCodewords() []byte {
	return this.codewords
}

var DataMaskValues = []DataMask{

	{
		func(i, j int) bool {
			return ((i + j) & 0x01) == 0
		},
	},

	{
		func(i, j int) bool {
			return (i & 0x01) == 0
		},
	},

	{
		func(i, j int) bool {
			return j%3 == 0
		},
	},

	{
		func(i, j int) bool {
			return (i+j)%3 == 0
		},
	},

	{
		func(i, j int) bool {
			return (((i / 2) + (j / 3)) & 0x01) == 0
		},
	},

	{
		func(i, j int) bool {
			return (i*j)%6 == 0
		},
	},

	{
		func(i, j int) bool {
			return ((i * j) % 6) < 3
		},
	},

	{
		func(i, j int) bool {
			return ((i + j + ((i * j) % 3)) & 0x01) == 0
		},
	},
}

type DataMask struct {
	isMasked func(i, j int) bool
}

func (this DataMask) UnmaskBitMatrix(bits *model.BitMatrix, dimension int) {
	for i := 0; i < dimension; i++ {
		for j := 0; j < dimension; j++ {
			if this.isMasked(i, j) {
				bits.Flip(j, i)
			}
		}
	}
}

type ErrorCorrectionLevel int

func ECLevelForBits(bits uint) (ErrorCorrectionLevel, error) {
	switch bits {
	case 0:
		return ECLevelM, nil
	case 1:
		return ECLevelL, nil
	case 2:
		return ECLevelH, nil
	case 3:
		return ECLevelQ, nil
	}
	return -1, errors.New("IllegalArgumentException")
}

func (e ErrorCorrectionLevel) GetBits() int {
	return int(e)
}

func (e ErrorCorrectionLevel) String() string {
	switch e {
	case ECLevelM:
		return "M"
	case ECLevelL:
		return "L"
	case ECLevelH:
		return "H"
	case ECLevelQ:
		return "Q"
	}
	return ""
}

func ParseECLevel(s string) (ErrorCorrectionLevel, error) {
	switch s {
	case "M":
		return ECLevelM, nil
	case "L":
		return ECLevelL, nil
	case "H":
		return ECLevelH, nil
	case "Q":
		return ECLevelQ, nil
	default:
		return -1, errors.Errorf("IllegalArgumentException: ErrorCorrectionLevel %v", s)
	}
}

var formatInfoMaskQR = uint(0x5412)

var formatInfoDecodeLookup = [][]uint{
	{0x5412, 0x00},
	{0x5125, 0x01},
	{0x5E7C, 0x02},
	{0x5B4B, 0x03},
	{0x45F9, 0x04},
	{0x40CE, 0x05},
	{0x4F97, 0x06},
	{0x4AA0, 0x07},
	{0x77C4, 0x08},
	{0x72F3, 0x09},
	{0x7DAA, 0x0A},
	{0x789D, 0x0B},
	{0x662F, 0x0C},
	{0x6318, 0x0D},
	{0x6C41, 0x0E},
	{0x6976, 0x0F},
	{0x1689, 0x10},
	{0x13BE, 0x11},
	{0x1CE7, 0x12},
	{0x19D0, 0x13},
	{0x0762, 0x14},
	{0x0255, 0x15},
	{0x0D0C, 0x16},
	{0x083B, 0x17},
	{0x355F, 0x18},
	{0x3068, 0x19},
	{0x3F31, 0x1A},
	{0x3A06, 0x1B},
	{0x24B4, 0x1C},
	{0x2183, 0x1D},
	{0x2EDA, 0x1E},
	{0x2BED, 0x1F},
}

type FormatInformation struct {
	errorCorrectionLevel ErrorCorrectionLevel
	dataMask             byte
}

func newFormatInformation(formatInfo uint) *FormatInformation {
	errorCorrectionLevel, _ := ECLevelForBits((formatInfo >> 3) & 0x03)
	return &FormatInformation{
		errorCorrectionLevel,
		byte(formatInfo & 0x07),
	}
}

func numBitsDiffering(a, b uint) int {
	return bits.OnesCount(a ^ b)
}

func decodeFormatInformation(maskedFormatInfo1, maskedFormatInfo2 uint) *FormatInformation {
	formatInfo := doDecodeFormatInformation(maskedFormatInfo1, maskedFormatInfo2)
	if formatInfo != nil {
		return formatInfo
	}
	return doDecodeFormatInformation(
		maskedFormatInfo1^formatInfoMaskQR, maskedFormatInfo2^formatInfoMaskQR)
}

func doDecodeFormatInformation(maskedFormatInfo1, maskedFormatInfo2 uint) *FormatInformation {
	bestDifference := math.MaxInt32
	bestFormatInfo := uint(0)
	for _, decodeInfo := range formatInfoDecodeLookup {
		targetInfo := decodeInfo[0]
		if targetInfo == maskedFormatInfo1 || targetInfo == maskedFormatInfo2 {
			return newFormatInformation(decodeInfo[1])
		}
		bitsDifference := numBitsDiffering(maskedFormatInfo1, targetInfo)
		if bitsDifference < bestDifference {
			bestFormatInfo = decodeInfo[1]
			bestDifference = bitsDifference
		}
		if maskedFormatInfo1 != maskedFormatInfo2 {
			bitsDifference = numBitsDiffering(maskedFormatInfo2, targetInfo)
			if bitsDifference < bestDifference {
				bestFormatInfo = decodeInfo[1]
				bestDifference = bitsDifference
			}
		}
	}
	if bestDifference <= 3 {
		return newFormatInformation(bestFormatInfo)
	}
	return nil
}

func (f *FormatInformation) GetErrorCorrectionLevel() ErrorCorrectionLevel {
	return f.errorCorrectionLevel
}

func (f *FormatInformation) GetDataMask() byte {
	return f.dataMask
}

type DecoderMetaData struct {
	mirrored bool
}

func NewDecoderMetaData(mirrored bool) *DecoderMetaData {
	return &DecoderMetaData{mirrored}
}

func (this *DecoderMetaData) IsMirrored() bool {
	return this.mirrored
}

func (this *DecoderMetaData) ApplyMirroredCorrection(points []model.ResultPoint) {
	if !this.mirrored || len(points) < 3 {
		return
	}
	points[0], points[2] = points[2], points[0]
}

type Detector struct {
	image               *model.BitMatrix
	resultPointCallback model.ResultPointCallback
}

func NewDetector(image *model.BitMatrix) *Detector {
	return &Detector{image, nil}
}

func (this *Detector) GetImage() *model.BitMatrix {
	return this.image
}

func (this *Detector) GetResultPointCallback() model.ResultPointCallback {
	return this.resultPointCallback
}

func (this *Detector) DetectWithoutHints() (*codec.DetectorResult, error) {
	return this.Detect(nil)
}

func (this *Detector) Detect(hints model.DecodeHints) (*codec.DetectorResult, error) {
	var callback model.ResultPointCallback
	if hints != nil {
		if cb, ok := hints[model.DecodeHintNeedResultPointCallback]; ok {
			callback, _ = cb.(model.ResultPointCallback)
		}
	}

	finder := NewFinderPatternFinder(this.image, callback)
	info, e := finder.Find(hints)
	if e != nil {
		return nil, e
	}

	det := &Detector{image: this.image, resultPointCallback: callback}
	return det.ProcessFinderPatternInfo(info)
}

func (this *Detector) ProcessFinderPatternInfo(info *FinderPatternInfo) (*codec.DetectorResult, error) {
	topLeft := info.GetTopLeft()
	topRight := info.GetTopRight()
	bottomLeft := info.GetBottomLeft()

	moduleSize := this.calculateModuleSize(topLeft, topRight, bottomLeft)
	if moduleSize < 1.0 {
		return nil, model.NewNotFoundException("moduleSize = %v", moduleSize)
	}
	dimension, e := this.computeDimension(topLeft, topRight, bottomLeft, moduleSize)
	if e != nil {
		return nil, e
	}
	provisionalVersion, e := GetProvisionalVersionForDimension(dimension)
	if e != nil {
		return nil, model.WrapFormatException(e)
	}
	modulesBetweenFPCenters := provisionalVersion.GetDimensionForVersion() - 7

	var alignmentPattern *AlignmentPattern

	if len(provisionalVersion.GetAlignmentPatternCenters()) > 0 {

		bottomRightX := topRight.GetX() - topLeft.GetX() + bottomLeft.GetX()
		bottomRightY := topRight.GetY() - topLeft.GetY() + bottomLeft.GetY()

		correctionToTopLeft := 1.0 - 3.0/float64(modulesBetweenFPCenters)
		estAlignmentX := int(topLeft.GetX() + correctionToTopLeft*(bottomRightX-topLeft.GetX()))
		estAlignmentY := int(topLeft.GetY() + correctionToTopLeft*(bottomRightY-topLeft.GetY()))

		for i := 4; i <= 16; i <<= 1 {
			alignmentPattern, e = this.findAlignmentInRegion(moduleSize,
				estAlignmentX,
				estAlignmentY,
				float64(i))
			if e == nil {
				break
			} else if _, ok := e.(model.NotFoundException); !ok {
				return nil, e
			}
		}

	}

	transform := createTransform(topLeft, topRight, bottomLeft, alignmentPattern, dimension)

	bits, e := sampleGrid(this.image, transform, dimension)
	if e != nil {
		return nil, model.WrapNotFoundException(e)
	}

	var points []model.ResultPoint
	if alignmentPattern == nil {
		points = []model.ResultPoint{bottomLeft, topLeft, topRight}
	} else {
		points = []model.ResultPoint{bottomLeft, topLeft, topRight, alignmentPattern}
	}
	return codec.NewDetectorResult(bits, points), nil
}

func createTransform(topLeft, topRight, bottomLeft model.ResultPoint, alignmentPattern *AlignmentPattern, dimension int) *codec.PerspectiveTransform {
	dimMinusThree := float64(dimension) - 3.5
	var bottomRightX float64
	var bottomRightY float64
	var sourceBottomRightX float64
	var sourceBottomRightY float64
	if alignmentPattern != nil {
		bottomRightX = alignmentPattern.GetX()
		bottomRightY = alignmentPattern.GetY()
		sourceBottomRightX = dimMinusThree - 3.0
		sourceBottomRightY = sourceBottomRightX
	} else {

		bottomRightX = (topRight.GetX() - topLeft.GetX()) + bottomLeft.GetX()
		bottomRightY = (topRight.GetY() - topLeft.GetY()) + bottomLeft.GetY()
		sourceBottomRightX = dimMinusThree
		sourceBottomRightY = dimMinusThree
	}

	return codec.QuadrilateralToQuadrilateral(
		3.5,
		3.5,
		dimMinusThree,
		3.5,
		sourceBottomRightX,
		sourceBottomRightY,
		3.5,
		dimMinusThree,
		topLeft.GetX(),
		topLeft.GetY(),
		topRight.GetX(),
		topRight.GetY(),
		bottomRightX,
		bottomRightY,
		bottomLeft.GetX(),
		bottomLeft.GetY())
}

func sampleGrid(image *model.BitMatrix, transform *codec.PerspectiveTransform, dimension int) (*model.BitMatrix, error) {
	sampler := codec.GetGridSampler()
	return sampler.SampleGridWithTransform(image, dimension, dimension, transform)
}

func (this *Detector) computeDimension(topLeft, topRight, bottomLeft model.ResultPoint, moduleSize float64) (int, error) {
	tltrCentersDimension := codec.Round(model.Distance(topLeft, topRight) / moduleSize)
	tlblCentersDimension := codec.Round(model.Distance(topLeft, bottomLeft) / moduleSize)
	dimension := ((tltrCentersDimension + tlblCentersDimension) / 2) + 7
	switch dimension % 4 {
	default:
		break
	case 0:
		dimension++
		break
	case 2:
		dimension--
		break
	case 3:
		return 0, model.NewNotFoundException("dimension = %v", dimension)
	}
	return dimension, nil
}

func (this *Detector) calculateModuleSize(topLeft, topRight, bottomLeft model.ResultPoint) float64 {

	return (this.calculateModuleSizeOneWay(topLeft, topRight) +
		this.calculateModuleSizeOneWay(topLeft, bottomLeft)) / 2
}

func (this *Detector) calculateModuleSizeOneWay(pattern, otherPattern model.ResultPoint) float64 {
	moduleSizeEst1 := this.sizeOfBlackWhiteBlackRunBothWays(int(pattern.GetX()),
		int(pattern.GetY()),
		int(otherPattern.GetX()),
		int(otherPattern.GetY()))
	moduleSizeEst2 := this.sizeOfBlackWhiteBlackRunBothWays(int(otherPattern.GetX()),
		int(otherPattern.GetY()),
		int(pattern.GetX()),
		int(pattern.GetY()))
	if math.IsNaN(moduleSizeEst1) {
		return moduleSizeEst2 / 7.0
	}
	if math.IsNaN(moduleSizeEst2) {
		return moduleSizeEst1 / 7.0
	}

	return (moduleSizeEst1 + moduleSizeEst2) / 14.0
}

func (this *Detector) sizeOfBlackWhiteBlackRunBothWays(fromX, fromY, toX, toY int) float64 {

	result := this.sizeOfBlackWhiteBlackRun(fromX, fromY, toX, toY)

	scale := float64(1.0)
	otherToX := fromX - (toX - fromX)
	if otherToX < 0 {
		scale = float64(fromX) / float64(fromX-otherToX)
		otherToX = 0
	} else if otherToX >= this.image.GetWidth() {
		scale = float64(this.image.GetWidth()-1-fromX) / float64(otherToX-fromX)
		otherToX = this.image.GetWidth() - 1
	}
	otherToY := int(float64(fromY) - float64(toY-fromY)*scale)

	scale = 1.0
	if otherToY < 0 {
		scale = float64(fromY) / float64(fromY-otherToY)
		otherToY = 0
	} else if otherToY >= this.image.GetHeight() {
		scale = float64(this.image.GetHeight()-1-fromY) / float64(otherToY-fromY)
		otherToY = this.image.GetHeight() - 1
	}
	otherToX = int(float64(fromX) + float64(otherToX-fromX)*scale)

	result += this.sizeOfBlackWhiteBlackRun(fromX, fromY, otherToX, otherToY)

	return result - 1.0
}

func (this *Detector) sizeOfBlackWhiteBlackRun(fromX, fromY, toX, toY int) float64 {

	steep := false
	dx := toX - fromX
	if dx < 0 {
		dx = -dx
	}
	dy := toY - fromY
	if dy < 0 {
		dy = -dy
	}
	if dy > dx {
		steep = true
		fromX, fromY = fromY, fromX
		toX, toY = toY, toX
		dx, dy = dy, dx
	}

	error := -dx / 2
	xstep := 1
	if fromX >= toX {
		xstep = -1
	}
	ystep := 1
	if fromY >= toY {
		ystep = -1
	}

	state := 0

	xLimit := toX + xstep
	for x, y := fromX, fromY; x != xLimit; x += xstep {
		realX := x
		realY := y
		if steep {
			realX = y
			realY = x
		}

		if (state == 1) == this.image.Get(realX, realY) {
			if state == 2 {
				return codec.DistanceInt(x, y, fromX, fromY)
			}
			state++
		}

		error += dy
		if error > 0 {
			if y == toY {
				break
			}
			y += ystep
			error -= dx
		}
	}

	if state == 2 {
		return codec.DistanceInt(toX+xstep, toY, fromX, fromY)
	}

	return math.NaN()
}

func (this *Detector) findAlignmentInRegion(overallEstModuleSize float64, estAlignmentX, estAlignmentY int, allowanceFactor float64) (*AlignmentPattern, error) {

	allowance := int(allowanceFactor * overallEstModuleSize)
	alignmentAreaLeftX := estAlignmentX - allowance
	if alignmentAreaLeftX < 0 {
		alignmentAreaLeftX = 0
	}
	alignmentAreaRightX := estAlignmentX + allowance
	if a := this.image.GetWidth() - 1; a < alignmentAreaRightX {
		alignmentAreaRightX = a
	}
	if x := float64(alignmentAreaRightX - alignmentAreaLeftX); x < overallEstModuleSize*3 {
		return nil, model.NewNotFoundException("x = %v, moduleSize = %v", x, overallEstModuleSize)
	}

	alignmentAreaTopY := estAlignmentY - allowance
	if alignmentAreaTopY < 0 {
		alignmentAreaTopY = 0
	}
	alignmentAreaBottomY := estAlignmentY + allowance
	if a := this.image.GetHeight() - 1; a < alignmentAreaBottomY {
		alignmentAreaBottomY = a
	}

	if y := float64(alignmentAreaBottomY - alignmentAreaTopY); y < overallEstModuleSize*3 {
		return nil, model.NewNotFoundException("y = %v, moduleSize = %v", y, overallEstModuleSize)
	}

	alignmentFinder := NewAlignmentPatternFinder(
		this.image,
		alignmentAreaLeftX,
		alignmentAreaTopY,
		alignmentAreaRightX-alignmentAreaLeftX,
		alignmentAreaBottomY-alignmentAreaTopY,
		overallEstModuleSize,
		this.resultPointCallback)
	return alignmentFinder.Find()
}

type FinderPattern struct {
	x                   float64
	y                   float64
	estimatedModuleSize float64
	count               int
}

func NewFinderPattern1(posX, posY, estimatedModuleSize float64) *FinderPattern {
	return NewFinderPattern(posX, posY, estimatedModuleSize, 1)
}

func NewFinderPattern(posX, posY, estimatedModuleSize float64, count int) *FinderPattern {
	return &FinderPattern{
		x:                   posX,
		y:                   posY,
		estimatedModuleSize: estimatedModuleSize,
		count:               count,
	}
}

func (f *FinderPattern) GetX() float64 {
	return f.x
}

func (f *FinderPattern) GetY() float64 {
	return f.y
}

func (f *FinderPattern) GetEstimatedModuleSize() float64 {
	return f.estimatedModuleSize
}

func (f *FinderPattern) GetCount() int {
	return f.count
}

func (f *FinderPattern) AboutEquals(moduleSize, i, j float64) bool {
	if math.Abs(i-f.y) <= moduleSize && math.Abs(j-f.x) <= moduleSize {
		moduleSizeDiff := math.Abs(moduleSize - f.estimatedModuleSize)
		return moduleSizeDiff <= 1.0 || moduleSizeDiff <= f.estimatedModuleSize
	}
	return false
}

// CombineEstimate folds a new sighting into f and returns f; the caller replaces its slot.
func (f *FinderPattern) CombineEstimate(i, j, newModuleSize float64) *FinderPattern {
	combinedCount := float64(f.count + 1)
	f.x = (float64(f.count)*f.x + j) / combinedCount
	f.y = (float64(f.count)*f.y + i) / combinedCount
	f.estimatedModuleSize = (float64(f.count)*f.estimatedModuleSize + newModuleSize) / combinedCount
	f.count++
	return f
}

type FinderPatternFinder struct {
	image                *model.BitMatrix
	possibleCenters      []*FinderPattern
	hasSkipped           bool
	crossCheckStateCount []int
	resultPointCallback  model.ResultPointCallback
}

func NewFinderPatternFinder(image *model.BitMatrix, resultPointCallback model.ResultPointCallback) *FinderPatternFinder {
	return &FinderPatternFinder{
		image:                image,
		possibleCenters:      make([]*FinderPattern, 0),
		crossCheckStateCount: make([]int, 5),
		resultPointCallback:  resultPointCallback,
	}
}

func (f *FinderPatternFinder) GetImage() *model.BitMatrix {
	return f.image
}

func (f *FinderPatternFinder) GetPossibleCenters() []*FinderPattern {
	return f.possibleCenters
}

func (f *FinderPatternFinder) Find(hints model.DecodeHints) (*FinderPatternInfo, model.NotFoundException) {
	_, tryHarder := hints[model.DecodeHintTryHarder]
	image := f.image
	maxI := image.GetHeight()
	maxJ := image.GetWidth()

	iSkip := (3 * maxI) / (4 * finderPatternFinderMaxModules)
	if iSkip < finderPatternFinderMinSkip || tryHarder {
		iSkip = finderPatternFinderMinSkip
	}

	done := false
	stateCount := make([]int, 5)
	rowArray := model.NewBitArray(maxJ)
	for i := iSkip - 1; i < maxI && !done; i += iSkip {
		row := image.GetRow(i, rowArray)
		doClearCounts(stateCount)
		currentState := 0
		// Whole black/white runs are consumed at once; this mirrors the per-pixel state
		// machine of the reference implementation exactly.
		for j := 0; j < maxJ; {
			if row.Get(j) {
				end := row.GetNextUnset(j)
				if currentState&1 == 1 {
					currentState++
				}
				stateCount[currentState] += end - j
				j = end
				continue
			}
			end := row.GetNextSet(j)
			white := end - j
			switch {
			case currentState&1 == 1:
				stateCount[currentState] += white
			case currentState != 4:
				currentState++
				stateCount[currentState] += white
			default:
				// The first white pixel at j closes a 1:1:3:1:1 candidate.
				confirmed := foundPatternCross(stateCount) && f.HandlePossibleCenter(stateCount, i, j)
				if !confirmed {
					doShiftCounts2(stateCount)
					currentState = 3
					stateCount[3] += white - 1
					break
				}
				iSkip = 2
				skipRow := false
				if f.hasSkipped {
					done = f.HaveMultiplyConfirmedCenters()
				} else {
					rowSkip := f.FindRowSkip()
					if rowSkip > stateCount[2] {
						i += rowSkip - stateCount[2] - iSkip
						skipRow = true
					}
				}
				currentState = 0
				doClearCounts(stateCount)
				if skipRow {
					j = maxJ
					continue
				}
				// The pixel at j itself is dropped; the rest of the run restarts counting.
				if white > 1 {
					currentState = 1
					stateCount[1] = white - 1
				}
			}
			j = end
		}
		if foundPatternCross(stateCount) {
			confirmed := f.HandlePossibleCenter(stateCount, i, maxJ)
			if confirmed {
				iSkip = stateCount[0]
				if f.hasSkipped {
					done = f.HaveMultiplyConfirmedCenters()
				}
			}
		}
	}

	fps, e := f.SelectBestPatterns()
	if e != nil {
		return nil, e
	}

	bl, tl, tr := model.OrderBestPatterns(fps[0], fps[1], fps[2])
	info := NewFinderPatternInfo(bl.(*FinderPattern), tl.(*FinderPattern), tr.(*FinderPattern))
	return info, nil
}

func finderPatternCenterFromEnd(stateCount []int, end int) float64 {
	return float64(end-stateCount[4]-stateCount[3]) - float64(stateCount[2])/2
}

func foundPatternCross(stateCount []int) bool {
	totalModuleSize := 0
	for i := 0; i < 5; i++ {
		count := stateCount[i]
		if count == 0 {
			return false
		}
		totalModuleSize += count
	}
	if totalModuleSize < 7 {
		return false
	}
	moduleSize := float64(totalModuleSize) / 7.0
	maxVariance := moduleSize / 2.0
	return math.Abs(moduleSize-float64(stateCount[0])) < maxVariance &&
		math.Abs(moduleSize-float64(stateCount[1])) < maxVariance &&
		math.Abs(3.0*moduleSize-float64(stateCount[2])) < 3*maxVariance &&
		math.Abs(moduleSize-float64(stateCount[3])) < maxVariance &&
		math.Abs(moduleSize-float64(stateCount[4])) < maxVariance
}

func foundPatternDiagonal(stateCount []int) bool {
	totalModuleSize := 0
	for i := 0; i < 5; i++ {
		count := stateCount[i]
		if count == 0 {
			return false
		}
		totalModuleSize += count
	}
	if totalModuleSize < 7 {
		return false
	}
	moduleSize := float64(totalModuleSize) / 7.0
	maxVariance := moduleSize / 1.333
	return math.Abs(moduleSize-float64(stateCount[0])) < maxVariance &&
		math.Abs(moduleSize-float64(stateCount[1])) < maxVariance &&
		math.Abs(3.0*moduleSize-float64(stateCount[2])) < 3*maxVariance &&
		math.Abs(moduleSize-float64(stateCount[3])) < maxVariance &&
		math.Abs(moduleSize-float64(stateCount[4])) < maxVariance
}

func (f *FinderPatternFinder) GetCrossCheckStateCount() []int {
	doClearCounts(f.crossCheckStateCount)
	return f.crossCheckStateCount
}

func shiftCounts2(stateCount []int) {
	doShiftCounts2(stateCount)
}

func doClearCounts(counts []int) {
	for x := 0; x < len(counts); x++ {
		counts[x] = 0
	}
}

func doShiftCounts2(stateCount []int) {
	stateCount[0] = stateCount[2]
	stateCount[1] = stateCount[3]
	stateCount[2] = stateCount[4]
	stateCount[3] = 1
	stateCount[4] = 0
}

func (f *FinderPatternFinder) crossCheckDiagonal(centerI, centerJ int) bool {
	stateCount := f.GetCrossCheckStateCount()
	image := f.image

	i := 0
	for centerI >= i && centerJ >= i && image.Get(centerJ-i, centerI-i) {
		stateCount[2]++
		i++
	}
	if stateCount[2] == 0 {
		return false
	}

	for centerI >= i && centerJ >= i && !image.Get(centerJ-i, centerI-i) {
		stateCount[1]++
		i++
	}
	if stateCount[1] == 0 {
		return false
	}

	for centerI >= i && centerJ >= i && image.Get(centerJ-i, centerI-i) {
		stateCount[0]++
		i++
	}
	if stateCount[0] == 0 {
		return false
	}

	maxI := image.GetHeight()
	maxJ := image.GetWidth()

	i = 1
	for centerI+i < maxI && centerJ+i < maxJ && image.Get(centerJ+i, centerI+i) {
		stateCount[2]++
		i++
	}
	for centerI+i < maxI && centerJ+i < maxJ && !image.Get(centerJ+i, centerI+i) {
		stateCount[3]++
		i++
	}
	if stateCount[3] == 0 {
		return false
	}

	for centerI+i < maxI && centerJ+i < maxJ && image.Get(centerJ+i, centerI+i) {
		stateCount[4]++
		i++
	}
	if stateCount[4] == 0 {
		return false
	}

	return foundPatternDiagonal(stateCount)
}

func (f *FinderPatternFinder) CrossCheckVertical(startI, centerJ, maxCount, originalStateCountTotal int) float64 {
	image := f.image

	maxI := image.GetHeight()
	stateCount := f.GetCrossCheckStateCount()

	i := startI

	for i >= 0 && image.Get(centerJ, i) {
		stateCount[2]++
		i--
	}
	if i < 0 {
		return math.NaN()
	}
	for i >= 0 && !image.Get(centerJ, i) && stateCount[1] <= maxCount {
		stateCount[1]++
		i--
	}

	if i < 0 || stateCount[1] > maxCount {
		return math.NaN()
	}
	for i >= 0 && image.Get(centerJ, i) && stateCount[0] <= maxCount {
		stateCount[0]++
		i--
	}
	if stateCount[0] > maxCount {
		return math.NaN()
	}

	i = startI + 1
	for i < maxI && image.Get(centerJ, i) {
		stateCount[2]++
		i++
	}
	if i == maxI {
		return math.NaN()
	}
	for i < maxI && !image.Get(centerJ, i) && stateCount[3] < maxCount {
		stateCount[3]++
		i++
	}
	if i == maxI || stateCount[3] >= maxCount {
		return math.NaN()
	}
	for i < maxI && image.Get(centerJ, i) && stateCount[4] < maxCount {
		stateCount[4]++
		i++
	}
	if stateCount[4] >= maxCount {
		return math.NaN()
	}

	stateCountTotal := stateCount[0] + stateCount[1] + stateCount[2] + stateCount[3] + stateCount[4]
	if 5*math.Abs(float64(stateCountTotal-originalStateCountTotal)) >= float64(2*originalStateCountTotal) {
		return math.NaN()
	}

	if foundPatternCross(stateCount) {
		return finderPatternCenterFromEnd(stateCount, i)
	}
	return math.NaN()
}

func (f *FinderPatternFinder) CrossCheckHorizontal(startJ, centerI, maxCount, originalStateCountTotal int) float64 {
	image := f.image

	maxJ := image.GetWidth()
	stateCount := f.GetCrossCheckStateCount()

	j := startJ
	for j >= 0 && image.Get(j, centerI) {
		stateCount[2]++
		j--
	}
	if j < 0 {
		return math.NaN()
	}
	for j >= 0 && !image.Get(j, centerI) && stateCount[1] <= maxCount {
		stateCount[1]++
		j--
	}
	if j < 0 || stateCount[1] > maxCount {
		return math.NaN()
	}
	for j >= 0 && image.Get(j, centerI) && stateCount[0] <= maxCount {
		stateCount[0]++
		j--
	}
	if stateCount[0] > maxCount {
		return math.NaN()
	}

	j = startJ + 1
	for j < maxJ && image.Get(j, centerI) {
		stateCount[2]++
		j++
	}
	if j == maxJ {
		return math.NaN()
	}
	for j < maxJ && !image.Get(j, centerI) && stateCount[3] < maxCount {
		stateCount[3]++
		j++
	}
	if j == maxJ || stateCount[3] >= maxCount {
		return math.NaN()
	}
	for j < maxJ && image.Get(j, centerI) && stateCount[4] < maxCount {
		stateCount[4]++
		j++
	}
	if stateCount[4] >= maxCount {
		return math.NaN()
	}

	stateCountTotal := stateCount[0] + stateCount[1] + stateCount[2] + stateCount[3] + stateCount[4]
	if 5*math.Abs(float64(stateCountTotal-originalStateCountTotal)) >= float64(originalStateCountTotal) {
		return math.NaN()
	}

	if foundPatternCross(stateCount) {
		return finderPatternCenterFromEnd(stateCount, j)
	}
	return math.NaN()
}

func (f *FinderPatternFinder) HandlePossibleCenterWithPureBarcode(stateCount []int, i, j int, pureBarcode bool) bool {
	return f.HandlePossibleCenter(stateCount, i, j)
}

func (f *FinderPatternFinder) HandlePossibleCenter(stateCount []int, i, j int) bool {
	stateCountTotal := stateCount[0] + stateCount[1] + stateCount[2] + stateCount[3] + stateCount[4]
	centerJ := finderPatternCenterFromEnd(stateCount, j)

	centerI := f.CrossCheckVertical(i, int(centerJ), stateCount[2], stateCountTotal)
	if !math.IsNaN(centerI) {
		centerJ = f.CrossCheckHorizontal(int(centerJ), int(centerI), stateCount[2], stateCountTotal)
		if !math.IsNaN(centerJ) && f.crossCheckDiagonal(int(centerI), int(centerJ)) {
			estimatedModuleSize := float64(stateCountTotal) / 7.0
			found := false
			for index := 0; index < len(f.possibleCenters); index++ {
				center := f.possibleCenters[index]

				if center.AboutEquals(estimatedModuleSize, centerI, centerJ) {
					f.possibleCenters[index] = center.CombineEstimate(centerI, centerJ, estimatedModuleSize)
					found = true
					break
				}
			}
			if !found {
				point := NewFinderPattern1(centerJ, centerI, estimatedModuleSize)
				f.possibleCenters = append(f.possibleCenters, point)
				if f.resultPointCallback != nil {
					f.resultPointCallback(point)
				}
			}
			return true
		}
	}
	return false
}

func (f *FinderPatternFinder) FindRowSkip() int {
	if len(f.possibleCenters) <= 1 {
		return 0
	}
	var firstConfirmedCenter *FinderPattern
	for _, center := range f.possibleCenters {
		if center.GetCount() >= finderPatternFinderCenterQuorum {
			if firstConfirmedCenter == nil {
				firstConfirmedCenter = center
			} else {
				f.hasSkipped = true
				return int((math.Abs(firstConfirmedCenter.GetX()-center.GetX()) -
					math.Abs(firstConfirmedCenter.GetY()-center.GetY())) / 2)
			}
		}
	}
	return 0
}

func (f *FinderPatternFinder) HaveMultiplyConfirmedCenters() bool {
	confirmedCount := 0
	totalModuleSize := 0.0
	max := len(f.possibleCenters)
	for _, pattern := range f.possibleCenters {
		if pattern.GetCount() >= finderPatternFinderCenterQuorum {
			confirmedCount++
			totalModuleSize += pattern.GetEstimatedModuleSize()
		}
	}
	if confirmedCount < 3 {
		return false
	}

	average := totalModuleSize / float64(max)
	totalDeviation := 0.0
	for _, pattern := range f.possibleCenters {
		totalDeviation += math.Abs(pattern.GetEstimatedModuleSize() - average)
	}
	return totalDeviation <= 0.05*totalModuleSize
}

func squaredDistance(a, b *FinderPattern) float64 {
	x := a.GetX() - b.GetX()
	y := a.GetY() - b.GetY()
	return x*x + y*y
}

func (f *FinderPatternFinder) SelectBestPatterns() ([]*FinderPattern, model.NotFoundException) {
	startSize := float64(len(f.possibleCenters))
	if startSize < 3 {
		return nil, model.NewNotFoundException("startSize = %v", startSize)
	}

	sort.Slice(f.possibleCenters, estimatedModuleComparator(f.possibleCenters))

	distortion := math.MaxFloat64
	bestPatterns := []*FinderPattern{nil, nil, nil}

	for i := 0; i < len(f.possibleCenters)-2; i++ {
		fpi := f.possibleCenters[i]
		minModuleSize := fpi.GetEstimatedModuleSize()

		for j := i + 1; j < len(f.possibleCenters)-1; j++ {
			fpj := f.possibleCenters[j]
			square0 := squaredDistance(fpi, fpj)

			for k := j + 1; k < len(f.possibleCenters); k++ {
				fpk := f.possibleCenters[k]
				maxModuleSize := fpk.GetEstimatedModuleSize()
				if maxModuleSize > minModuleSize*1.4 {

					continue
				}

				a := square0
				b := squaredDistance(fpj, fpk)
				c := squaredDistance(fpi, fpk)

				if a < b {
					if b > c {
						if a < c {
							b, c = c, b
						} else {
							a, b, c = c, a, b
						}
					}
				} else {
					if b < c {
						if a < c {
							a, b = b, a
						} else {
							a, b, c = b, c, a
						}
					} else {
						a, c = c, a
					}
				}

				d := math.Abs(c-2*b) + math.Abs(c-2*a)
				if d < distortion {
					distortion = d
					bestPatterns[0] = fpi
					bestPatterns[1] = fpj
					bestPatterns[2] = fpk
				}
			}
		}
	}

	if distortion == math.MaxFloat64 {
		return nil, model.NewNotFoundException("module size is too different")
	}

	return bestPatterns, nil
}

func estimatedModuleComparator(patterns []*FinderPattern) func(int, int) bool {
	return func(i, j int) bool {
		return patterns[j].GetEstimatedModuleSize() > patterns[i].GetEstimatedModuleSize()
	}
}

type FinderPatternInfo struct {
	bottomLeft *FinderPattern
	topLeft    *FinderPattern
	topRight   *FinderPattern
}

func NewFinderPatternInfo(bottomLeft, topLeft, topRight *FinderPattern) *FinderPatternInfo {
	return &FinderPatternInfo{
		bottomLeft: bottomLeft,
		topLeft:    topLeft,
		topRight:   topRight,
	}
}

func (f *FinderPatternInfo) GetBottomLeft() *FinderPattern {
	return f.bottomLeft
}

func (f *FinderPatternInfo) GetTopLeft() *FinderPattern {
	return f.topLeft
}

func (f *FinderPatternInfo) GetTopRight() *FinderPattern {
	return f.topRight
}

type AlignmentPattern struct {
	x                   float64
	y                   float64
	estimatedModuleSize float64
}

func NewAlignmentPattern(posX, posY, estimatedModuleSize float64) *AlignmentPattern {
	return &AlignmentPattern{
		x:                   posX,
		y:                   posY,
		estimatedModuleSize: estimatedModuleSize,
	}
}

func (a *AlignmentPattern) GetX() float64 {
	return a.x
}

func (a *AlignmentPattern) GetY() float64 {
	return a.y
}

func (a *AlignmentPattern) AboutEquals(moduleSize, i, j float64) bool {
	if math.Abs(i-a.y) <= moduleSize && math.Abs(j-a.x) <= moduleSize {
		moduleSizeDiff := math.Abs(moduleSize - a.estimatedModuleSize)
		return moduleSizeDiff <= 1.0 || moduleSizeDiff <= a.estimatedModuleSize
	}
	return false
}

// CombineEstimate folds a new sighting into a and returns a.
func (a *AlignmentPattern) CombineEstimate(i, j, newModuleSize float64) *AlignmentPattern {
	a.x = (a.x + j) / 2
	a.y = (a.y + i) / 2
	a.estimatedModuleSize = (a.estimatedModuleSize + newModuleSize) / 2
	return a
}

type AlignmentPatternFinder struct {
	image                *model.BitMatrix
	possibleCenters      []*AlignmentPattern
	startX               int
	startY               int
	width                int
	height               int
	moduleSize           float64
	crossCheckStateCount []int
	resultPointCallback  model.ResultPointCallback
}

func NewAlignmentPatternFinder(image *model.BitMatrix, startX, startY, width, height int, moduleSize float64, resultPointCallback model.ResultPointCallback) *AlignmentPatternFinder {
	return &AlignmentPatternFinder{
		image:                image,
		possibleCenters:      make([]*AlignmentPattern, 0),
		startX:               startX,
		startY:               startY,
		width:                width,
		height:               height,
		moduleSize:           moduleSize,
		crossCheckStateCount: make([]int, 3),
		resultPointCallback:  resultPointCallback,
	}
}

func (this *AlignmentPatternFinder) Find() (*AlignmentPattern, model.NotFoundException) {
	image := this.image
	startX := this.startX
	height := this.height
	maxJ := startX + this.width
	middleI := this.startY + (this.height / 2)
	maxI := image.GetHeight()

	// Pixels outside the image read as white (BitMatrix.Get returned false for them);
	// keep that for regions extending past the edge without paying a check per pixel.
	scanStart := startX
	if scanStart < 0 {
		scanStart = 0
	}
	scanEnd := maxJ
	if w := image.GetWidth(); scanEnd > w {
		scanEnd = w
	}

	stateCount := make([]int, 3)
	rowArray := model.NewBitArray(image.GetWidth())
	for iGen := 0; iGen < height; iGen++ {

		i := middleI
		if iGen&1 == 0 {
			i += (iGen + 1) / 2
		} else {
			i -= (iGen + 1) / 2
		}
		if i < 0 || i >= maxI {
			continue
		}
		stateCount[0] = 0
		stateCount[1] = 0
		stateCount[2] = 0
		j := scanStart
		row := image.GetRow(i, rowArray)

		for j < scanEnd && !row.Get(j) {
			j++
		}
		if j == scanEnd {
			j = maxJ
		}
		currentState := 0
		for j < scanEnd {
			if row.Get(j) {

				if currentState == 1 {
					stateCount[1]++
				} else {
					if currentState == 2 {
						if this.foundPatternCross(stateCount) {
							confirmed := this.handlePossibleCenter(stateCount, i, j)
							if confirmed != nil {
								return confirmed, nil
							}
						}
						stateCount[0] = stateCount[2]
						stateCount[1] = 1
						stateCount[2] = 0
						currentState = 1
					} else {
						currentState++
						stateCount[currentState]++
					}
				}
			} else {
				if currentState == 1 {
					currentState++
				}
				stateCount[currentState]++
			}
			j++
		}
		for ; j < maxJ; j++ {
			if currentState == 1 {
				currentState++
			}
			stateCount[currentState]++
		}
		if this.foundPatternCross(stateCount) {
			confirmed := this.handlePossibleCenter(stateCount, i, maxJ)
			if confirmed != nil {
				return confirmed, nil
			}
		}

	}

	if len(this.possibleCenters) > 0 {
		return this.possibleCenters[0], nil
	}

	return nil, model.NewNotFoundException()
}

func alignmentPatternCenterFromEnd(stateCount []int, end int) float64 {
	return float64(end-stateCount[2]) - float64(stateCount[1])/2.0
}

func (this *AlignmentPatternFinder) foundPatternCross(stateCount []int) bool {
	moduleSize := this.moduleSize
	maxVariance := moduleSize / 2
	for i := 0; i < 3; i++ {
		if math.Abs(moduleSize-float64(stateCount[i])) >= maxVariance {
			return false
		}
	}
	return true
}

func (this *AlignmentPatternFinder) crossCheckVertical(startI, centerJ, maxCount, originalStateCountTotal int) float64 {
	image := this.image

	maxI := image.GetHeight()
	stateCount := this.crossCheckStateCount
	stateCount[0] = 0
	stateCount[1] = 0
	stateCount[2] = 0

	i := startI
	for i >= 0 && image.Get(centerJ, i) && stateCount[1] <= maxCount {
		stateCount[1]++
		i--
	}

	if i < 0 || stateCount[1] > maxCount {
		return math.NaN()
	}
	for i >= 0 && !image.Get(centerJ, i) && stateCount[0] <= maxCount {
		stateCount[0]++
		i--
	}
	if stateCount[0] > maxCount {
		return math.NaN()
	}

	i = startI + 1
	for i < maxI && image.Get(centerJ, i) && stateCount[1] <= maxCount {
		stateCount[1]++
		i++
	}
	if i == maxI || stateCount[1] > maxCount {
		return math.NaN()
	}
	for i < maxI && !image.Get(centerJ, i) && stateCount[2] <= maxCount {
		stateCount[2]++
		i++
	}
	if stateCount[2] > maxCount {
		return math.NaN()
	}

	stateCountTotal := stateCount[0] + stateCount[1] + stateCount[2]
	abs := stateCountTotal - originalStateCountTotal
	if abs < 0 {
		abs = -abs
	}
	if 5*abs >= 2*originalStateCountTotal {
		return math.NaN()
	}

	if this.foundPatternCross(stateCount) {
		return alignmentPatternCenterFromEnd(stateCount, i)
	}
	return math.NaN()
}

func (this *AlignmentPatternFinder) handlePossibleCenter(stateCount []int, i, j int) *AlignmentPattern {
	stateCountTotal := stateCount[0] + stateCount[1] + stateCount[2]
	centerJ := alignmentPatternCenterFromEnd(stateCount, j)
	centerI := this.crossCheckVertical(i, int(centerJ), 2*stateCount[1], stateCountTotal)
	if !math.IsNaN(centerI) {
		estimatedModuleSize := float64(stateCount[0]+stateCount[1]+stateCount[2]) / 3
		for _, center := range this.possibleCenters {
			if center.AboutEquals(estimatedModuleSize, centerI, centerJ) {
				return center.CombineEstimate(centerI, centerJ, estimatedModuleSize)
			}
		}

		point := NewAlignmentPattern(centerJ, centerI, estimatedModuleSize)
		this.possibleCenters = append(this.possibleCenters, point)
		if this.resultPointCallback != nil {
			this.resultPointCallback(point)
		}
	}
	return nil
}

var (
	DefaultByteModeEncoding encoding.Encoding = unicode.UTF8
)

var alphanumericTable = []int{
	-1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1,
	-1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1,
	36, -1, -1, -1, 37, 38, -1, -1, -1, -1, 39, 40, -1, 41, 42, 43,
	0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 44, -1, -1, -1, -1, -1,
	-1, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24,
	25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, -1, -1, -1, -1, -1,
}

func calculateMaskPenalty(matrix *ByteMatrix) int {
	return applyMaskPenaltyRule1(matrix) +
		applyMaskPenaltyRule2(matrix) +
		applyMaskPenaltyRule3(matrix) +
		applyMaskPenaltyRule4(matrix)
}

func EncodeWithoutHint(content string, ecLevel ErrorCorrectionLevel) (*Code, model.WriterException) {
	return Encode(content, ecLevel, nil)
}

func Encode(content string, ecLevel ErrorCorrectionLevel, hints model.EncodeHints) (*Code, model.WriterException) {

	encoding := DefaultByteModeEncoding
	encodingHint, hasEncodingHint := hints[model.EncodeHintCharacterSet]
	if hasEncodingHint {
		if eci, ok := codec.GetCharacterSetECIByName(fmt.Sprintf("%v", encodingHint)); ok {
			encoding = eci.GetCharset()
		} else {
			return nil, model.NewWriterException(encodingHint)
		}
	}

	appendGS1 := false
	if gs1FormatHint, hasGS1FormatHint := hints[model.EncodeHintGS1Format]; hasGS1FormatHint {
		if b, ok := gs1FormatHint.(bool); ok {
			appendGS1 = b
		} else if s, ok := gs1FormatHint.(string); ok {
			appendGS1, _ = strconv.ParseBool(s)
		}
	}

	mode := chooseMode(content, encoding, appendGS1)
	if appendGS1 && mode == ModeAlphanumeric {
		content = escapeGS1Alphanumeric(content)
	}

	headerBits := model.NewEmptyBitArray()

	if mode == ModeByte && hasEncodingHint {
		eci, ok := codec.GetCharacterSetECI(encoding)
		if ok && eci != nil {
			appendECI(eci, headerBits)
		}
	}

	if appendGS1 {
		appendModeInfo(ModeFNC1FirstPosition, headerBits)
	}

	appendModeInfo(mode, headerBits)

	dataBits := model.NewEmptyBitArray()
	e := appendBytes(content, mode, dataBits, encoding)
	if e != nil {
		return nil, e
	}

	var version *Version
	if versionHint, ok := hints[model.EncodeHintQRVersion]; ok {
		versionNumber, ok := versionHint.(int)
		if !ok {
			if s, ok := versionHint.(string); ok {
				versionNumber, _ = strconv.Atoi(s)
			}
		}
		var e error
		version, e = GetVersionForNumber(versionNumber)
		if e != nil {
			return nil, model.WrapWriterException(e)
		}
		bitsNeeded := calculateBitsNeeded(mode, headerBits, dataBits, version)
		if !willFit(bitsNeeded, version, ecLevel) {
			return nil, model.NewWriterException("Data too big for requested version")
		}
	} else {
		version, e = recommendVersion(ecLevel, mode, headerBits, dataBits)
		if e != nil {
			return nil, e
		}
	}

	headerAndDataBits := model.NewEmptyBitArray()
	headerAndDataBits.AppendBitArray(headerBits)

	numLetters := len(content)
	if mode == ModeByte {
		numLetters = dataBits.GetSizeInBytes()
	} else if mode == ModeKanji {
		numLetters = utf8.RuneCountInString(content)
	}

	e = appendLengthInfo(numLetters, version, mode, headerAndDataBits)
	if e != nil {
		return nil, e
	}

	headerAndDataBits.AppendBitArray(dataBits)

	ecBlocks := version.GetECBlocksForLevel(ecLevel)
	numDataBytes := version.GetTotalCodewords() - ecBlocks.GetTotalECCodewords()

	e = terminateBits(numDataBytes, headerAndDataBits)
	if e != nil {
		return nil, e
	}

	finalBits, e := interleaveWithECBytes(
		headerAndDataBits, version.GetTotalCodewords(), numDataBytes, ecBlocks.GetNumBlocks())
	if e != nil {
		return nil, e
	}

	qrCode := NewCode()

	qrCode.SetECLevel(ecLevel)
	qrCode.SetMode(mode)
	qrCode.SetVersion(version)

	dimension := version.GetDimensionForVersion()
	matrix := NewByteMatrix(dimension, dimension)

	maskPattern := -1
	if hintMaskPattern, ok := hints[model.EncodeHintQRMaskPattern]; ok {
		switch mask := hintMaskPattern.(type) {
		case int:
			maskPattern = mask
		case string:
			if m, e := strconv.Atoi(mask); e == nil {
				maskPattern = m
			}
		}
		if !IsValidMaskPattern(maskPattern) {
			maskPattern = -1
		}
	}

	if maskPattern == -1 {
		maskPattern, e = chooseMaskPattern(finalBits, ecLevel, version, matrix)
		if e != nil {
			return nil, e
		}
	}
	qrCode.SetMaskPattern(maskPattern)

	_ = buildMatrix(finalBits, ecLevel, version, maskPattern, matrix)
	qrCode.SetMatrix(matrix)

	return qrCode, nil
}

func recommendVersion(ecLevel ErrorCorrectionLevel, mode *Mode,
	headerBits *model.BitArray, dataBits *model.BitArray) (*Version, model.WriterException) {

	version1, _ := GetVersionForNumber(1)
	provisionalBitsNeeded := calculateBitsNeeded(mode, headerBits, dataBits, version1)
	provisionalVersion, e := chooseVersion(provisionalBitsNeeded, ecLevel)
	if e != nil {
		return nil, e
	}

	bitsNeeded := calculateBitsNeeded(mode, headerBits, dataBits, provisionalVersion)
	return chooseVersion(bitsNeeded, ecLevel)
}

func calculateBitsNeeded(
	mode *Mode,
	headerBits *model.BitArray,
	dataBits *model.BitArray,
	version *Version) int {
	return headerBits.GetSize() + mode.GetCharacterCountBits(version) + dataBits.GetSize()
}

func getAlphanumericCode(code uint8) int {
	if int(code) < len(alphanumericTable) {
		return alphanumericTable[code]
	}
	return -1
}

const gs1GroupSeparator = '\x1d'

// escapeGS1Alphanumeric prepares content for Alphanumeric mode under GS1 (ISO/IEC 18004 §6.4.8):
// a literal '%' is encoded as '%%', while a GS (0x1D) character supplied by the caller is encoded
// as a single '%', which the decoder maps back to GS. Other modes carry '%' and GS verbatim.
func escapeGS1Alphanumeric(content string) string {
	var b strings.Builder
	b.Grow(len(content))
	for i := 0; i < len(content); i++ {
		switch c := content[i]; c {
		case '%':
			b.WriteString("%%")
		case gs1GroupSeparator:
			b.WriteByte('%')
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

func chooseMode(content string, encoding encoding.Encoding, gs1 bool) *Mode {
	if codec.ShiftJISCharset == encoding && isOnlyDoubleByteKanji(content) {

		return ModeKanji
	}
	hasNumeric := false
	hasAlphanumeric := false
	for i := 0; i < len(content); i++ {
		c := content[i]
		if c >= '0' && c <= '9' {
			hasNumeric = true
		} else if getAlphanumericCode(c) != -1 || (gs1 && c == gs1GroupSeparator) {
			hasAlphanumeric = true
		} else {
			return ModeByte
		}
	}
	if hasAlphanumeric {
		return ModeAlphanumeric
	}
	if hasNumeric {
		return ModeNumeric
	}
	return ModeByte
}

func isOnlyDoubleByteKanji(content string) bool {
	enc := codec.ShiftJISCharset.NewEncoder()
	bytes, e := enc.Bytes([]byte(content))
	if e != nil {
		return false
	}

	length := len(bytes)
	if length%2 != 0 {
		return false
	}
	for i := 0; i < length; i += 2 {
		byte1 := bytes[i] & 0xFF
		if (byte1 < 0x81 || byte1 > 0x9F) && (byte1 < 0xE0 || byte1 > 0xEB) {
			return false
		}
	}
	return true
}

func chooseMaskPattern(bits *model.BitArray, ecLevel ErrorCorrectionLevel,
	version *Version, matrix *ByteMatrix) (int, model.WriterException) {

	minPenalty := math.MaxInt32
	bestMaskPattern := -1

	for maskPattern := 0; maskPattern < NumMaskPatterns; maskPattern++ {
		e := buildMatrix(bits, ecLevel, version, maskPattern, matrix)
		if e != nil {
			return -1, model.WrapWriterException(e)
		}
		penalty := calculateMaskPenalty(matrix)
		if penalty < minPenalty {
			minPenalty = penalty
			bestMaskPattern = maskPattern
		}
	}
	return bestMaskPattern, nil
}

func chooseVersion(numInputBits int, ecLevel ErrorCorrectionLevel) (*Version, model.WriterException) {
	for versionNum := 1; versionNum <= 40; versionNum++ {
		version, _ := GetVersionForNumber(versionNum)
		if willFit(numInputBits, version, ecLevel) {
			return version, nil
		}
	}
	return nil, model.NewWriterException("Data too big")
}

func willFit(numInputBits int, version *Version, ecLevel ErrorCorrectionLevel) bool {

	numBytes := version.GetTotalCodewords()

	ecBlocks := version.GetECBlocksForLevel(ecLevel)
	numEcBytes := ecBlocks.GetTotalECCodewords()

	numDataBytes := numBytes - numEcBytes
	totalInputBytes := (numInputBits + 7) / 8
	return numDataBytes >= totalInputBytes
}

func terminateBits(numDataBytes int, bits *model.BitArray) model.WriterException {
	capacity := numDataBytes * 8
	if bits.GetSize() > capacity {
		return model.NewWriterException(
			"data bits cannot fit in the QR Code %v > %v", bits.GetSize(), capacity)
	}
	for i := 0; i < 4 && bits.GetSize() < capacity; i++ {
		bits.AppendBit(false)
	}

	numBitsInLastByte := bits.GetSize() & 0x07
	if numBitsInLastByte > 0 {
		for i := numBitsInLastByte; i < 8; i++ {
			bits.AppendBit(false)
		}
	}

	numPaddingBytes := numDataBytes - bits.GetSizeInBytes()
	for i := 0; i < numPaddingBytes; i++ {
		v := 0x11
		if (i & 0x1) == 0 {
			v = 0xEC
		}
		_ = bits.AppendBits(v, 8)
	}
	if bits.GetSize() != capacity {
		return model.NewWriterException("bits.GetSize()=%d, capacity=&d", bits.GetSize(), capacity)
	}
	return nil
}

func getNumDataBytesAndNumECBytesForBlockID(numTotalBytes, numDataBytes, numRSBlocks, blockID int) (int, int, model.WriterException) {
	if blockID >= numRSBlocks {
		return 0, 0, model.NewWriterException("Block ID too large")
	}

	numRsBlocksInGroup2 := numTotalBytes % numRSBlocks

	numRsBlocksInGroup1 := numRSBlocks - numRsBlocksInGroup2

	numTotalBytesInGroup1 := numTotalBytes / numRSBlocks

	numTotalBytesInGroup2 := numTotalBytesInGroup1 + 1

	numDataBytesInGroup1 := numDataBytes / numRSBlocks

	numDataBytesInGroup2 := numDataBytesInGroup1 + 1

	numEcBytesInGroup1 := numTotalBytesInGroup1 - numDataBytesInGroup1

	numEcBytesInGroup2 := numTotalBytesInGroup2 - numDataBytesInGroup2

	if numEcBytesInGroup1 != numEcBytesInGroup2 {
		return 0, 0, model.NewWriterException("EC bytes mismatch")
	}

	if numRSBlocks != numRsBlocksInGroup1+numRsBlocksInGroup2 {
		return 0, 0, model.NewWriterException("RS blocks mismatch")
	}

	if numTotalBytes !=
		((numDataBytesInGroup1+numEcBytesInGroup1)*numRsBlocksInGroup1)+
			((numDataBytesInGroup2+numEcBytesInGroup2)*numRsBlocksInGroup2) {
		return 0, 0, model.NewWriterException("Total bytes mismatch")
	}

	if blockID < numRsBlocksInGroup1 {
		return numDataBytesInGroup1, numEcBytesInGroup1, nil
	}
	return numDataBytesInGroup2, numEcBytesInGroup2, nil
}

func interleaveWithECBytes(bits *model.BitArray, numTotalBytes, numDataBytes, numRSBlocks int) (*model.BitArray, model.WriterException) {

	if bits.GetSizeInBytes() != numDataBytes {
		return nil, model.NewWriterException("Number of bits and data bytes does not match")
	}

	dataBytesOffset := 0
	maxNumDataBytes := 0
	maxNumEcBytes := 0

	blocks := make([]*BlockPair, 0)

	for i := 0; i < numRSBlocks; i++ {
		numDataBytesInBlock, numEcBytesInBlock, e := getNumDataBytesAndNumECBytesForBlockID(
			numTotalBytes, numDataBytes, numRSBlocks, i)
		if e != nil {
			return nil, e
		}

		size := numDataBytesInBlock
		dataBytes := make([]byte, size)
		bits.ToBytes(8*dataBytesOffset, dataBytes, 0, size)
		ecBytes, e := generateECBytes(dataBytes, numEcBytesInBlock)
		if e != nil {
			return nil, e
		}
		blocks = append(blocks, NewBlockPair(dataBytes, ecBytes))

		if maxNumDataBytes < size {
			maxNumDataBytes = size
		}
		if maxNumEcBytes < len(ecBytes) {
			maxNumEcBytes = len(ecBytes)
		}
		dataBytesOffset += numDataBytesInBlock
	}
	if numDataBytes != dataBytesOffset {
		return nil, model.NewWriterException("Data bytes does not match offset")
	}

	result := model.NewEmptyBitArray()

	for i := 0; i < maxNumDataBytes; i++ {
		for _, block := range blocks {
			dataBytes := block.GetDataBytes()
			if i < len(dataBytes) {
				_ = result.AppendBits(int(dataBytes[i]), 8)
			}
		}
	}

	for i := 0; i < maxNumEcBytes; i++ {
		for _, block := range blocks {
			ecBytes := block.GetErrorCorrectionBytes()
			if i < len(ecBytes) {
				_ = result.AppendBits(int(ecBytes[i]), 8)
			}
		}
	}
	if numTotalBytes != result.GetSizeInBytes() {
		return nil, model.NewWriterException(
			"Interleaving error: %v  and %v differ", numTotalBytes, result.GetSizeInBytes())
	}

	return result, nil
}

func generateECBytes(dataBytes []byte, numEcBytesInBlock int) ([]byte, model.WriterException) {
	numDataBytes := len(dataBytes)
	toEncode := make([]int, numDataBytes+numEcBytesInBlock)
	for i := 0; i < numDataBytes; i++ {
		toEncode[i] = int(dataBytes[i]) & 0xFF
	}
	e := codec.NewReedSolomonEncoder(codec.GFQRCodeField256).Encode(toEncode, numEcBytesInBlock)
	if e != nil {
		return nil, model.WrapWriterException(e)
	}

	ecBytes := make([]byte, numEcBytesInBlock)
	for i := 0; i < numEcBytesInBlock; i++ {
		ecBytes[i] = byte(toEncode[numDataBytes+i])
	}
	return ecBytes, nil
}

func appendModeInfo(mode *Mode, bits *model.BitArray) {
	_ = bits.AppendBits(mode.GetBits(), 4)
}

func appendLengthInfo(numLetters int, version *Version, mode *Mode, bits *model.BitArray) model.WriterException {
	numBits := mode.GetCharacterCountBits(version)
	if numLetters >= (1 << uint(numBits)) {
		return model.NewWriterException(
			"%v is bigger than %v", numLetters, (1 << uint(numBits)))
	}
	_ = bits.AppendBits(numLetters, numBits)
	return nil
}

func appendBytes(content string, mode *Mode, bits *model.BitArray, encoding encoding.Encoding) model.WriterException {
	switch mode {
	case ModeNumeric:
		appendNumericBytes(content, bits)
		return nil
	case ModeAlphanumeric:
		return appendAlphanumericBytes(content, bits)
	case ModeByte:
		return append8BitBytes(content, bits, encoding)
	case ModeKanji:
		return appendKanjiBytes(content, bits)
	default:
		return model.NewWriterException("Invalid mode: %v", mode)
	}
}

func appendNumericBytes(content string, bits *model.BitArray) {
	length := len(content)
	i := 0
	for i < length {
		num1 := int(content[i]) - '0'
		if i+2 < length {

			num2 := int(content[i+1]) - '0'
			num3 := int(content[i+2]) - '0'
			_ = bits.AppendBits(num1*100+num2*10+num3, 10)
			i += 3
		} else if i+1 < length {

			num2 := int(content[i+1]) - '0'
			_ = bits.AppendBits(num1*10+num2, 7)
			i += 2
		} else {

			_ = bits.AppendBits(num1, 4)
			i++
		}
	}
}

func appendAlphanumericBytes(content string, bits *model.BitArray) model.WriterException {
	length := len(content)
	i := 0
	for i < length {
		code1 := getAlphanumericCode(content[i])
		if code1 == -1 {
			return model.NewWriterException("appendAlphanumericBytes")
		}
		if i+1 < length {
			code2 := getAlphanumericCode(content[i+1])
			if code2 == -1 {
				return model.NewWriterException("appendAlphanumericBytes")
			}

			_ = bits.AppendBits(code1*45+code2, 11)
			i += 2
		} else {

			_ = bits.AppendBits(code1, 6)
			i++
		}
	}
	return nil
}

func append8BitBytes(content string, bits *model.BitArray, encoding encoding.Encoding) model.WriterException {
	bytes := []byte(content)

	var e error
	bytes, e = encoding.NewEncoder().Bytes([]byte(content))
	if e != nil {
		return model.WrapWriterException(e)
	}

	for _, b := range bytes {
		_ = bits.AppendBits(int(b), 8)
	}
	return nil
}

func appendKanjiBytes(content string, bits *model.BitArray) model.WriterException {
	enc := codec.ShiftJISCharset.NewEncoder()
	bytes, e := enc.Bytes([]byte(content))
	if e != nil {
		return model.WrapWriterException(e)
	}
	if len(bytes)%2 != 0 {
		return model.NewWriterException("Kanji byte size not even")
	}
	maxI := len(bytes) - 1
	for i := 0; i < maxI; i += 2 {
		byte1 := int(bytes[i]) & 0xFF
		byte2 := int(bytes[i+1]) & 0xFF
		code := (byte1 << 8) | byte2
		subtracted := -1
		if code >= 0x8140 && code <= 0x9ffc {
			subtracted = code - 0x8140
		} else if code >= 0xe040 && code <= 0xebbf {
			subtracted = code - 0xc140
		}
		if subtracted == -1 {
			return model.NewWriterException("Invalid byte sequence")
		}
		encoded := ((subtracted >> 8) * 0xc0) + (subtracted & 0xff)
		_ = bits.AppendBits(encoded, 13)
	}
	return nil
}

func appendECI(eci *codec.CharacterSetECI, bits *model.BitArray) {
	_ = bits.AppendBits(ModeECI.GetBits(), 4)

	_ = bits.AppendBits(eci.GetValue(), 8)
}

type Code struct {
	mode        *Mode
	ecLevel     ErrorCorrectionLevel
	version     *Version
	maskPattern int
	matrix      *ByteMatrix
}

func NewCode() *Code {
	return &Code{
		maskPattern: -1,
	}
}

func (this *Code) GetMode() *Mode {
	return this.mode
}

func (this *Code) GetECLevel() ErrorCorrectionLevel {
	return this.ecLevel
}

func (this *Code) GetVersion() *Version {
	return this.version
}

func (this *Code) GetMaskPattern() int {
	return this.maskPattern
}

func (this *Code) GetMatrix() *ByteMatrix {
	return this.matrix
}

func (this *Code) String() string {
	result := make([]byte, 0, 200)
	result = append(result, "<<\n"...)
	result = append(result, " mode: "...)
	result = append(result, this.mode.String()...)
	result = append(result, "\n ecLevel: "...)
	result = append(result, this.ecLevel.String()...)
	result = append(result, "\n version: "...)
	result = append(result, this.version.String()...)
	result = append(result, "\n maskPattern: "...)
	result = append(result, strconv.Itoa(this.maskPattern)...)
	if this.matrix == nil {
		result = append(result, "\n matrix: nil\n"...)
	} else {
		result = append(result, "\n matrix:\n"...)
		result = append(result, this.matrix.String()...)
	}
	result = append(result, ">>\n"...)
	return string(result)
}

func (this *Code) SetMode(value *Mode) {
	this.mode = value
}

func (this *Code) SetECLevel(value ErrorCorrectionLevel) {
	this.ecLevel = value
}

func (this *Code) SetVersion(value *Version) {
	this.version = value
}

func (this *Code) SetMaskPattern(value int) {
	this.maskPattern = value
}

func (this *Code) SetMatrix(value *ByteMatrix) {
	this.matrix = value
}

func IsValidMaskPattern(maskPattern int) bool {
	return maskPattern >= 0 && maskPattern < NumMaskPatterns
}

type BlockPair struct {
	dataBytes            []byte
	errorCorrectionBytes []byte
}

func NewBlockPair(data []byte, errorCorrection []byte) *BlockPair {
	return &BlockPair{data, errorCorrection}
}

func (this *BlockPair) GetDataBytes() []byte {
	return this.dataBytes
}

func (this *BlockPair) GetErrorCorrectionBytes() []byte {
	return this.errorCorrectionBytes
}

type ByteMatrix struct {
	bytes  [][]int8
	width  int
	height int
}

func NewByteMatrix(width, height int) *ByteMatrix {
	bytes := make([][]int8, height)
	for i := 0; i < height; i++ {
		bytes[i] = make([]int8, width)
	}
	return &ByteMatrix{bytes, width, height}
}

func (this *ByteMatrix) GetHeight() int {
	return this.height
}

func (this *ByteMatrix) GetWidth() int {
	return this.width
}

func (this *ByteMatrix) Get(x, y int) int8 {
	return this.bytes[y][x]
}

func (this *ByteMatrix) GetArray() [][]int8 {
	return this.bytes
}

func (this *ByteMatrix) Set(x, y int, value int8) {
	this.bytes[y][x] = value
}

func (this *ByteMatrix) SetBool(x, y int, value bool) {
	if value {
		this.bytes[y][x] = 1
	} else {
		this.bytes[y][x] = 0
	}
}

func (this *ByteMatrix) Clear(value int8) {
	for y := range this.bytes {
		for x := range this.bytes[y] {
			this.bytes[y][x] = value
		}
	}
}

func (this *ByteMatrix) String() string {
	result := make([]byte, 0, 2*(this.width+1)*this.height)
	for _, row := range this.bytes {
		for _, b := range row {
			switch b {
			case 0:
				result = append(result, " 0"...)
			case 1:
				result = append(result, " 1"...)
			default:
				result = append(result, "  "...)
			}
		}
		result = append(result, '\n')
	}
	return string(result)
}

var (
	matrixUtil_POSITION_DETECTION_PATTERN = [][]int8{
		{1, 1, 1, 1, 1, 1, 1},
		{1, 0, 0, 0, 0, 0, 1},
		{1, 0, 1, 1, 1, 0, 1},
		{1, 0, 1, 1, 1, 0, 1},
		{1, 0, 1, 1, 1, 0, 1},
		{1, 0, 0, 0, 0, 0, 1},
		{1, 1, 1, 1, 1, 1, 1},
	}

	matrixUtil_POSITION_ADJUSTMENT_PATTERN = [][]int8{
		{1, 1, 1, 1, 1},
		{1, 0, 0, 0, 1},
		{1, 0, 1, 0, 1},
		{1, 0, 0, 0, 1},
		{1, 1, 1, 1, 1},
	}

	matrixUtil_POSITION_ADJUSTMENT_PATTERN_COORDINATE_TABLE = [][]int{
		{-1, -1, -1, -1, -1, -1, -1},
		{6, 18, -1, -1, -1, -1, -1},
		{6, 22, -1, -1, -1, -1, -1},
		{6, 26, -1, -1, -1, -1, -1},
		{6, 30, -1, -1, -1, -1, -1},
		{6, 34, -1, -1, -1, -1, -1},
		{6, 22, 38, -1, -1, -1, -1},
		{6, 24, 42, -1, -1, -1, -1},
		{6, 26, 46, -1, -1, -1, -1},
		{6, 28, 50, -1, -1, -1, -1},
		{6, 30, 54, -1, -1, -1, -1},
		{6, 32, 58, -1, -1, -1, -1},
		{6, 34, 62, -1, -1, -1, -1},
		{6, 26, 46, 66, -1, -1, -1},
		{6, 26, 48, 70, -1, -1, -1},
		{6, 26, 50, 74, -1, -1, -1},
		{6, 30, 54, 78, -1, -1, -1},
		{6, 30, 56, 82, -1, -1, -1},
		{6, 30, 58, 86, -1, -1, -1},
		{6, 34, 62, 90, -1, -1, -1},
		{6, 28, 50, 72, 94, -1, -1},
		{6, 26, 50, 74, 98, -1, -1},
		{6, 30, 54, 78, 102, -1, -1},
		{6, 28, 54, 80, 106, -1, -1},
		{6, 32, 58, 84, 110, -1, -1},
		{6, 30, 58, 86, 114, -1, -1},
		{6, 34, 62, 90, 118, -1, -1},
		{6, 26, 50, 74, 98, 122, -1},
		{6, 30, 54, 78, 102, 126, -1},
		{6, 26, 52, 78, 104, 130, -1},
		{6, 30, 56, 82, 108, 134, -1},
		{6, 34, 60, 86, 112, 138, -1},
		{6, 30, 58, 86, 114, 142, -1},
		{6, 34, 62, 90, 118, 146, -1},
		{6, 30, 54, 78, 102, 126, 150},
		{6, 24, 50, 76, 102, 128, 154},
		{6, 28, 54, 80, 106, 132, 158},
		{6, 32, 58, 84, 110, 136, 162},
		{6, 26, 54, 82, 110, 138, 166},
		{6, 30, 58, 86, 114, 142, 170},
	}

	matrixUtil_TYPE_INFO_COORDINATES = [][]int{
		{8, 0},
		{8, 1},
		{8, 2},
		{8, 3},
		{8, 4},
		{8, 5},
		{8, 7},
		{8, 8},
		{7, 8},
		{5, 8},
		{4, 8},
		{3, 8},
		{2, 8},
		{1, 8},
		{0, 8},
	}

	matrixUtil_VERSION_INFO_POLY = 0x1f25

	matrixUtil_TYPE_INFO_POLY         = 0x537
	matrixUtil_TYPE_INFO_MASK_PATTERN = 0x5412
)

func clearMatrix(matrix *ByteMatrix) {
	matrix.Clear(-1)
}

func buildMatrix(
	dataBits *model.BitArray,
	ecLevel ErrorCorrectionLevel,
	version *Version,
	maskPattern int,
	matrix *ByteMatrix) error {

	clearMatrix(matrix)

	e := embedBasicPatterns(version, matrix)
	if e == nil {

		e = embedTypeInfo(ecLevel, maskPattern, matrix)
	}
	if e == nil {

		e = maybeEmbedVersionInfo(version, matrix)
	}
	if e == nil {

		e = embedDataBits(dataBits, maskPattern, matrix)
	}
	return e
}

func embedBasicPatterns(version *Version, matrix *ByteMatrix) model.WriterException {

	e := embedPositionDetectionPatternsAndSeparators(matrix)
	if e != nil {
		return e
	}

	e = embedDarkDotAtLeftBottomCorner(matrix)
	if e != nil {
		return e
	}

	maybeEmbedPositionAdjustmentPatterns(version, matrix)

	embedTimingPatterns(matrix)

	return nil
}

func embedTypeInfo(ecLevel ErrorCorrectionLevel, maskPattern int, matrix *ByteMatrix) model.WriterException {
	typeInfoBits := model.NewEmptyBitArray()

	e := makeTypeInfoBits(ecLevel, maskPattern, typeInfoBits)
	if e != nil {
		return e
	}

	for i := 0; i < typeInfoBits.GetSize(); i++ {

		bit := typeInfoBits.Get(typeInfoBits.GetSize() - 1 - i)

		coordinates := matrixUtil_TYPE_INFO_COORDINATES[i]
		x1 := coordinates[0]
		y1 := coordinates[1]
		matrix.SetBool(x1, y1, bit)

		var x2, y2 int
		if i < 8 {

			x2 = matrix.GetWidth() - i - 1
			y2 = 8
		} else {

			x2 = 8
			y2 = matrix.GetHeight() - 7 + (i - 8)
			matrix.SetBool(x2, y2, bit)
		}
		matrix.SetBool(x2, y2, bit)
	}

	return nil
}

func maybeEmbedVersionInfo(version *Version, matrix *ByteMatrix) model.WriterException {
	if version.GetVersionNumber() < 7 {
		return nil
	}
	versionInfoBits := model.NewEmptyBitArray()
	e := makeVersionInfoBits(version, versionInfoBits)
	if e != nil {
		return e
	}

	bitIndex := 6*3 - 1
	for i := 0; i < 6; i++ {
		for j := 0; j < 3; j++ {

			bit := versionInfoBits.Get(bitIndex)
			bitIndex--

			matrix.SetBool(i, matrix.GetHeight()-11+j, bit)

			matrix.SetBool(matrix.GetHeight()-11+j, i, bit)
		}
	}
	return nil
}

func embedDataBits(dataBits *model.BitArray, maskPattern int, matrix *ByteMatrix) model.WriterException {
	bitIndex := 0
	direction := -1

	x := matrix.GetWidth() - 1
	y := matrix.GetHeight() - 1
	for x > 0 {

		if x == 6 {
			x -= 1
		}
		for y >= 0 && y < matrix.GetHeight() {
			for i := 0; i < 2; i++ {
				xx := x - i

				if !isEmpty(matrix.Get(xx, y)) {
					continue
				}
				var bit bool
				if bitIndex < dataBits.GetSize() {
					bit = dataBits.Get(bitIndex)
					bitIndex++
				} else {

					bit = false
				}

				if maskPattern != -1 {
					maskBit, e := getDataMaskBit(maskPattern, xx, y)
					if e != nil {
						return model.WrapWriterException(e)
					}
					if maskBit {
						bit = !bit
					}
				}
				matrix.SetBool(xx, y, bit)
			}
			y += direction
		}
		direction = -direction
		y += direction
		x -= 2
	}

	if bitIndex != dataBits.GetSize() {
		return model.NewWriterException(
			"Not all bits consumed: %v/%v", bitIndex, dataBits.GetSize())
	}
	return nil
}

func findMSBSet(value int) int {
	return 32 - bits.LeadingZeros32(uint32(value))
}

func calculateBCHCode(value, poly int) (int, error) {
	if poly == 0 {
		return 0, errors.New("IllegalArgumentException: 0 polynomial")
	}

	msbSetInPoly := findMSBSet(poly)

	value <<= uint(msbSetInPoly - 1)

	for findMSBSet(value) >= msbSetInPoly {
		value ^= poly << uint(findMSBSet(value)-msbSetInPoly)
	}

	return value, nil
}

func makeTypeInfoBits(ecLevel ErrorCorrectionLevel, maskPattern int, bits *model.BitArray) model.WriterException {
	if !IsValidMaskPattern(maskPattern) {
		return model.NewWriterException("Invalid mask pattern")
	}
	typeInfo := (ecLevel.GetBits() << 3) | maskPattern
	bits.AppendBits(typeInfo, 5)

	bchCode, _ := calculateBCHCode(typeInfo, matrixUtil_TYPE_INFO_POLY)
	bits.AppendBits(bchCode, 10)

	maskBits := model.NewEmptyBitArray()
	maskBits.AppendBits(matrixUtil_TYPE_INFO_MASK_PATTERN, 15)
	bits.Xor(maskBits)

	if bits.GetSize() != 15 {
		return model.NewWriterException(
			"should not happen but we got: %v", bits.GetSize())
	}

	return nil
}

func makeVersionInfoBits(version *Version, bits *model.BitArray) model.WriterException {
	bits.AppendBits(version.GetVersionNumber(), 6)
	bchCode, _ := calculateBCHCode(version.GetVersionNumber(), matrixUtil_VERSION_INFO_POLY)
	bits.AppendBits(bchCode, 12)

	if bits.GetSize() != 18 {
		return model.NewWriterException(
			"should not happen but we got: %v", bits.GetSize())
	}

	return nil
}

func isEmpty(value int8) bool {
	return value == -1
}

func embedTimingPatterns(matrix *ByteMatrix) {

	for i := 8; i < matrix.GetWidth()-8; i++ {
		bit := int8((i + 1) % 2)

		if isEmpty(matrix.Get(i, 6)) {
			matrix.Set(i, 6, bit)
		}

		if isEmpty(matrix.Get(6, i)) {
			matrix.Set(6, i, bit)
		}
	}
}

func embedDarkDotAtLeftBottomCorner(matrix *ByteMatrix) model.WriterException {
	if matrix.Get(8, matrix.GetHeight()-8) == 0 {
		return model.NewWriterException("embedDarkDotAtLeftBottomCorner")
	}
	matrix.Set(8, matrix.GetHeight()-8, 1)
	return nil
}

func embedHorizontalSeparationPattern(xStart, yStart int, matrix *ByteMatrix) model.WriterException {
	for x := 0; x < 8; x++ {
		if !isEmpty(matrix.Get(xStart+x, yStart)) {
			return model.NewWriterException(
				"embedHorizontalSeparationPattern(%d, %d)", xStart, yStart)
		}
		matrix.Set(xStart+x, yStart, 0)
	}
	return nil
}

func embedVerticalSeparationPattern(xStart, yStart int, matrix *ByteMatrix) model.WriterException {
	for y := 0; y < 7; y++ {
		if !isEmpty(matrix.Get(xStart, yStart+y)) {
			return model.NewWriterException(
				"embedVerticalSeparationPattern(%d, %d)", xStart, yStart)
		}
		matrix.Set(xStart, yStart+y, 0)
	}
	return nil
}

func embedPositionAdjustmentPattern(xStart, yStart int, matrix *ByteMatrix) {
	for y := 0; y < 5; y++ {
		patternY := matrixUtil_POSITION_ADJUSTMENT_PATTERN[y]
		for x := 0; x < 5; x++ {
			matrix.Set(xStart+x, yStart+y, patternY[x])
		}
	}
}

func embedPositionDetectionPattern(xStart, yStart int, matrix *ByteMatrix) {
	for y := 0; y < 7; y++ {
		patternY := matrixUtil_POSITION_DETECTION_PATTERN[y]
		for x := 0; x < 7; x++ {
			matrix.Set(xStart+x, yStart+y, patternY[x])
		}
	}
}

func embedPositionDetectionPatternsAndSeparators(matrix *ByteMatrix) model.WriterException {

	pdpWidth := len(matrixUtil_POSITION_DETECTION_PATTERN[0])

	embedPositionDetectionPattern(0, 0, matrix)

	embedPositionDetectionPattern(matrix.GetWidth()-pdpWidth, 0, matrix)

	embedPositionDetectionPattern(0, matrix.GetWidth()-pdpWidth, matrix)

	hspWidth := 8

	e := embedHorizontalSeparationPattern(0, hspWidth-1, matrix)
	if e == nil {

		e = embedHorizontalSeparationPattern(matrix.GetWidth()-hspWidth, hspWidth-1, matrix)
	}
	if e == nil {

		e = embedHorizontalSeparationPattern(0, matrix.GetWidth()-hspWidth, matrix)
	}

	vspSize := 7
	if e == nil {

		e = embedVerticalSeparationPattern(vspSize, 0, matrix)
	}
	if e == nil {

		e = embedVerticalSeparationPattern(matrix.GetHeight()-vspSize-1, 0, matrix)
	}
	if e == nil {

		e = embedVerticalSeparationPattern(vspSize, matrix.GetHeight()-vspSize, matrix)
	}

	return e
}

func maybeEmbedPositionAdjustmentPatterns(version *Version, matrix *ByteMatrix) {
	if version.GetVersionNumber() < 2 {
		return
	}
	index := version.GetVersionNumber() - 1
	coordinates := matrixUtil_POSITION_ADJUSTMENT_PATTERN_COORDINATE_TABLE[index]
	for _, y := range coordinates {
		if y >= 0 {
			for _, x := range coordinates {
				if x >= 0 && isEmpty(matrix.Get(x, y)) {

					embedPositionAdjustmentPattern(x-2, y-2, matrix)
				}
			}
		}
	}
}

func applyMaskPenaltyRule1(matrix *ByteMatrix) int {
	return applyMaskPenaltyRule1Internal(matrix, true) + applyMaskPenaltyRule1Internal(matrix, false)
}

func applyMaskPenaltyRule2(matrix *ByteMatrix) int {
	penalty := 0
	array := matrix.GetArray()
	width := matrix.GetWidth()
	height := matrix.GetHeight()
	for y := 0; y < height-1; y++ {
		arrayY := array[y]
		for x := 0; x < width-1; x++ {
			value := arrayY[x]
			if value == arrayY[x+1] && value == array[y+1][x] && value == array[y+1][x+1] {
				penalty++
			}
		}
	}
	return maskUtilN2 * penalty
}

func applyMaskPenaltyRule3(matrix *ByteMatrix) int {
	numPenalties := 0
	array := matrix.GetArray()
	width := matrix.GetWidth()
	height := matrix.GetHeight()
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			arrayY := array[y]
			if x+6 < width &&
				arrayY[x] == 1 &&
				arrayY[x+1] == 0 &&
				arrayY[x+2] == 1 &&
				arrayY[x+3] == 1 &&
				arrayY[x+4] == 1 &&
				arrayY[x+5] == 0 &&
				arrayY[x+6] == 1 &&
				(isWhiteHorizontal(arrayY, x-4, x) || isWhiteHorizontal(arrayY, x+7, x+11)) {
				numPenalties++
			}
			if y+6 < height &&
				array[y][x] == 1 &&
				array[y+1][x] == 0 &&
				array[y+2][x] == 1 &&
				array[y+3][x] == 1 &&
				array[y+4][x] == 1 &&
				array[y+5][x] == 0 &&
				array[y+6][x] == 1 &&
				(isWhiteVertical(array, x, y-4, y) || isWhiteVertical(array, x, y+7, y+11)) {
				numPenalties++
			}
		}
	}
	return numPenalties * maskUtilN3
}

func isWhiteHorizontal(rowArray []int8, from, to int) bool {
	if from < 0 {
		from = 0
	}
	if to > len(rowArray) {
		to = len(rowArray)
	}
	for i := from; i < to; i++ {
		if rowArray[i] == 1 {
			return false
		}
	}
	return true
}

func isWhiteVertical(array [][]int8, col, from, to int) bool {
	if from < 0 {
		from = 0
	}
	if to > len(array) {
		to = len(array)
	}
	for i := from; i < to; i++ {
		if array[i][col] == 1 {
			return false
		}
	}
	return true
}

func applyMaskPenaltyRule4(matrix *ByteMatrix) int {
	numDarkCells := 0
	array := matrix.GetArray()
	width := matrix.GetWidth()
	height := matrix.GetHeight()
	for y := 0; y < height; y++ {
		arrayY := array[y]
		for x := 0; x < width; x++ {
			if arrayY[x] == 1 {
				numDarkCells++
			}
		}
	}
	numTotalCells := matrix.GetHeight() * matrix.GetWidth()
	distance := numDarkCells*2 - numTotalCells
	if distance < 0 {
		distance = -distance
	}
	fivePercentVariances := distance * 10 / numTotalCells
	return fivePercentVariances * maskUtilN4
}

func getDataMaskBit(maskPattern, x, y int) (bool, error) {
	var intermediate int
	switch maskPattern {
	case 0:
		intermediate = (y + x) & 0x1
		break
	case 1:
		intermediate = y & 0x1
		break
	case 2:
		intermediate = x % 3
		break
	case 3:
		intermediate = (y + x) % 3
		break
	case 4:
		intermediate = ((y / 2) + (x / 3)) & 0x1
		break
	case 5:
		temp := y * x
		intermediate = (temp & 0x1) + (temp % 3)
		break
	case 6:
		temp := y * x
		intermediate = ((temp & 0x1) + (temp % 3)) & 0x1
		break
	case 7:
		temp := y * x
		intermediate = ((temp % 3) + ((y + x) & 0x1)) & 0x1
		break
	default:
		return false, errors.Errorf("IllegalArgumentException: Invalid mask pattern: %d", maskPattern)
	}
	return (intermediate == 0), nil
}

func applyMaskPenaltyRule1Internal(matrix *ByteMatrix, isHorizontal bool) int {
	penalty := 0
	iLimit := matrix.GetWidth()
	jLimit := matrix.GetHeight()
	if isHorizontal {
		iLimit, jLimit = jLimit, iLimit
	}
	array := matrix.GetArray()
	for i := 0; i < iLimit; i++ {
		numSameBitCells := 0
		prevBit := -1
		for j := 0; j < jLimit; j++ {
			var bit int
			if isHorizontal {
				bit = int(array[i][j])
			} else {
				bit = int(array[j][i])
			}
			if bit == prevBit {
				numSameBitCells++
			} else {
				if numSameBitCells >= 5 {
					penalty += maskUtilN1 + (numSameBitCells - 5)
				}
				numSameBitCells = 1
				prevBit = bit
			}
		}
		if numSameBitCells >= 5 {
			penalty += maskUtilN1 + (numSameBitCells - 5)
		}
	}
	return penalty
}

type Reader struct {
	decoder *Decoder
}

func NewReader() symbology.Reader {
	return &Reader{NewDecoder()}
}

func (this *Reader) GetDecoder() *Decoder {
	return this.decoder
}

func (this *Reader) DecodeWithoutHints(image *model.BinaryBitmap) (*model.Result, error) {
	return this.Decode(image, nil)
}

func (this *Reader) Decode(image *model.BinaryBitmap, hints model.DecodeHints) (*model.Result, error) {
	var decoderResult *codec.DecoderResult
	var points []model.ResultPoint

	blackMatrix, e := image.GetBlackMatrix()
	if e != nil {
		return nil, e
	}
	if _, ok := hints[model.DecodeHintPureBarcode]; ok {
		bits, e := this.extractPureBits(blackMatrix)
		if e != nil {
			return nil, e
		}
		decoderResult, e = this.decoder.Decode(bits, hints)
		if e != nil {
			return nil, e
		}
		points = []model.ResultPoint{}
	} else {
		detectorResult, e := NewDetector(blackMatrix).Detect(hints)
		if e != nil {
			return nil, e
		}
		decoderResult, e = this.decoder.Decode(detectorResult.GetBits(), hints)
		if e != nil {
			return nil, e
		}
		points = detectorResult.GetPoints()
	}

	if metadata, ok := decoderResult.GetOther().(*DecoderMetaData); ok {
		metadata.ApplyMirroredCorrection(points)
	}

	result := model.NewResult(decoderResult.GetText(), decoderResult.GetRawBytes(), points, model.FormatQRCode)
	byteSegments := decoderResult.GetByteSegments()
	if len(byteSegments) > 0 {
		result.PutMetadata(model.MetadataByteSegments, byteSegments)
	}
	ecLevel := decoderResult.GetECLevel()
	if ecLevel != "" {
		result.PutMetadata(model.MetadataErrorCorrectionLevel, ecLevel)
	}
	if decoderResult.HasStructuredAppend() {
		result.PutMetadata(
			model.MetadataStructuredAppendSequence,
			decoderResult.GetStructuredAppendSequenceNumber())
		result.PutMetadata(
			model.MetadataStructuredAppendParity,
			decoderResult.GetStructuredAppendParity())
	}
	result.PutMetadata(
		model.MetadataSymbologyIdentifier, "]Q"+strconv.Itoa(decoderResult.GetSymbologyModifier()))
	return result, nil
}

func (this *Reader) Reset() {

}

func (this *Reader) extractPureBits(image *model.BitMatrix) (*model.BitMatrix, error) {

	leftTopBlack := image.GetTopLeftOnBit()
	rightBottomBlack := image.GetBottomRightOnBit()
	if leftTopBlack == nil || rightBottomBlack == nil {
		return nil, model.NewNotFoundException()
	}

	moduleSize, e := this.moduleSize(leftTopBlack, image)
	if e != nil {
		return nil, e
	}

	top := leftTopBlack[1]
	bottom := rightBottomBlack[1]
	left := leftTopBlack[0]
	right := rightBottomBlack[0]

	if left >= right || top >= bottom {
		return nil, model.NewNotFoundException(
			"(left,right)=(%v,%v), (top,bottom)=(%v,%v)", left, right, top, bottom)
	}

	if bottom-top != right-left {

		right = left + (bottom - top)
		if right >= image.GetWidth() {

			return nil, model.NewNotFoundException("right = %v, width = %v", right, image.GetWidth())
		}
	}

	matrixWidth := codec.Round(float64(right-left+1) / moduleSize)
	matrixHeight := codec.Round(float64(bottom-top+1) / moduleSize)
	if matrixWidth <= 0 || matrixHeight <= 0 {
		return nil, model.NewNotFoundException("matrixWidth/Height = %v, %v", matrixWidth, matrixHeight)
	}
	if matrixHeight != matrixWidth {

		return nil, model.NewNotFoundException("matrixWidth/Height = %v, %v", matrixWidth, matrixHeight)
	}

	nudge := int(moduleSize / 2.0)
	top += nudge
	left += nudge

	nudgedTooFarRight := left + int(float64(matrixWidth-1)*moduleSize) - right
	if nudgedTooFarRight > 0 {
		if nudgedTooFarRight > nudge {

			return nil, model.NewNotFoundException("Neither way fits")
		}
		left -= nudgedTooFarRight
	}

	nudgedTooFarDown := top + int(float64(matrixHeight-1)*moduleSize) - bottom
	if nudgedTooFarDown > 0 {
		if nudgedTooFarDown > nudge {

			return nil, model.NewNotFoundException("Neither way fits")
		}
		top -= nudgedTooFarDown
	}

	bits, _ := model.NewBitMatrix(matrixWidth, matrixHeight)
	for y := 0; y < matrixHeight; y++ {
		iOffset := top + int(float64(y)*moduleSize)
		for x := 0; x < matrixWidth; x++ {
			if image.Get(left+int(float64(x)*moduleSize), iOffset) {
				bits.Set(x, y)
			}
		}
	}
	return bits, nil
}

func (this *Reader) moduleSize(leftTopBlack []int, image *model.BitMatrix) (float64, error) {
	height := image.GetHeight()
	width := image.GetWidth()
	x := leftTopBlack[0]
	y := leftTopBlack[1]
	inBlack := true
	transitions := 0
	for x < width && y < height {
		if inBlack != image.Get(x, y) {
			transitions++
			if transitions == 5 {
				break
			}
			inBlack = !inBlack
		}
		x++
		y++
	}
	if x == width || y == height {
		return 0, model.NewNotFoundException()
	}
	return float64(x-leftTopBlack[0]) / 7.0, nil
}

var (
	noPoints = []model.ResultPoint{}
)

type MultiReader struct {
	*Reader
}

func NewMultiReader() symbology.MultipleBarcodeReader {
	return &MultiReader{NewReader().(*Reader)}
}

func (this *MultiReader) DecodeMultipleWithoutHint(image *model.BinaryBitmap) ([]*model.Result, error) {
	return this.DecodeMultiple(image, nil)
}

func (this *MultiReader) DecodeMultiple(image *model.BinaryBitmap, hints model.DecodeHints) ([]*model.Result, error) {
	results := make([]*model.Result, 0)
	matrix, e := image.GetBlackMatrix()
	if e != nil {
		return results, e
	}
	detectorResults, e := NewMultiDetector(matrix).DetectMulti(hints)
	if e != nil {
		return results, e
	}
	var lastErr error
	for _, detectorResult := range detectorResults {
		decoderResult, e := this.GetDecoder().Decode(detectorResult.GetBits(), hints)
		if e != nil {
			lastErr = e
			if _, ok := e.(model.ReaderException); ok {

				continue
			} else {
				return results, e
			}
		}
		points := detectorResult.GetPoints()

		if metadata, ok := decoderResult.GetOther().(*DecoderMetaData); ok {
			metadata.ApplyMirroredCorrection(points)
		}
		result := model.NewResult(decoderResult.GetText(), decoderResult.GetRawBytes(), points,
			model.FormatQRCode)
		byteSegments := decoderResult.GetByteSegments()
		if byteSegments != nil {
			result.PutMetadata(model.MetadataByteSegments, byteSegments)
		}
		ecLevel := decoderResult.GetECLevel()
		if ecLevel != "" {
			result.PutMetadata(model.MetadataErrorCorrectionLevel, ecLevel)
		}
		if decoderResult.HasStructuredAppend() {
			result.PutMetadata(model.MetadataStructuredAppendSequence,
				decoderResult.GetStructuredAppendSequenceNumber())
			result.PutMetadata(model.MetadataStructuredAppendParity,
				decoderResult.GetStructuredAppendParity())
		}
		result.PutMetadata(model.MetadataSymbologyIdentifier,
			"]Q"+strconv.Itoa(decoderResult.GetSymbologyModifier()))
		results = append(results, result)
	}
	if len(results) == 0 {
		if lastErr != nil {
			return results, lastErr
		}
		return results, model.NewNotFoundException()
	}
	results = processStructuredAppend(results)
	return results, nil
}

func processStructuredAppend(results []*model.Result) []*model.Result {
	hasSA := false

	for _, result := range results {
		metadata := result.GetResultMetadata()
		if _, ok := metadata[model.MetadataStructuredAppendSequence]; ok {
			hasSA = true
			break
		}
	}
	if !hasSA {
		return results
	}

	newResults := make([]*model.Result, 0)
	saResults := make([]*model.Result, 0)
	for _, result := range results {
		metadata := result.GetResultMetadata()
		if _, ok := metadata[model.MetadataStructuredAppendSequence]; ok {
			saResults = append(saResults, result)
		} else {
			newResults = append(newResults, result)
		}
	}

	sort.Slice(saResults, newSAComparator(saResults))
	concatedText := make([]byte, 0)
	rawBytesLen := 0
	byteSegmentLength := 0
	for _, saResult := range saResults {
		concatedText = append(concatedText, []byte(saResult.GetText())...)
		rawBytesLen += len(saResult.GetRawBytes())
		metadata := saResult.GetResultMetadata()
		if byteSegments, ok := metadata[model.MetadataByteSegments].([][]byte); ok {
			for _, segment := range byteSegments {
				byteSegmentLength += len(segment)
			}
		}
	}
	newRawBytes := make([]byte, rawBytesLen)
	newByteSegment := make([]byte, byteSegmentLength)
	newRawBytesIndex := 0
	byteSegmentIndex := 0
	for _, saResult := range saResults {
		copy(newRawBytes[newRawBytesIndex:], saResult.GetRawBytes())
		newRawBytesIndex += len(saResult.GetRawBytes())

		metadata := saResult.GetResultMetadata()
		if byteSegments, ok := metadata[model.MetadataByteSegments].([][]byte); ok {
			for _, segment := range byteSegments {
				copy(newByteSegment[byteSegmentIndex:], segment)
				byteSegmentIndex += len(segment)
			}
		}
	}
	newResult := model.NewResult(string(concatedText), newRawBytes, noPoints, model.FormatQRCode)
	if len(saResults) > 0 {
		for k, v := range saResults[0].GetResultMetadata() {
			if k == model.MetadataStructuredAppendSequence ||
				k == model.MetadataStructuredAppendParity ||
				k == model.MetadataByteSegments {
				continue
			}
			newResult.PutMetadata(k, v)
		}
	}
	if byteSegmentLength > 0 {
		byteSegmentList := [][]byte{newByteSegment}
		newResult.PutMetadata(model.MetadataByteSegments, byteSegmentList)
	}
	newResults = append(newResults, newResult)
	return newResults
}

func newSAComparator(results []*model.Result) func(int, int) bool {
	return func(a, b int) bool {
		aNumber, _ := results[a].GetResultMetadata()[model.MetadataStructuredAppendSequence].(int)
		bNumber, _ := results[b].GetResultMetadata()[model.MetadataStructuredAppendSequence].(int)
		return aNumber < bNumber
	}
}

type MultiDetector struct {
	*Detector
}

func NewMultiDetector(image *model.BitMatrix) *MultiDetector {
	return &MultiDetector{NewDetector(image)}
}

func (this *MultiDetector) DetectMulti(hints model.DecodeHints) ([]*codec.DetectorResult, error) {
	image := this.GetImage()
	resultPointCallback, _ := hints[model.DecodeHintNeedResultPointCallback].(model.ResultPointCallback)

	finder := NewMultiFinderPatternFinder(image, resultPointCallback)
	infos, e := finder.FindMulti(hints)
	if e != nil || len(infos) == 0 {
		return nil, model.WrapNotFoundException(e)
	}

	det := &Detector{image: image, resultPointCallback: resultPointCallback}
	result := make([]*codec.DetectorResult, 0)
	var lastErr error
	for _, info := range infos {
		r, e := det.ProcessFinderPatternInfo(info)
		if e != nil {
			lastErr = e
			continue
		}
		result = append(result, r)
	}
	if len(result) == 0 {
		if lastErr != nil {
			return nil, lastErr
		}
		return nil, model.NewNotFoundException()
	}
	return result, nil
}

type MultiFinderPatternFinder struct {
	*FinderPatternFinder
}

func ModuleSizeComparator(possibleCenters []*FinderPattern) func(int, int) bool {
	return func(i, j int) bool {
		center1 := possibleCenters[i]
		center2 := possibleCenters[j]
		value := center2.GetEstimatedModuleSize() - center1.GetEstimatedModuleSize()
		return value < 0
	}
}

func NewMultiFinderPatternFinder(image *model.BitMatrix, resultPointCallback model.ResultPointCallback) *MultiFinderPatternFinder {
	return &MultiFinderPatternFinder{NewFinderPatternFinder(image, resultPointCallback)}
}

func (this *MultiFinderPatternFinder) selectMultipleBestPatterns() ([][]*FinderPattern, error) {
	possibleCenters := this.GetPossibleCenters()
	size := len(possibleCenters)

	if size < 3 {

		return nil, model.NewNotFoundException("Couldn't find enough finder patterns (%d)", size)
	}

	if size == 3 {
		return [][]*FinderPattern{
			{
				possibleCenters[0],
				possibleCenters[1],
				possibleCenters[2],
			},
		}, nil
	}

	sort.Slice(possibleCenters, ModuleSizeComparator(possibleCenters))
	if size > maxMultiFinderPatternCenters {
		size = maxMultiFinderPatternCenters
	}

	results := make([][]*FinderPattern, 0)

	for i1 := 0; i1 < (size - 2); i1++ {
		p1 := possibleCenters[i1]
		if p1 == nil {
			continue
		}

		for i2 := i1 + 1; i2 < (size - 1); i2++ {
			p2 := possibleCenters[i2]
			if p2 == nil {
				continue
			}

			vModSize12 := (p1.GetEstimatedModuleSize() - p2.GetEstimatedModuleSize()) /
				math.Min(p1.GetEstimatedModuleSize(), p2.GetEstimatedModuleSize())
			vModSize12A := math.Abs(p1.GetEstimatedModuleSize() - p2.GetEstimatedModuleSize())
			if vModSize12A > diffModsizeCutoff && vModSize12 >= diffModsizeCutoffPercent {

				break
			}

			for i3 := i2 + 1; i3 < size; i3++ {
				p3 := possibleCenters[i3]
				if p3 == nil {
					continue
				}

				vModSize23 := (p2.GetEstimatedModuleSize() - p3.GetEstimatedModuleSize()) /
					math.Min(p2.GetEstimatedModuleSize(), p3.GetEstimatedModuleSize())
				vModSize23A := math.Abs(p2.GetEstimatedModuleSize() - p3.GetEstimatedModuleSize())
				if vModSize23A > diffModsizeCutoff && vModSize23 >= diffModsizeCutoffPercent {

					break
				}

				bl, tl, tr := model.OrderBestPatterns(p1, p2, p3)
				test := []*FinderPattern{
					bl.(*FinderPattern), tl.(*FinderPattern), tr.(*FinderPattern),
				}

				info := NewFinderPatternInfo(test[0], test[1], test[2])
				dA := model.Distance(info.GetTopLeft(), info.GetBottomLeft())
				dC := model.Distance(info.GetTopRight(), info.GetBottomLeft())
				dB := model.Distance(info.GetTopLeft(), info.GetTopRight())

				estimatedModuleCount := (dA + dB) / (p1.GetEstimatedModuleSize() * 2.0)
				if estimatedModuleCount > maxModuleCountPerEdge ||
					estimatedModuleCount < minModuleCountPerEdge {
					continue
				}

				vABBC := math.Abs((dA - dB) / math.Min(dA, dB))
				if vABBC >= 0.1 {
					continue
				}

				dCpy := math.Sqrt(dA*dA + dB*dB)

				vPyC := math.Abs((dC - dCpy) / math.Min(dC, dCpy))

				if vPyC >= 0.1 {
					continue
				}

				results = append(results, test)
				if len(results) >= maxMultiPatternResults {
					return results, nil
				}
			}
		}
	}

	if len(results) > 0 {
		return results, nil
	}

	return nil, model.NewNotFoundException()
}

func (this *MultiFinderPatternFinder) FindMulti(hints model.DecodeHints) ([]*FinderPatternInfo, error) {
	_, tryHarder := hints[model.DecodeHintTryHarder]
	image := this.GetImage()
	maxI := image.GetHeight()
	maxJ := image.GetWidth()

	iSkip := (3 * maxI) / (4 * finderPatternFinderMaxModules)
	if iSkip < finderPatternFinderMinSkip || tryHarder {
		iSkip = finderPatternFinderMinSkip
	}

	stateCount := make([]int, 5)
	for i := iSkip - 1; i < maxI; i += iSkip {
		doClearCounts(stateCount)
		currentState := 0
		for j := 0; j < maxJ; j++ {
			if image.Get(j, i) {

				if (currentState & 1) == 1 {
					currentState++
				}
				stateCount[currentState]++
			} else {
				if (currentState & 1) == 0 {
					if currentState == 4 {
						if foundPatternCross(stateCount) &&
							this.HandlePossibleCenter(stateCount, i, j) {

							currentState = 0
							doClearCounts(stateCount)
						} else {
							doShiftCounts2(stateCount)
							currentState = 3
						}
					} else {
						currentState++
						stateCount[currentState]++
					}
				} else {
					stateCount[currentState]++
				}
			}
		}

		if foundPatternCross(stateCount) {
			this.HandlePossibleCenter(stateCount, i, maxJ)
		}
	}
	patternInfo, e := this.selectMultipleBestPatterns()
	if e != nil {
		return nil, e
	}
	result := make([]*FinderPatternInfo, 0)
	for _, pattern := range patternInfo {
		bl, tl, tr := model.OrderBestPatterns(pattern[0], pattern[1], pattern[2])
		result = append(result, NewFinderPatternInfo(
			bl.(*FinderPattern), tl.(*FinderPattern), tr.(*FinderPattern)))
	}

	return result, nil
}

type Version struct {
	versionNumber           int
	alignmentPatternCenters []int
	ecBlocks                []ECBlocks
	totalCodewords          int
}

var versionDecodeInfo = []int{
	0x07C94, 0x085BC, 0x09A99, 0x0A4D3, 0x0BBF6,
	0x0C762, 0x0D847, 0x0E60D, 0x0F928, 0x10B78,
	0x1145D, 0x12A17, 0x13532, 0x149A6, 0x15683,
	0x168C9, 0x177EC, 0x18EC4, 0x191E1, 0x1AFAB,
	0x1B08E, 0x1CC1A, 0x1D33F, 0x1ED75, 0x1F250,
	0x209D5, 0x216F0, 0x228BA, 0x2379F, 0x24B0B,
	0x2542E, 0x26A64, 0x27541, 0x28C69,
}

func NewVersion(versionNumber int, alignmentPatternCenters []int, ecBlocks ...ECBlocks) *Version {
	total := 0
	ecCodewords := ecBlocks[0].GetECCodewordsPerBlock()
	ecbArray := ecBlocks[0].GetECBlocks()
	for _, ecBlock := range ecbArray {
		total += ecBlock.GetCount() * (ecBlock.GetDataCodewords() + ecCodewords)
	}
	return &Version{
		versionNumber,
		alignmentPatternCenters,
		ecBlocks,
		total}
}

func (v *Version) GetVersionNumber() int {
	return v.versionNumber
}

func (v *Version) GetAlignmentPatternCenters() []int {
	return v.alignmentPatternCenters
}

func (v *Version) GetTotalCodewords() int {
	return v.totalCodewords
}

func (v *Version) GetDimensionForVersion() int {
	return 17 + 4*v.versionNumber
}

func (v *Version) GetECBlocksForLevel(ecLevel ErrorCorrectionLevel) *ECBlocks {
	switch ecLevel {
	case ECLevelL:
		return &v.ecBlocks[0]
	case ECLevelM:
		return &v.ecBlocks[1]
	case ECLevelQ:
		return &v.ecBlocks[2]
	case ECLevelH:
		return &v.ecBlocks[3]
	}
	return nil
}

func GetProvisionalVersionForDimension(dimension int) (*Version, error) {
	if dimension%4 != 1 {
		return nil, errors.Errorf("dimengion = %v", dimension)
	}
	return GetVersionForNumber((dimension - 17) / 4)
}

func GetVersionForNumber(versionNumber int) (*Version, error) {
	if versionNumber < 1 || versionNumber > 40 {
		return nil, errors.Errorf("IllegalArgumentException: versionNumber = %d", versionNumber)
	}
	return versions[versionNumber-1], nil
}

func decodeVersionInformation(versionBits int) (*Version, error) {
	bestDifference := math.MaxInt32
	bestVersion := 0
	for i, targetVersion := range versionDecodeInfo {
		if targetVersion == versionBits {
			return GetVersionForNumber(i + 7)
		}
		bitsDifference := numBitsDiffering(uint(versionBits), uint(targetVersion))
		if bitsDifference < bestDifference {
			bestVersion = i + 7
			bestDifference = bitsDifference
		}
	}

	if bestDifference <= 3 {
		return GetVersionForNumber(bestVersion)
	}

	return nil, errors.Errorf("we didn't find a close enough match 0x%x", versionBits)
}

func (v *Version) buildFunctionPattern() (*model.BitMatrix, error) {
	dimension := v.GetDimensionForVersion()
	bitMatrix, e := model.NewSquareBitMatrix(dimension)
	if e != nil {
		return nil, e
	}

	bitMatrix.SetRegion(0, 0, 9, 9)
	bitMatrix.SetRegion(dimension-8, 0, 8, 9)
	bitMatrix.SetRegion(0, dimension-8, 9, 8)

	max := len(v.alignmentPatternCenters)
	for x := 0; x < max; x++ {
		i := v.alignmentPatternCenters[x] - 2
		for y := 0; y < max; y++ {
			if (x == 0 && (y == 0 || y == max-1)) || (x == max-1 && y == 0) {
				continue
			}
			bitMatrix.SetRegion(v.alignmentPatternCenters[y]-2, i, 5, 5)
		}
	}

	bitMatrix.SetRegion(6, 9, 1, dimension-17)
	bitMatrix.SetRegion(9, 6, dimension-17, 1)

	if v.versionNumber > 6 {
		bitMatrix.SetRegion(dimension-11, 0, 3, 6)
		bitMatrix.SetRegion(0, dimension-11, 6, 3)
	}

	return bitMatrix, nil
}

type ECBlocks struct {
	ecCodewordsPerBlock int
	ecBlocks            []ECB
}

func (b *ECBlocks) GetECCodewordsPerBlock() int {
	return b.ecCodewordsPerBlock
}

func (b *ECBlocks) GetNumBlocks() int {
	total := 0
	for _, ecBlock := range b.ecBlocks {
		total += ecBlock.GetCount()
	}
	return total
}

func (b *ECBlocks) GetTotalECCodewords() int {
	return b.ecCodewordsPerBlock * b.GetNumBlocks()
}

func (b *ECBlocks) GetECBlocks() []ECB {
	return b.ecBlocks
}

type ECB struct {
	count         int
	dataCodewords int
}

func (e ECB) GetCount() int {
	return e.count
}

func (e ECB) GetDataCodewords() int {
	return e.dataCodewords
}

func (this *Version) String() string {
	if this == nil {
		return ""
	}
	return strconv.Itoa(this.versionNumber)
}

var versions = []*Version{
	NewVersion(1, []int{},
		ECBlocks{7, []ECB{{1, 19}}},
		ECBlocks{10, []ECB{{1, 16}}},
		ECBlocks{13, []ECB{{1, 13}}},
		ECBlocks{17, []ECB{{1, 9}}}),
	NewVersion(2, []int{6, 18},
		ECBlocks{10, []ECB{{1, 34}}},
		ECBlocks{16, []ECB{{1, 28}}},
		ECBlocks{22, []ECB{{1, 22}}},
		ECBlocks{28, []ECB{{1, 16}}}),
	NewVersion(3, []int{6, 22},
		ECBlocks{15, []ECB{{1, 55}}},
		ECBlocks{26, []ECB{{1, 44}}},
		ECBlocks{18, []ECB{{2, 17}}},
		ECBlocks{22, []ECB{{2, 13}}}),
	NewVersion(4, []int{6, 26},
		ECBlocks{20, []ECB{{1, 80}}},
		ECBlocks{18, []ECB{{2, 32}}},
		ECBlocks{26, []ECB{{2, 24}}},
		ECBlocks{16, []ECB{{4, 9}}}),
	NewVersion(5, []int{6, 30},
		ECBlocks{26, []ECB{{1, 108}}},
		ECBlocks{24, []ECB{{2, 43}}},
		ECBlocks{18, []ECB{{2, 15}, {2, 16}}},
		ECBlocks{22, []ECB{{2, 11}, {2, 12}}}),
	NewVersion(6, []int{6, 34},
		ECBlocks{18, []ECB{{2, 68}}},
		ECBlocks{16, []ECB{{4, 27}}},
		ECBlocks{24, []ECB{{4, 19}}},
		ECBlocks{28, []ECB{{4, 15}}}),
	NewVersion(7, []int{6, 22, 38},
		ECBlocks{20, []ECB{{2, 78}}},
		ECBlocks{18, []ECB{{4, 31}}},
		ECBlocks{18, []ECB{{2, 14}, {4, 15}}},
		ECBlocks{26, []ECB{{4, 13}, {1, 14}}}),
	NewVersion(8, []int{6, 24, 42},
		ECBlocks{24, []ECB{{2, 97}}},
		ECBlocks{22, []ECB{{2, 38}, {2, 39}}},
		ECBlocks{22, []ECB{{4, 18}, {2, 19}}},
		ECBlocks{26, []ECB{{4, 14}, {2, 15}}}),
	NewVersion(9, []int{6, 26, 46},
		ECBlocks{30, []ECB{{2, 116}}},
		ECBlocks{22, []ECB{{3, 36}, {2, 37}}},
		ECBlocks{20, []ECB{{4, 16}, {4, 17}}},
		ECBlocks{24, []ECB{{4, 12}, {4, 13}}}),
	NewVersion(10, []int{6, 28, 50},
		ECBlocks{18, []ECB{{2, 68}, {2, 69}}},
		ECBlocks{26, []ECB{{4, 43}, {1, 44}}},
		ECBlocks{24, []ECB{{6, 19}, {2, 20}}},
		ECBlocks{28, []ECB{{6, 15}, {2, 16}}}),
	NewVersion(11, []int{6, 30, 54},
		ECBlocks{20, []ECB{{4, 81}}},
		ECBlocks{30, []ECB{{1, 50}, {4, 51}}},
		ECBlocks{28, []ECB{{4, 22}, {4, 23}}},
		ECBlocks{24, []ECB{{3, 12}, {8, 13}}}),
	NewVersion(12, []int{6, 32, 58},
		ECBlocks{24, []ECB{{2, 92}, {2, 93}}},
		ECBlocks{22, []ECB{{6, 36}, {2, 37}}},
		ECBlocks{26, []ECB{{4, 20}, {6, 21}}},
		ECBlocks{28, []ECB{{7, 14}, {4, 15}}}),
	NewVersion(13, []int{6, 34, 62},
		ECBlocks{26, []ECB{{4, 107}}},
		ECBlocks{22, []ECB{{8, 37}, {1, 38}}},
		ECBlocks{24, []ECB{{8, 20}, {4, 21}}},
		ECBlocks{22, []ECB{{12, 11}, {4, 12}}}),
	NewVersion(14, []int{6, 26, 46, 66},
		ECBlocks{30, []ECB{{3, 115}, {1, 116}}},
		ECBlocks{24, []ECB{{4, 40}, {5, 41}}},
		ECBlocks{20, []ECB{{11, 16}, {5, 17}}},
		ECBlocks{24, []ECB{{11, 12}, {5, 13}}}),
	NewVersion(15, []int{6, 26, 48, 70},
		ECBlocks{22, []ECB{{5, 87}, {1, 88}}},
		ECBlocks{24, []ECB{{5, 41}, {5, 42}}},
		ECBlocks{30, []ECB{{5, 24}, {7, 25}}},
		ECBlocks{24, []ECB{{11, 12}, {7, 13}}}),
	NewVersion(16, []int{6, 26, 50, 74},
		ECBlocks{24, []ECB{{5, 98}, {1, 99}}},
		ECBlocks{28, []ECB{{7, 45}, {3, 46}}},
		ECBlocks{24, []ECB{{15, 19}, {2, 20}}},
		ECBlocks{30, []ECB{{3, 15}, {13, 16}}}),
	NewVersion(17, []int{6, 30, 54, 78},
		ECBlocks{28, []ECB{{1, 107}, {5, 108}}},
		ECBlocks{28, []ECB{{10, 46}, {1, 47}}},
		ECBlocks{28, []ECB{{1, 22}, {15, 23}}},
		ECBlocks{28, []ECB{{2, 14}, {17, 15}}}),
	NewVersion(18, []int{6, 30, 56, 82},
		ECBlocks{30, []ECB{{5, 120}, {1, 121}}},
		ECBlocks{26, []ECB{{9, 43}, {4, 44}}},
		ECBlocks{28, []ECB{{17, 22}, {1, 23}}},
		ECBlocks{28, []ECB{{2, 14}, {19, 15}}}),
	NewVersion(19, []int{6, 30, 58, 86},
		ECBlocks{28, []ECB{{3, 113}, {4, 114}}},
		ECBlocks{26, []ECB{{3, 44}, {11, 45}}},
		ECBlocks{26, []ECB{{17, 21}, {4, 22}}},
		ECBlocks{26, []ECB{{9, 13}, {16, 14}}}),
	NewVersion(20, []int{6, 34, 62, 90},
		ECBlocks{28, []ECB{{3, 107}, {5, 108}}},
		ECBlocks{26, []ECB{{3, 41}, {13, 42}}},
		ECBlocks{30, []ECB{{15, 24}, {5, 25}}},
		ECBlocks{28, []ECB{{15, 15}, {10, 16}}}),
	NewVersion(21, []int{6, 28, 50, 72, 94},
		ECBlocks{28, []ECB{{4, 116}, {4, 117}}},
		ECBlocks{26, []ECB{{17, 42}}},
		ECBlocks{28, []ECB{{17, 22}, {6, 23}}},
		ECBlocks{30, []ECB{{19, 16}, {6, 17}}}),
	NewVersion(22, []int{6, 26, 50, 74, 98},
		ECBlocks{28, []ECB{{2, 111}, {7, 112}}},
		ECBlocks{28, []ECB{{17, 46}}},
		ECBlocks{30, []ECB{{7, 24}, {16, 25}}},
		ECBlocks{24, []ECB{{34, 13}}}),
	NewVersion(23, []int{6, 30, 54, 78, 102},
		ECBlocks{30, []ECB{{4, 121}, {5, 122}}},
		ECBlocks{28, []ECB{{4, 47}, {14, 48}}},
		ECBlocks{30, []ECB{{11, 24}, {14, 25}}},
		ECBlocks{30, []ECB{{16, 15}, {14, 16}}}),
	NewVersion(24, []int{6, 28, 54, 80, 106},
		ECBlocks{30, []ECB{{6, 117}, {4, 118}}},
		ECBlocks{28, []ECB{{6, 45}, {14, 46}}},
		ECBlocks{30, []ECB{{11, 24}, {16, 25}}},
		ECBlocks{30, []ECB{{30, 16}, {2, 17}}}),
	NewVersion(25, []int{6, 32, 58, 84, 110},
		ECBlocks{26, []ECB{{8, 106}, {4, 107}}},
		ECBlocks{28, []ECB{{8, 47}, {13, 48}}},
		ECBlocks{30, []ECB{{7, 24}, {22, 25}}},
		ECBlocks{30, []ECB{{22, 15}, {13, 16}}}),
	NewVersion(26, []int{6, 30, 58, 86, 114},
		ECBlocks{28, []ECB{{10, 114}, {2, 115}}},
		ECBlocks{28, []ECB{{19, 46}, {4, 47}}},
		ECBlocks{28, []ECB{{28, 22}, {6, 23}}},
		ECBlocks{30, []ECB{{33, 16}, {4, 17}}}),
	NewVersion(27, []int{6, 34, 62, 90, 118},
		ECBlocks{30, []ECB{{8, 122}, {4, 123}}},
		ECBlocks{28, []ECB{{22, 45}, {3, 46}}},
		ECBlocks{30, []ECB{{8, 23}, {26, 24}}},
		ECBlocks{30, []ECB{{12, 15}, {28, 16}}}),
	NewVersion(28, []int{6, 26, 50, 74, 98, 122},
		ECBlocks{30, []ECB{{3, 117}, {10, 118}}},
		ECBlocks{28, []ECB{{3, 45}, {23, 46}}},
		ECBlocks{30, []ECB{{4, 24}, {31, 25}}},
		ECBlocks{30, []ECB{{11, 15}, {31, 16}}}),
	NewVersion(29, []int{6, 30, 54, 78, 102, 126},
		ECBlocks{30, []ECB{{7, 116}, {7, 117}}},
		ECBlocks{28, []ECB{{21, 45}, {7, 46}}},
		ECBlocks{30, []ECB{{1, 23}, {37, 24}}},
		ECBlocks{30, []ECB{{19, 15}, {26, 16}}}),
	NewVersion(30, []int{6, 26, 52, 78, 104, 130},
		ECBlocks{30, []ECB{{5, 115}, {10, 116}}},
		ECBlocks{28, []ECB{{19, 47}, {10, 48}}},
		ECBlocks{30, []ECB{{15, 24}, {25, 25}}},
		ECBlocks{30, []ECB{{23, 15}, {25, 16}}}),
	NewVersion(31, []int{6, 30, 56, 82, 108, 134},
		ECBlocks{30, []ECB{{13, 115}, {3, 116}}},
		ECBlocks{28, []ECB{{2, 46}, {29, 47}}},
		ECBlocks{30, []ECB{{42, 24}, {1, 25}}},
		ECBlocks{30, []ECB{{23, 15}, {28, 16}}}),
	NewVersion(32, []int{6, 34, 60, 86, 112, 138},
		ECBlocks{30, []ECB{{17, 115}}},
		ECBlocks{28, []ECB{{10, 46}, {23, 47}}},
		ECBlocks{30, []ECB{{10, 24}, {35, 25}}},
		ECBlocks{30, []ECB{{19, 15}, {35, 16}}}),
	NewVersion(33, []int{6, 30, 58, 86, 114, 142},
		ECBlocks{30, []ECB{{17, 115}, {1, 116}}},
		ECBlocks{28, []ECB{{14, 46}, {21, 47}}},
		ECBlocks{30, []ECB{{29, 24}, {19, 25}}},
		ECBlocks{30, []ECB{{11, 15}, {46, 16}}}),
	NewVersion(34, []int{6, 34, 62, 90, 118, 146},
		ECBlocks{30, []ECB{{13, 115}, {6, 116}}},
		ECBlocks{28, []ECB{{14, 46}, {23, 47}}},
		ECBlocks{30, []ECB{{44, 24}, {7, 25}}},
		ECBlocks{30, []ECB{{59, 16}, {1, 17}}}),
	NewVersion(35, []int{6, 30, 54, 78, 102, 126, 150},
		ECBlocks{30, []ECB{{12, 121}, {7, 122}}},
		ECBlocks{28, []ECB{{12, 47}, {26, 48}}},
		ECBlocks{30, []ECB{{39, 24}, {14, 25}}},
		ECBlocks{30, []ECB{{22, 15}, {41, 16}}}),
	NewVersion(36, []int{6, 24, 50, 76, 102, 128, 154},
		ECBlocks{30, []ECB{{6, 121}, {14, 122}}},
		ECBlocks{28, []ECB{{6, 47}, {34, 48}}},
		ECBlocks{30, []ECB{{46, 24}, {10, 25}}},
		ECBlocks{30, []ECB{{2, 15}, {64, 16}}}),
	NewVersion(37, []int{6, 28, 54, 80, 106, 132, 158},
		ECBlocks{30, []ECB{{17, 122}, {4, 123}}},
		ECBlocks{28, []ECB{{29, 46}, {14, 47}}},
		ECBlocks{30, []ECB{{49, 24}, {10, 25}}},
		ECBlocks{30, []ECB{{24, 15}, {46, 16}}}),
	NewVersion(38, []int{6, 32, 58, 84, 110, 136, 162},
		ECBlocks{30, []ECB{{4, 122}, {18, 123}}},
		ECBlocks{28, []ECB{{13, 46}, {32, 47}}},
		ECBlocks{30, []ECB{{48, 24}, {14, 25}}},
		ECBlocks{30, []ECB{{42, 15}, {32, 16}}}),
	NewVersion(39, []int{6, 26, 54, 82, 110, 138, 166},
		ECBlocks{30, []ECB{{20, 117}, {4, 118}}},
		ECBlocks{28, []ECB{{40, 47}, {7, 48}}},
		ECBlocks{30, []ECB{{43, 24}, {22, 25}}},
		ECBlocks{30, []ECB{{10, 15}, {67, 16}}}),
	NewVersion(40, []int{6, 30, 58, 86, 114, 142, 170},
		ECBlocks{30, []ECB{{19, 118}, {6, 119}}},
		ECBlocks{28, []ECB{{18, 47}, {31, 48}}},
		ECBlocks{30, []ECB{{34, 24}, {34, 25}}},
		ECBlocks{30, []ECB{{20, 15}, {61, 16}}}),
}

type Mode struct {
	characterCountBitsForVersions []int
	bits                          int
}

var (
	ModeTerminator         = NewMode([]int{0, 0, 0}, 0x00)
	ModeNumeric            = NewMode([]int{10, 12, 14}, 0x01)
	ModeAlphanumeric       = NewMode([]int{9, 11, 13}, 0x02)
	ModeStructuredAppend   = NewMode([]int{0, 0, 0}, 0x03)
	ModeByte               = NewMode([]int{8, 16, 16}, 0x04)
	ModeECI                = NewMode([]int{0, 0, 0}, 0x07)
	ModeKanji              = NewMode([]int{8, 10, 12}, 0x08)
	ModeFNC1FirstPosition  = NewMode([]int{0, 0, 0}, 0x05)
	ModeFNC1SecondPosition = NewMode([]int{0, 0, 0}, 0x09)

	ModeHanzi = NewMode([]int{8, 10, 12}, 0x0D)
)

func NewMode(characterCountBitsForVersions []int, bits int) *Mode {
	return &Mode{characterCountBitsForVersions, bits}
}

func ModeForBits(bits int) (*Mode, error) {
	switch bits {
	case 0x0:
		return ModeTerminator, nil
	case 0x1:
		return ModeNumeric, nil
	case 0x2:
		return ModeAlphanumeric, nil
	case 0x3:
		return ModeStructuredAppend, nil
	case 0x4:
		return ModeByte, nil
	case 0x5:
		return ModeFNC1FirstPosition, nil
	case 0x7:
		return ModeECI, nil
	case 0x8:
		return ModeKanji, nil
	case 0x9:
		return ModeFNC1SecondPosition, nil
	case 0xD:

		return ModeHanzi, nil
	default:
		return nil, errors.New("IllegalArgumentException")
	}
}

func (this *Mode) GetCharacterCountBits(version *Version) int {
	number := version.GetVersionNumber()
	var offset int
	if number <= 9 {
		offset = 0
	} else if number <= 26 {
		offset = 1
	} else {
		offset = 2
	}
	return this.characterCountBitsForVersions[offset]
}

func (this *Mode) GetBits() int {
	return this.bits
}

func (this *Mode) String() string {
	switch this {
	case ModeTerminator:
		return "TERMINATOR"
	case ModeNumeric:
		return "NUMERIC"
	case ModeAlphanumeric:
		return "ALPHANUMERIC"
	case ModeStructuredAppend:
		return "STRUCTURED_APPEND"
	case ModeByte:
		return "BYTE"
	case ModeECI:
		return "ECI"
	case ModeKanji:
		return "KANJI"
	case ModeFNC1FirstPosition:
		return "FNC1_FIRST_POSITION"
	case ModeFNC1SecondPosition:
		return "FNC1_SECOND_POSITION"
	case ModeHanzi:
		return "HANZI"
	default:
		return ""
	}
}

type Writer struct{}

func NewWriter() *Writer {
	return &Writer{}
}

func (this *Writer) EncodeWithoutHint(
	contents string, format model.BarcodeFormat, width, height int) (*model.BitMatrix, error) {
	return this.Encode(contents, format, width, height, nil)
}

func (this *Writer) Encode(
	contents string, format model.BarcodeFormat, width, height int,
	hints model.EncodeHints) (*model.BitMatrix, error) {

	if len(contents) == 0 {
		return nil, model.NewWriterException("IllegalArgumentException: Found empty contents")
	}

	if format != model.FormatQRCode {
		return nil, model.NewWriterException(
			"IllegalArgumentException: Can only encode QR_CODE, but got %v", format)
	}

	if width < 0 || height < 0 {
		return nil, model.NewWriterException(
			"IllegalArgumentException: Requested dimensions are too small: %vx%v", width, height)
	}

	errorCorrectionLevel := ECLevelL
	quietZone := qrcodeWriter_QUIET_ZONE_SIZE
	if hints != nil {
		if ec, ok := hints[model.EncodeHintErrorCorrection]; ok {
			if ecl, ok := ec.(ErrorCorrectionLevel); ok {
				errorCorrectionLevel = ecl
			} else if str, ok := ec.(string); ok {
				ecl, e := ParseECLevel(str)
				if e != nil {
					return nil, model.NewWriterException("EncodeHintType_ERROR_CORRECTION: %w", e)
				}
				errorCorrectionLevel = ecl
			} else {
				return nil, model.NewWriterException(
					"IllegalArgumentException: EncodeHintType_ERROR_CORRECTION %v", ec)
			}
		}
		if m, ok := hints[model.EncodeHintMargin]; ok {
			if qz, ok := m.(int); ok {
				quietZone = qz
			} else if str, ok := m.(string); ok {
				qz, e := strconv.Atoi(str)
				if e != nil {
					return nil, model.NewWriterException("EncodeHintType_MARGIN = \"%v\": %w", m, e)
				}
				quietZone = qz
			} else {
				return nil, model.NewWriterException(
					"IllegalArgumentException: EncodeHintType_MARGIN %v", m)
			}
		}
	}

	if quietZone < 0 {
		return nil, model.NewWriterException(
			"IllegalArgumentException: EncodeHintType_MARGIN %v", quietZone)
	}
	code, e := Encode(contents, errorCorrectionLevel, hints)
	if e != nil {
		return nil, e
	}
	return renderResult(code, width, height, quietZone)
}

func renderResult(code *Code, width, height, quietZone int) (*model.BitMatrix, error) {
	input := code.GetMatrix()
	if input == nil {
		return nil, model.NewWriterException("IllegalStateException")
	}
	inputWidth := input.GetWidth()
	inputHeight := input.GetHeight()
	qrWidth := inputWidth + (quietZone * 2)
	qrHeight := inputHeight + (quietZone * 2)
	if qrWidth <= 0 || qrHeight <= 0 {
		return nil, model.NewWriterException(
			"IllegalArgumentException: Invalid dimensions %vx%v", qrWidth, qrHeight)
	}
	outputWidth := qrWidth
	if outputWidth < width {
		outputWidth = width
	}
	outputHeight := qrHeight
	if outputHeight < height {
		outputHeight = height
	}

	multiple := outputWidth / qrWidth
	if h := outputHeight / qrHeight; multiple > h {
		multiple = h
	}

	leftPadding := (outputWidth - (inputWidth * multiple)) / 2
	topPadding := (outputHeight - (inputHeight * multiple)) / 2

	output, e := model.NewBitMatrix(outputWidth, outputHeight)
	if e != nil {
		return nil, model.WrapWriterException(e)
	}

	for inputY, outputY := 0, topPadding; inputY < inputHeight; inputY, outputY = inputY+1, outputY+multiple {

		for inputX, outputX := 0, leftPadding; inputX < inputWidth; inputX, outputX = inputX+1, outputX+multiple {
			if input.Get(inputX, inputY) == 1 {
				if e := output.SetRegion(outputX, outputY, multiple, multiple); e != nil {
					return nil, model.WrapWriterException(e)
				}
			}
		}
	}

	return output, nil
}
