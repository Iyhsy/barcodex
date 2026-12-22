package linear

import (
	"fmt"
	"github.com/Iyhsy/barcodex/codec"
	"github.com/Iyhsy/barcodex/model"
	"github.com/Iyhsy/barcodex/symbology"
	"math"
	"strconv"
	"strings"
	"sync"
)

const (
	codabarMaxAcceptable = 2.0

	codabarPadding = 1.5

	codabarAlphabet = "0123456789-$:/.+ABCD"

	codabarMinCharacterLength = 3

	code128MAX_AVG_VARIANCE        = 0.25
	code128MAX_INDIVIDUAL_VARIANCE = 0.7

	code128CODE_SHIFT = 98

	code128CODE_CODE_C = 99
	code128CODE_CODE_B = 100
	code128CODE_CODE_A = 101

	code128CODE_FNC_1   = 102
	code128CODE_FNC_2   = 97
	code128CODE_FNC_3   = 96
	code128CODE_FNC_4_A = 101
	code128CODE_FNC_4_B = 100

	code128CODE_START_A = 103
	code128CODE_START_B = 104
	code128CODE_START_C = 105
	code128CODE_STOP    = 106

	code128ESCAPE_FNC_1 = '\u00f1'
	code128ESCAPE_FNC_2 = '\u00f2'
	code128ESCAPE_FNC_3 = '\u00f3'
	code128ESCAPE_FNC_4 = '\u00f4'

	code128CType_UNCODABLE = code128CType(iota - 23)
	code128CType_ONE_DIGIT
	code128CType_TWO_DIGITS
	code128CType_FNC_1

	code39AlphabetString = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ-. $/+%"

	code39AsteriskEncoding = 0x094

	code93AlphabetString = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ-. $/+%abcd*"

	itfReader_MAX_AVG_VARIANCE        = 0.38
	itfReader_MAX_INDIVIDUAL_VARIANCE = 0.5

	itfReader_W = 3
	itfReader_w = 2
	itfReader_N = 1

	itfWriter_W = 3
	itfWriter_N = 1

	rssReader_MAX_AVG_VARIANCE        = 0.2
	rssReader_MAX_INDIVIDUAL_VARIANCE = 0.45

	rssReader_MIN_FINDER_PATTERN_RATIO = 9.5 / 12.0
	rssReader_MAX_FINDER_PATTERN_RATIO = 12.5 / 14.0

	upceanMaxAvgVariance        = 0.48
	upceanMaxIndividualVariance = 0.7

	ean13Writer_CODE_WIDTH = 3 +
		(7 * 6) +
		5 +
		(7 * 6) +
		3

	ean8Writer_CODE_WIDTH = 3 +
		(7 * 4) +
		5 +
		(7 * 4) +
		3

	upcEWriter_CODE_WIDTH = 3 +
		(7 * 6) +
		6
)

type RowDecoder interface {
	DecodeRow(rowNumber int, row *model.BitArray, hints model.DecodeHints) (*model.Result, error)
}

type RowReader struct {
	RowDecoder
	mu sync.Mutex
}

func NewRowReader(rowDecoder RowDecoder) *RowReader {
	return &RowReader{RowDecoder: rowDecoder}
}

func (this *RowReader) DecodeWithoutHints(image *model.BinaryBitmap) (*model.Result, error) {
	return this.Decode(image, nil)
}

func (this *RowReader) Decode(
	image *model.BinaryBitmap, hints model.DecodeHints) (*model.Result, error) {
	this.mu.Lock()
	defer this.mu.Unlock()
	result, e := this.doDecode(image, hints)
	if e == nil {
		return result, nil
	}

	if _, ok := e.(model.NotFoundException); !ok {
		return nil, e
	}

	_, tryHarder := hints[model.DecodeHintTryHarder]
	if !(tryHarder && image.IsRotateSupported()) {
		return nil, e
	}

	rotatedImage, e := image.RotateCounterClockwise()
	if e != nil {
		return nil, model.WrapReaderException(e)
	}

	result, e = this.doDecode(rotatedImage, hints)
	if e != nil {
		return nil, e
	}

	metadata := result.GetResultMetadata()
	orientation := 270
	if o, ok := metadata[model.MetadataOrientation]; ok {

		orientation = (orientation + o.(int)) % 360
	}
	result.PutMetadata(model.MetadataOrientation, orientation)

	points := result.GetResultPoints()
	if len(points) > 0 {
		height := float64(rotatedImage.GetHeight())
		for i := 0; i < len(points); i++ {
			points[i] = model.NewResultPoint(height-points[i].GetY()-1, points[i].GetX())
		}
	}
	return result, nil
}

func (this *RowReader) Reset() {

}

func (this *RowReader) doDecode(
	image *model.BinaryBitmap, hints model.DecodeHints) (*model.Result, error) {
	if resetter, ok := this.RowDecoder.(interface{ Reset() }); ok {
		resetter.Reset()
	}
	width := image.GetWidth()
	height := image.GetHeight()
	row := model.NewBitArray(width)

	_, tryHarder := hints[model.DecodeHintTryHarder]
	rowStep := height >> 5
	if tryHarder {
		rowStep = height >> 8
	}
	rowStep = max(1, rowStep)
	var maxLines int
	if tryHarder {
		maxLines = height
	} else {
		maxLines = 15
	}

	middle := height / 2
	for x := 0; x < maxLines; x++ {

		rowStepsAboveOrBelow := (x + 1) / 2
		isAbove := (x & 0x01) == 0
		rowNumber := middle
		if isAbove {
			rowNumber += rowStep * rowStepsAboveOrBelow
		} else {
			rowNumber -= rowStep * rowStepsAboveOrBelow
		}
		if rowNumber < 0 || rowNumber >= height {

			break
		}

		row, e := image.GetBlackRow(rowNumber, row)
		if e != nil {
			if _, ok := e.(model.NotFoundException); ok {
				continue
			} else {
				return nil, model.WrapReaderException(e)
			}
		}

		for attempt := 0; attempt < 2; attempt++ {
			if attempt == 1 {
				row.Reverse()

				if _, ok := hints[model.DecodeHintNeedResultPointCallback]; ok {
					newHints := make(model.DecodeHints)
					for k, v := range hints {
						if k != model.DecodeHintNeedResultPointCallback {
							newHints[k] = v
						}
					}
					hints = newHints
				}
			}

			result, e := this.DecodeRow(rowNumber, row, hints)

			if e == nil && attempt == 1 {

				if attempt == 1 {

					result.PutMetadata(model.MetadataOrientation, 180)

					points := result.GetResultPoints()
					if len(points) >= 2 {
						w := float64(width)
						points[0] = model.NewResultPoint(w-points[0].GetX()-1, points[0].GetY())
						points[1] = model.NewResultPoint(w-points[1].GetX()-1, points[1].GetY())
					}
				}
			}

			if e == nil {
				return result, nil
			}
			if _, ok := e.(model.ReaderException); !ok {
				return nil, e
			}

		}
	}

	return nil, model.NewNotFoundException()
}

func RecordPattern(row *model.BitArray, start int, counters []int) error {
	numCounters := len(counters)
	for i := range counters {
		counters[i] = 0
	}
	end := row.GetSize()
	if start >= end {
		return model.NewNotFoundException("start=%v, end=%v", start, end)
	}
	isWhite := !row.Get(start)
	counterPosition := 0
	i := start
	for i < end {
		if row.Get(i) != isWhite {
			counters[counterPosition]++
		} else {
			counterPosition++
			if counterPosition == numCounters {
				break
			} else {
				counters[counterPosition] = 1
				isWhite = !isWhite
			}
		}
		i++
	}

	if !(counterPosition == numCounters || (counterPosition == numCounters-1 && i == end)) {
		return model.NewNotFoundException()
	}
	return nil
}

func RecordPatternInReverse(row *model.BitArray, start int, counters []int) error {

	numTransitionsLeft := len(counters)
	last := row.Get(start)
	for start > 0 && numTransitionsLeft >= 0 {
		start--
		if row.Get(start) != last {
			numTransitionsLeft--
			last = !last
		}
	}
	if numTransitionsLeft >= 0 {
		return model.NewNotFoundException("numTransitionsLeft = %v", numTransitionsLeft)
	}
	return RecordPattern(row, start+1, counters)
}

func PatternMatchVariance(counters, pattern []int, maxIndividualVariance float64) float64 {
	numCounters := len(counters)
	total := 0
	patternLength := 0
	for i := 0; i < numCounters; i++ {
		total += counters[i]
		patternLength += pattern[i]
	}
	if total < patternLength {
		return math.Inf(1)
	}

	unitBarWidth := float64(total) / float64(patternLength)
	maxIndividualVariance *= unitBarWidth

	totalVariance := float64(0)
	for x := 0; x < numCounters; x++ {
		counter := float64(counters[x])
		scaledPattern := float64(pattern[x]) * unitBarWidth
		variance := counter - scaledPattern
		if variance < 0 {
			variance = -variance
		}
		if variance > maxIndividualVariance {
			return math.Inf(1)
		}
		totalVariance += variance
	}
	return totalVariance / float64(total)
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

type encoder interface {
	encode(contents string) ([]bool, error)

	encodeWithHints(contents string, hints model.EncodeHints) ([]bool, error)

	getSupportedWriteFormats() model.BarcodeFormats
}

type CodeWriter struct {
	encoder
	defaultMargin int
}

func NewCodeWriter(enc encoder) *CodeWriter {
	return &CodeWriter{
		encoder:       enc,
		defaultMargin: 10,
	}
}

func (this *CodeWriter) EncodeWithoutHint(
	contents string, format model.BarcodeFormat, width, height int) (*model.BitMatrix, error) {
	return this.Encode(contents, format, width, height, nil)
}

func (this *CodeWriter) Encode(
	contents string, format model.BarcodeFormat, width, height int,
	hints model.EncodeHints) (*model.BitMatrix, error) {

	if len(contents) == 0 {
		return nil, model.NewWriterException("IllegalArgumentException: Found empty contents")
	}

	if width < 0 || height < 0 {
		return nil, model.NewWriterException(
			"IllegalArgumentException: Negative size is not allowed. Input: %dx%d", width, height)
	}
	supportedFormats := this.getSupportedWriteFormats()
	if !supportedFormats.Contains(format) {
		return nil, model.NewWriterException(
			"IllegalArgumentException: Can only encode %v, but got %v", supportedFormats, format)
	}

	sidesMargin := this.defaultMargin
	if margin, ok := hints[model.EncodeHintMargin]; ok {
		if m, ok := margin.(int); ok {
			sidesMargin = m
		} else if m, ok := margin.(string); ok {
			var e error
			sidesMargin, e = strconv.Atoi(m)
			if e != nil {
				return nil, e
			}
		} else {
			return nil, model.NewWriterException(
				"IllegalArgumentException: invalid type hints[EncodeHintType_MARGIN], %T", margin)
		}
	}

	if sidesMargin < 0 {
		return nil, model.NewWriterException(
			"IllegalArgumentException: Negative margin is not allowed: %d", sidesMargin)
	}
	code, e := this.encodeWithHints(contents, hints)
	if e != nil {
		return nil, e
	}
	return onedRenderResult(code, width, height, sidesMargin)
}

func onedRenderResult(code []bool, width, height, sidesMargin int) (*model.BitMatrix, error) {
	inputWidth := len(code)

	fullWidth := inputWidth + sidesMargin
	if inputWidth == 0 || sidesMargin < 0 || fullWidth <= 0 {
		return nil, model.NewWriterException(
			"IllegalArgumentException: Invalid width inputWidth=%d margin=%d", inputWidth, sidesMargin)
	}
	outputWidth := max(width, fullWidth)
	outputHeight := max(1, height)

	multiple := outputWidth / fullWidth
	leftPadding := (outputWidth - (inputWidth * multiple)) / 2

	output, e := model.NewBitMatrix(outputWidth, outputHeight)
	if e != nil {
		return nil, model.WrapWriterException(e)
	}
	for inputX, outputX := 0, leftPadding; inputX < inputWidth; inputX, outputX = inputX+1, outputX+multiple {
		if code[inputX] {
			if e := output.SetRegion(outputX, 0, multiple, outputHeight); e != nil {
				return nil, model.WrapWriterException(e)
			}
		}
	}
	return output, nil
}

func onedCheckNumeric(contents string) error {
	for _, c := range contents {
		if c < '0' || c > '9' {
			return model.NewWriterException(
				"IllegalArgumentException: Input should only contain digits 0-9, 0x%02x", c)
		}
	}
	return nil
}

func onedAppendPattern(target []bool, pos int, pattern []int, startColor bool) int {
	color := startColor
	numAdded := 0
	for _, len := range pattern {
		for j := 0; j < len; j++ {
			target[pos] = color
			pos++
		}
		numAdded += len
		color = !color
	}
	return numAdded
}

type upceanDecoder interface {
	decodeRowWithStartRange(
		rowNumber int, row *model.BitArray, startGuardRange []int,
		hints model.DecodeHints) (*model.Result, error)
}

type multiFormatUPCEANReader struct {
	*RowReader
	readers []upceanDecoder
}

func NewMultiFormatUPCEANReader(hints model.DecodeHints) symbology.Reader {

	possibleFormats := model.PossibleFormats(hints)
	var readers []upceanDecoder
	for _, format := range possibleFormats {
		if format == model.FormatEAN13 {
			readers = append(readers, NewEAN13Reader().(*ean13Reader))
		} else if format == model.FormatUPCA {
			readers = append(readers, NewUPCAReader().(*upcAReader))
		} else if format == model.FormatEAN8 {
			readers = append(readers, NewEAN8Reader().(*ean8Reader))
		} else if format == model.FormatUPCE {
			readers = append(readers, NewUPCEReader().(*upcEReader))
		}
	}

	if len(readers) == 0 {
		readers = []upceanDecoder{
			NewEAN13Reader().(*ean13Reader),

			NewEAN8Reader().(*ean8Reader),
			NewUPCEReader().(*upcEReader),
			NewUPCAReader().(*upcAReader),
		}
	}

	this := &multiFormatUPCEANReader{
		readers: readers,
	}
	this.RowReader = NewRowReader(this)
	return this
}

func (this *multiFormatUPCEANReader) DecodeRow(rowNumber int, row *model.BitArray, hints model.DecodeHints) (*model.Result, error) {

	startGuardPattern, e := upceanFindStartGuardPattern(row)
	if e != nil {
		return nil, model.WrapNotFoundException(e)
	}

	for _, reader := range this.readers {
		var e error
		result, e := reader.decodeRowWithStartRange(rowNumber, row, startGuardPattern, hints)
		if e != nil {
			if _, ok := e.(model.ReaderException); ok {
				continue
			}
			return nil, e
		}

		ean13MayBeUPCA :=
			result.GetBarcodeFormat() == model.FormatEAN13 &&
				result.GetText()[0] == '0'

		canReturnUPCA := false
		for _, format := range model.PossibleFormats(hints) {
			if format == model.FormatUPCA {
				canReturnUPCA = true
				break
			}
		}

		if ean13MayBeUPCA && canReturnUPCA {

			resultUPCA := model.NewResult(result.GetText()[1:],
				result.GetRawBytes(),
				result.GetResultPoints(),
				model.FormatUPCA)
			resultUPCA.PutAllMetadata(result.GetResultMetadata())
			return resultUPCA, nil
		}
		return result, nil
	}

	return nil, model.NewNotFoundException()
}

var codabarCharacterEncodings = []int{
	0x003, 0x006, 0x009, 0x060, 0x012, 0x042, 0x021, 0x024, 0x030, 0x048,
	0x00c, 0x018, 0x045, 0x051, 0x054, 0x015, 0x01A, 0x029, 0x00B, 0x00E,
}

var codabarStartEndEncoding = []byte{'A', 'B', 'C', 'D'}

type codabarReader struct {
	*RowReader

	decodeRowResult []byte
	counters        []int
	counterLength   int
}

func NewCodaBarReader() symbology.Reader {
	reader := &codabarReader{
		decodeRowResult: make([]byte, 0, 20),
		counters:        make([]int, 0, 80),
		counterLength:   0,
	}
	reader.RowReader = NewRowReader(reader)
	return reader
}

func (this *codabarReader) DecodeRow(rowNumber int, row *model.BitArray, hints model.DecodeHints) (*model.Result, error) {

	this.counters = this.counters[:0]
	e := this.setCounters(row)
	if e != nil {
		return nil, e
	}
	startOffset, e := this.findStartPattern()
	if e != nil {
		return nil, e
	}
	nextStart := startOffset

	this.decodeRowResult = this.decodeRowResult[:0]
	for nextStart < this.counterLength {
		charOffset := this.toNarrowWidePattern(nextStart)
		if charOffset == -1 {
			return nil, model.NewNotFoundException()
		}

		this.decodeRowResult = append(this.decodeRowResult, byte(charOffset))
		nextStart += 8

		if len(this.decodeRowResult) > 1 &&
			codabarArrayContains(codabarStartEndEncoding, codabarAlphabet[charOffset]) {
			break
		}
	}

	trailingWhitespace := this.counters[nextStart-1]
	lastPatternSize := 0
	for i := -8; i < -1; i++ {
		lastPatternSize += this.counters[nextStart+i]
	}

	if nextStart < this.counterLength && trailingWhitespace < lastPatternSize/2 {
		return nil, model.NewNotFoundException()
	}

	e = this.validatePattern(startOffset)
	if e != nil {
		return nil, e
	}

	for i := 0; i < len(this.decodeRowResult); i++ {
		this.decodeRowResult[i] = codabarAlphabet[this.decodeRowResult[i]]
	}

	startchar := this.decodeRowResult[0]
	if !codabarArrayContains(codabarStartEndEncoding, startchar) {
		return nil, model.NewNotFoundException()
	}
	endchar := this.decodeRowResult[len(this.decodeRowResult)-1]
	if !codabarArrayContains(codabarStartEndEncoding, endchar) {
		return nil, model.NewNotFoundException()
	}

	if len(this.decodeRowResult) <= codabarMinCharacterLength {

		return nil, model.NewNotFoundException()
	}

	if _, ok := hints[model.DecodeHintReturnCodabarStartEnd]; !ok {
		this.decodeRowResult = this.decodeRowResult[1 : len(this.decodeRowResult)-1]
	}

	runningCount := 0
	for i := 0; i < startOffset; i++ {
		runningCount += this.counters[i]
	}
	left := float64(runningCount)
	for i := startOffset; i < nextStart-1; i++ {
		runningCount += this.counters[i]
	}
	right := float64(runningCount)
	result := model.NewResult(
		string(this.decodeRowResult),
		nil,
		[]model.ResultPoint{
			model.NewResultPoint(left, float64(rowNumber)),
			model.NewResultPoint(right, float64(rowNumber))},
		model.FormatCodabar)
	result.PutMetadata(model.MetadataSymbologyIdentifier, "]F0")
	return result, nil
}

func (this *codabarReader) validatePattern(start int) error {

	sizes := []int{0, 0, 0, 0}
	counts := []int{0, 0, 0, 0}
	end := len(this.decodeRowResult) - 1

	pos := start
	for i := 0; i <= end; i++ {
		pattern := codabarCharacterEncodings[this.decodeRowResult[i]]
		for j := 6; j >= 0; j-- {

			category := (j & 1) + (pattern&1)*2
			sizes[category] += this.counters[pos+j]
			counts[category]++
			pattern >>= 1
		}

		pos += 8
	}

	maxes := make([]float64, 4)
	mins := make([]float64, 4)

	for i := 0; i < 2; i++ {
		mins[i] = 0.0
		mins[i+2] = (float64(sizes[i])/float64(counts[i]) + float64(sizes[i+2])/float64(counts[i+2])) / 2.0
		maxes[i] = mins[i+2]
		maxes[i+2] = (float64(sizes[i+2])*codabarMaxAcceptable + codabarPadding) / float64(counts[i+2])
	}

	pos = start
	for i := 0; i <= end; i++ {
		pattern := codabarCharacterEncodings[this.decodeRowResult[i]]
		for j := 6; j >= 0; j-- {

			category := (j & 1) + (pattern&1)*2
			size := float64(this.counters[pos+j])
			if size < mins[category] || size > maxes[category] {
				return model.NewNotFoundException()
			}
			pattern >>= 1
		}
		pos += 8
	}
	return nil
}

func (this *codabarReader) setCounters(row *model.BitArray) error {
	this.counterLength = 0

	i := row.GetNextUnset(0)
	end := row.GetSize()
	if i >= end {
		return model.NewNotFoundException()
	}
	isWhite := true
	count := 0
	for i < end {
		if row.Get(i) != isWhite {
			count++
		} else {
			this.counterAppend(count)
			count = 1
			isWhite = !isWhite
		}
		i++
	}
	this.counterAppend(count)
	return nil
}

func (this *codabarReader) counterAppend(e int) {
	this.counters = append(this.counters, e)
	this.counterLength++
}

func (this *codabarReader) findStartPattern() (int, error) {
	for i := 1; i < this.counterLength; i += 2 {
		charOffset := this.toNarrowWidePattern(i)
		if charOffset != -1 &&
			codabarArrayContains(codabarStartEndEncoding, codabarAlphabet[charOffset]) {

			patternSize := 0
			for j := i; j < i+7; j++ {
				patternSize += this.counters[j]
			}
			if i == 1 || this.counters[i-1] >= patternSize/2 {
				return i, nil
			}
		}
	}
	return 0, model.NewNotFoundException()
}

func codabarArrayContains(array []byte, key byte) bool {
	for _, c := range array {
		if c == key {
			return true
		}
	}
	return false
}

func (this *codabarReader) toNarrowWidePattern(position int) int {
	end := position + 7
	if end >= this.counterLength {
		return -1
	}

	theCounters := this.counters

	maxBar := 0
	minBar := math.MaxInt32
	for j := position; j < end; j += 2 {
		currentCounter := theCounters[j]
		if currentCounter < minBar {
			minBar = currentCounter
		}
		if currentCounter > maxBar {
			maxBar = currentCounter
		}
	}
	thresholdBar := (minBar + maxBar) / 2

	maxSpace := 0
	minSpace := math.MaxInt32
	for j := position + 1; j < end; j += 2 {
		currentCounter := theCounters[j]
		if currentCounter < minSpace {
			minSpace = currentCounter
		}
		if currentCounter > maxSpace {
			maxSpace = currentCounter
		}
	}
	thresholdSpace := (minSpace + maxSpace) / 2

	bitmask := 1 << 7
	pattern := 0
	for i := 0; i < 7; i++ {
		threshold := thresholdSpace
		if (i & 1) == 0 {
			threshold = thresholdBar
		}
		bitmask >>= 1
		if theCounters[position+i] > threshold {
			pattern |= bitmask
		}
	}

	for i := 0; i < len(codabarCharacterEncodings); i++ {
		if codabarCharacterEncodings[i] == pattern {
			return i
		}
	}
	return -1
}

var (
	codabarWriter_START_END_CHARS                               = []byte{'A', 'B', 'C', 'D'}
	codabarWriter_ALT_START_END_CHARS                           = []byte{'T', 'N', '*', 'E'}
	codabarWriter_CHARS_WHICH_ARE_TEN_LENGTH_EACH_AFTER_DECODED = []byte{'/', ':', '+', '.'}
	codabarWriter_DEFAULT_GUARD                                 = string(codabarWriter_START_END_CHARS[0])
)

type codabarEncoder struct{}

func NewCodaBarWriter() symbology.Writer {
	return NewCodeWriter(codabarEncoder{})
}

func (codabarEncoder) getSupportedWriteFormats() model.BarcodeFormats {
	return model.BarcodeFormats{model.FormatCodabar}
}

func (e codabarEncoder) encode(contents string) ([]bool, error) {
	return e.encodeWithHints(contents, nil)
}

func (codabarEncoder) encodeWithHints(contents string, hints model.EncodeHints) ([]bool, error) {
	if len(contents) < 2 {

		contents = codabarWriter_DEFAULT_GUARD + contents + codabarWriter_DEFAULT_GUARD
	} else {

		firstChar := byte(strings.ToUpper(contents[:1])[0])
		lastChar := byte(strings.ToUpper(contents[len(contents)-1:])[0])
		startsNormal := codabarArrayContains(codabarWriter_START_END_CHARS, firstChar)
		endsNormal := codabarArrayContains(codabarWriter_START_END_CHARS, lastChar)
		startsAlt := codabarArrayContains(codabarWriter_ALT_START_END_CHARS, firstChar)
		endsAlt := codabarArrayContains(codabarWriter_ALT_START_END_CHARS, lastChar)
		if startsNormal {
			if !endsNormal {
				return nil, model.NewWriterException(
					"IllegalArgumentException: Invalid start/end guards: %s", contents)
			}

		} else if startsAlt {
			if !endsAlt {
				return nil, model.NewWriterException(
					"IllegalArgumentException: Invalid start/end guards: %s", contents)
			}

		} else {

			if endsNormal || endsAlt {
				return nil, model.NewWriterException(
					"IllegalArgumentException: Invalid start/end guards: %s", contents)
			}

			contents = codabarWriter_DEFAULT_GUARD + contents + codabarWriter_DEFAULT_GUARD
		}
	}

	resultLength := 20
	for i := 1; i < len(contents)-1; i++ {
		if (contents[i] >= '0' && contents[i] <= '9') || contents[i] == '-' || contents[i] == '$' {
			resultLength += 9
		} else if codabarArrayContains(codabarWriter_CHARS_WHICH_ARE_TEN_LENGTH_EACH_AFTER_DECODED, contents[i]) {
			resultLength += 10
		} else {
			return nil, model.NewWriterException(
				"IllegalArgumentException: Cannot encode : '%c'", contents[i])
		}
	}

	resultLength += len(contents) - 1

	result := make([]bool, resultLength)
	position := 0
	for index := 0; index < len(contents); index++ {
		c := byte(strings.ToUpper(contents[index : index+1])[0])
		if index == 0 || index == len(contents)-1 {

			switch c {
			case 'T':
				c = 'A'
				break
			case 'N':
				c = 'B'
				break
			case '*':
				c = 'C'
				break
			case 'E':
				c = 'D'
				break
			}
		}
		code := 0
		for i := 0; i < len(codabarAlphabet); i++ {

			if c == codabarAlphabet[i] {
				code = codabarCharacterEncodings[i]
				break
			}
		}
		color := true
		counter := 0
		bit := 0
		for bit < 7 {
			result[position] = color
			position++
			if ((code>>uint(6-bit))&1) == 0 || counter == 1 {
				color = !color
				bit++
				counter = 0
			} else {
				counter++
			}
		}
		if index < len(contents)-1 {
			result[position] = false
			position++
		}
	}
	return result, nil
}

var code128Patterns = [][]int{
	{2, 1, 2, 2, 2, 2},
	{2, 2, 2, 1, 2, 2},
	{2, 2, 2, 2, 2, 1},
	{1, 2, 1, 2, 2, 3},
	{1, 2, 1, 3, 2, 2},
	{1, 3, 1, 2, 2, 2},
	{1, 2, 2, 2, 1, 3},
	{1, 2, 2, 3, 1, 2},
	{1, 3, 2, 2, 1, 2},
	{2, 2, 1, 2, 1, 3},
	{2, 2, 1, 3, 1, 2},
	{2, 3, 1, 2, 1, 2},
	{1, 1, 2, 2, 3, 2},
	{1, 2, 2, 1, 3, 2},
	{1, 2, 2, 2, 3, 1},
	{1, 1, 3, 2, 2, 2},
	{1, 2, 3, 1, 2, 2},
	{1, 2, 3, 2, 2, 1},
	{2, 2, 3, 2, 1, 1},
	{2, 2, 1, 1, 3, 2},
	{2, 2, 1, 2, 3, 1},
	{2, 1, 3, 2, 1, 2},
	{2, 2, 3, 1, 1, 2},
	{3, 1, 2, 1, 3, 1},
	{3, 1, 1, 2, 2, 2},
	{3, 2, 1, 1, 2, 2},
	{3, 2, 1, 2, 2, 1},
	{3, 1, 2, 2, 1, 2},
	{3, 2, 2, 1, 1, 2},
	{3, 2, 2, 2, 1, 1},
	{2, 1, 2, 1, 2, 3},
	{2, 1, 2, 3, 2, 1},
	{2, 3, 2, 1, 2, 1},
	{1, 1, 1, 3, 2, 3},
	{1, 3, 1, 1, 2, 3},
	{1, 3, 1, 3, 2, 1},
	{1, 1, 2, 3, 1, 3},
	{1, 3, 2, 1, 1, 3},
	{1, 3, 2, 3, 1, 1},
	{2, 1, 1, 3, 1, 3},
	{2, 3, 1, 1, 1, 3},
	{2, 3, 1, 3, 1, 1},
	{1, 1, 2, 1, 3, 3},
	{1, 1, 2, 3, 3, 1},
	{1, 3, 2, 1, 3, 1},
	{1, 1, 3, 1, 2, 3},
	{1, 1, 3, 3, 2, 1},
	{1, 3, 3, 1, 2, 1},
	{3, 1, 3, 1, 2, 1},
	{2, 1, 1, 3, 3, 1},
	{2, 3, 1, 1, 3, 1},
	{2, 1, 3, 1, 1, 3},
	{2, 1, 3, 3, 1, 1},
	{2, 1, 3, 1, 3, 1},
	{3, 1, 1, 1, 2, 3},
	{3, 1, 1, 3, 2, 1},
	{3, 3, 1, 1, 2, 1},
	{3, 1, 2, 1, 1, 3},
	{3, 1, 2, 3, 1, 1},
	{3, 3, 2, 1, 1, 1},
	{3, 1, 4, 1, 1, 1},
	{2, 2, 1, 4, 1, 1},
	{4, 3, 1, 1, 1, 1},
	{1, 1, 1, 2, 2, 4},
	{1, 1, 1, 4, 2, 2},
	{1, 2, 1, 1, 2, 4},
	{1, 2, 1, 4, 2, 1},
	{1, 4, 1, 1, 2, 2},
	{1, 4, 1, 2, 2, 1},
	{1, 1, 2, 2, 1, 4},
	{1, 1, 2, 4, 1, 2},
	{1, 2, 2, 1, 1, 4},
	{1, 2, 2, 4, 1, 1},
	{1, 4, 2, 1, 1, 2},
	{1, 4, 2, 2, 1, 1},
	{2, 4, 1, 2, 1, 1},
	{2, 2, 1, 1, 1, 4},
	{4, 1, 3, 1, 1, 1},
	{2, 4, 1, 1, 1, 2},
	{1, 3, 4, 1, 1, 1},
	{1, 1, 1, 2, 4, 2},
	{1, 2, 1, 1, 4, 2},
	{1, 2, 1, 2, 4, 1},
	{1, 1, 4, 2, 1, 2},
	{1, 2, 4, 1, 1, 2},
	{1, 2, 4, 2, 1, 1},
	{4, 1, 1, 2, 1, 2},
	{4, 2, 1, 1, 1, 2},
	{4, 2, 1, 2, 1, 1},
	{2, 1, 2, 1, 4, 1},
	{2, 1, 4, 1, 2, 1},
	{4, 1, 2, 1, 2, 1},
	{1, 1, 1, 1, 4, 3},
	{1, 1, 1, 3, 4, 1},
	{1, 3, 1, 1, 4, 1},
	{1, 1, 4, 1, 1, 3},
	{1, 1, 4, 3, 1, 1},
	{4, 1, 1, 1, 1, 3},
	{4, 1, 1, 3, 1, 1},
	{1, 1, 3, 1, 4, 1},
	{1, 1, 4, 1, 3, 1},
	{3, 1, 1, 1, 4, 1},
	{4, 1, 1, 1, 3, 1},
	{2, 1, 1, 4, 1, 2},
	{2, 1, 1, 2, 1, 4},
	{2, 1, 1, 2, 3, 2},
	{2, 3, 3, 1, 1, 1, 2},
}

type code128Reader struct {
	*RowReader
}

func NewCode128Reader() symbology.Reader {
	this := &code128Reader{}
	this.RowReader = NewRowReader(this)
	return this
}

func code128FindStartPattern(row *model.BitArray) ([]int, error) {
	width := row.GetSize()
	rowOffset := row.GetNextSet(0)

	counterPosition := 0
	counters := make([]int, 6)
	patternStart := rowOffset
	isWhite := false
	patternLength := len(counters)

	for i := rowOffset; i < width; i++ {
		if row.Get(i) != isWhite {
			counters[counterPosition]++
		} else {
			if counterPosition == patternLength-1 {
				bestVariance := float64(code128MAX_AVG_VARIANCE)
				bestMatch := -1
				for startCode := code128CODE_START_A; startCode <= code128CODE_START_C; startCode++ {
					variance := PatternMatchVariance(counters, code128Patterns[startCode],
						code128MAX_INDIVIDUAL_VARIANCE)
					if variance < bestVariance {
						bestVariance = variance
						bestMatch = startCode
					}
				}

				if bestMatch >= 0 {
					if b, _ := row.IsRange(max(0, patternStart-(i-patternStart)/2), patternStart, false); b {
						return []int{patternStart, i, bestMatch}, nil
					}
				}
				patternStart += counters[0] + counters[1]
				copy(counters, counters[2:2+counterPosition-1])
				counters[counterPosition-1] = 0
				counters[counterPosition] = 0
				counterPosition--
			} else {
				counterPosition++
			}
			counters[counterPosition] = 1
			isWhite = !isWhite
		}
	}
	return nil, model.NewNotFoundException()
}

func code128DecodeCode(row *model.BitArray, counters []int, rowOffset int) (int, error) {
	e := RecordPattern(row, rowOffset, counters)
	if e != nil {
		return 0, model.WrapNotFoundException(e)
	}
	bestVariance := float64(code128MAX_AVG_VARIANCE)
	bestMatch := -1
	for d := 0; d < len(code128Patterns); d++ {
		pattern := code128Patterns[d]
		variance := PatternMatchVariance(counters, pattern, code128MAX_INDIVIDUAL_VARIANCE)
		if variance < bestVariance {
			bestVariance = variance
			bestMatch = d
		}
	}

	if bestMatch >= 0 {
		return bestMatch, nil
	} else {
		return 0, model.NewNotFoundException()
	}
}

func (*code128Reader) DecodeRow(rowNumber int, row *model.BitArray, hints model.DecodeHints) (*model.Result, error) {

	_, convertFNC1 := hints[model.DecodeHintAssumeGS1]

	symbologyModifier := 0

	startPatternInfo, e := code128FindStartPattern(row)
	if e != nil {
		return nil, e
	}
	startCode := startPatternInfo[2]

	rawCodes := make([]byte, 0, 20)
	rawCodes = append(rawCodes, byte(startCode))

	var codeSet int
	switch startCode {
	case code128CODE_START_A:
		codeSet = code128CODE_CODE_A
		break
	case code128CODE_START_B:
		codeSet = code128CODE_CODE_B
		break
	case code128CODE_START_C:
		codeSet = code128CODE_CODE_C
		break
	default:
		return nil, model.NewFormatException("startCode = %d", startCode)
	}

	done := false
	isNextShifted := false

	result := make([]byte, 0, 20)

	lastStart := startPatternInfo[0]
	nextStart := startPatternInfo[1]
	counters := make([]int, 6)

	lastCode := 0
	code := 0
	checksumTotal := startCode
	multiplier := 0
	lastCharacterWasPrintable := true
	upperMode := false
	shiftUpperMode := false

	for !done {

		unshift := isNextShifted
		isNextShifted = false

		lastCode = code

		code, e = code128DecodeCode(row, counters, nextStart)
		if e != nil {
			return nil, e
		}

		rawCodes = append(rawCodes, byte(code))

		if code != code128CODE_STOP {
			lastCharacterWasPrintable = true
		}

		if code != code128CODE_STOP {
			multiplier++
			checksumTotal += multiplier * code
		}

		lastStart = nextStart
		for _, counter := range counters {
			nextStart += counter
		}

		switch code {
		case code128CODE_START_A, code128CODE_START_B, code128CODE_START_C:
			return nil, model.NewFormatException("code = %d", code)
		}

		switch codeSet {

		case code128CODE_CODE_A:
			if code < 64 {
				if shiftUpperMode == upperMode {
					result = append(result, byte(' '+code))
				} else {
					result = append(result, byte(' '+code+128))
				}
				shiftUpperMode = false
			} else if code < 96 {
				if shiftUpperMode == upperMode {
					result = append(result, byte(code-64))
				} else {
					result = append(result, byte(code+64))
				}
				shiftUpperMode = false
			} else {

				if code != code128CODE_STOP {
					lastCharacterWasPrintable = false
				}
				switch code {
				case code128CODE_FNC_1:
					if len(result) == 0 {
						symbologyModifier = 1
					} else if len(result) == 1 {
						symbologyModifier = 2
					}
					if convertFNC1 {
						if len(result) == 0 {

							result = append(result, []byte("]C1")...)
						} else {

							result = append(result, 29)
						}
					}
					break
				case code128CODE_FNC_2:
					symbologyModifier = 4
					break
				case code128CODE_FNC_3:

					break
				case code128CODE_FNC_4_A:
					if !upperMode && shiftUpperMode {
						upperMode = true
						shiftUpperMode = false
					} else if upperMode && shiftUpperMode {
						upperMode = false
						shiftUpperMode = false
					} else {
						shiftUpperMode = true
					}
					break
				case code128CODE_SHIFT:
					isNextShifted = true
					codeSet = code128CODE_CODE_B
					break
				case code128CODE_CODE_B:
					codeSet = code128CODE_CODE_B
					break
				case code128CODE_CODE_C:
					codeSet = code128CODE_CODE_C
					break
				case code128CODE_STOP:
					done = true
					break
				}
			}
			break
		case code128CODE_CODE_B:
			if code < 96 {
				if shiftUpperMode == upperMode {
					result = append(result, byte(' '+code))
				} else {
					result = append(result, byte(' '+code+128))
				}
				shiftUpperMode = false
			} else {
				if code != code128CODE_STOP {
					lastCharacterWasPrintable = false
				}
				switch code {
				case code128CODE_FNC_1:
					if len(result) == 0 {
						symbologyModifier = 1
					} else if len(result) == 1 {
						symbologyModifier = 2
					}
					if convertFNC1 {
						if len(result) == 0 {

							result = append(result, []byte("]C1")...)
						} else {

							result = append(result, 29)
						}
					}
					break
				case code128CODE_FNC_2:
					symbologyModifier = 4
					break
				case code128CODE_FNC_3:

					break
				case code128CODE_FNC_4_B:
					if !upperMode && shiftUpperMode {
						upperMode = true
						shiftUpperMode = false
					} else if upperMode && shiftUpperMode {
						upperMode = false
						shiftUpperMode = false
					} else {
						shiftUpperMode = true
					}
					break
				case code128CODE_SHIFT:
					isNextShifted = true
					codeSet = code128CODE_CODE_A
					break
				case code128CODE_CODE_A:
					codeSet = code128CODE_CODE_A
					break
				case code128CODE_CODE_C:
					codeSet = code128CODE_CODE_C
					break
				case code128CODE_STOP:
					done = true
					break
				}
			}
			break
		case code128CODE_CODE_C:
			if code < 100 {
				result = append(result, '0'+byte(code/10))
				result = append(result, '0'+byte(code%10))
			} else {
				if code != code128CODE_STOP {
					lastCharacterWasPrintable = false
				}
				switch code {
				case code128CODE_FNC_1:
					if len(result) == 0 {
						symbologyModifier = 1
					} else if len(result) == 1 {
						symbologyModifier = 2
					}
					if convertFNC1 {
						if len(result) == 0 {

							result = append(result, []byte("]C1")...)
						} else {

							result = append(result, 29)
						}
					}
					break
				case code128CODE_CODE_A:
					codeSet = code128CODE_CODE_A
					break
				case code128CODE_CODE_B:
					codeSet = code128CODE_CODE_B
					break
				case code128CODE_STOP:
					done = true
					break
				}
			}
			break
		}

		if unshift {
			if codeSet == code128CODE_CODE_A {
				codeSet = code128CODE_CODE_B
			} else {
				codeSet = code128CODE_CODE_A
			}
		}

	}

	lastPatternSize := nextStart - lastStart

	nextStart = row.GetNextUnset(nextStart)
	if b, _ := row.IsRange(nextStart,
		min(row.GetSize(), nextStart+(nextStart-lastStart)/2),
		false); !b {
		return nil, model.NewNotFoundException()
	}

	checksumTotal -= multiplier * lastCode

	if checksumTotal%103 != lastCode {
		return nil, model.NewChecksumException("checksumTotal=%d, lastCode=%d", checksumTotal, lastCode)
	}

	resultLength := len(result)
	if resultLength == 0 {

		return nil, model.NewNotFoundException("resultLength = %d", resultLength)
	}

	if resultLength > 0 && lastCharacterWasPrintable {
		if codeSet == code128CODE_CODE_C {
			result = result[:resultLength-2]
		} else {
			result = result[:resultLength-1]
		}
	}

	left := float64(startPatternInfo[1]+startPatternInfo[0]) / 2.0
	right := float64(lastStart) + float64(lastPatternSize)/2.0

	rawCodesSize := len(rawCodes)
	rawBytes := make([]byte, rawCodesSize)
	for i := 0; i < rawCodesSize; i++ {
		rawBytes[i] = rawCodes[i]
	}

	rowNumberf := float64(rowNumber)
	resultObject := model.NewResult(
		string(result),
		rawBytes,
		[]model.ResultPoint{
			model.NewResultPoint(left, rowNumberf),
			model.NewResultPoint(right, rowNumberf)},
		model.FormatCode128)
	resultObject.PutMetadata(model.MetadataSymbologyIdentifier, "]C"+strconv.Itoa(symbologyModifier))
	return resultObject, nil
}

type code128CType int

func (ctype code128CType) String() string {
	switch ctype {
	case code128CType_UNCODABLE:
		return "UNCODABLE"
	case code128CType_ONE_DIGIT:
		return "ONE_DIGIT"
	case code128CType_TWO_DIGITS:
		return "TWO_DIGITS"
	case code128CType_FNC_1:
		return "FNC_1"
	}
	return ""
}

type code128Encoder struct{}

func NewCode128Writer() symbology.Writer {
	return NewCodeWriter(code128Encoder{})
}

func (code128Encoder) getSupportedWriteFormats() model.BarcodeFormats {
	return model.BarcodeFormats{model.FormatCode128}
}

func (e code128Encoder) encode(contents string) ([]bool, error) {
	return e.encodeWithHints(contents, nil)
}

func (code128Encoder) encodeWithHints(contentsStr string, hints model.EncodeHints) ([]bool, error) {
	contents := []rune(contentsStr)
	length := len(contents)

	if length < 1 || length > 80 {
		return nil, model.NewWriterException("IllegalArgumentException: "+
			"Contents length should be between 1 and 80 characters, but got %v", length)
	}

	forcedCodeSet := -1
	if codeSetHint, ok := hints[model.EncodeHintForceCodeSet]; ok {
		switch s := codeSetHint.(string); s {
		case "A":
			forcedCodeSet = code128CODE_CODE_A
			break
		case "B":
			forcedCodeSet = code128CODE_CODE_B
			break
		case "C":
			forcedCodeSet = code128CODE_CODE_C
			break
		default:
			return nil, model.NewWriterException(
				"IllegalArgumentException: Unsupported code set hint: %v", codeSetHint)
		}
	}

	for i := 0; i < length; i++ {
		c := contents[i]

		switch c {

		case code128ESCAPE_FNC_1, code128ESCAPE_FNC_2, code128ESCAPE_FNC_3, code128ESCAPE_FNC_4:
			break

		default:
			if c > 127 {

				return nil, model.NewWriterException(
					"IllegalArgumentException: Bad character in input: ASCII value=%v", int(c))
			}
		}

		switch forcedCodeSet {
		case code128CODE_CODE_A:

			if c > 95 && c <= 127 {
				return nil, model.NewWriterException(
					"IllegalArgumentException: Bad character in input for forced code set A: ASCII value=%v", int(c))
			}
			break
		case code128CODE_CODE_B:

			if c <= 32 {
				return nil, model.NewWriterException(
					"IllegalArgumentException: Bad character in input for forced code set B: ASCII value=%v", int(c))
			}
			break
		case code128CODE_CODE_C:

			if c < 48 || (c > 57 && c <= 127) || c == code128ESCAPE_FNC_2 || c == code128ESCAPE_FNC_3 || c == code128ESCAPE_FNC_4 {
				return nil, model.NewWriterException(
					"IllegalArgumentException: Bad character in input for forced code set C: ASCII value=%v", int(c))
			}
			break
		}
	}

	patterns := make([][]int, 0)
	checkSum := 0
	checkWeight := 1
	codeSet := 0
	position := 0

	for position < length {

		var newCodeSet int
		if forcedCodeSet == -1 {
			newCodeSet = code128ChooseCode(contents, position, codeSet)
		} else {
			newCodeSet = forcedCodeSet
		}

		var patternIndex int
		if newCodeSet == codeSet {

			switch contents[position] {
			case code128ESCAPE_FNC_1:
				patternIndex = code128CODE_FNC_1
				break
			case code128ESCAPE_FNC_2:
				patternIndex = code128CODE_FNC_2
				break
			case code128ESCAPE_FNC_3:
				patternIndex = code128CODE_FNC_3
				break
			case code128ESCAPE_FNC_4:
				if codeSet == code128CODE_CODE_A {
					patternIndex = code128CODE_FNC_4_A
				} else {
					patternIndex = code128CODE_FNC_4_B
				}
				break
			default:

				switch codeSet {
				case code128CODE_CODE_A:
					patternIndex = int(contents[position]) - ' '
					if patternIndex < 0 {

						patternIndex += '`'
					}
					break
				case code128CODE_CODE_B:
					patternIndex = int(contents[position]) - ' '
					break
				default:

					if position+1 == length {

						return nil, model.NewWriterException(
							"IllegalArgumentException: Bad number of characters for digit only encoding.")
					}
					patternIndex = (int(contents[position])-'0')*10 + (int(contents[position+1]) - '0')
					position++
					break
				}
			}
			position++
		} else {

			if codeSet == 0 {

				switch newCodeSet {
				case code128CODE_CODE_A:
					patternIndex = code128CODE_START_A
					break
				case code128CODE_CODE_B:
					patternIndex = code128CODE_START_B
					break
				default:
					patternIndex = code128CODE_START_C
					break
				}
			} else {

				patternIndex = newCodeSet
			}
			codeSet = newCodeSet
		}

		patterns = append(patterns, code128Patterns[patternIndex])

		checkSum += patternIndex * checkWeight
		if position != 0 {
			checkWeight++
		}
	}

	checkSum %= 103
	patterns = append(patterns, code128Patterns[checkSum])

	patterns = append(patterns, code128Patterns[code128CODE_STOP])

	codeWidth := 0
	for _, pattern := range patterns {
		for _, width := range pattern {
			codeWidth += width
		}
	}

	result := make([]bool, codeWidth)
	pos := 0
	for _, pattern := range patterns {
		pos += onedAppendPattern(result, pos, pattern, true)
	}

	return result, nil
}

func code128FindCType(value []rune, start int) code128CType {
	last := len(value)
	if start >= last {
		return code128CType_UNCODABLE
	}
	c := value[start]
	if c == code128ESCAPE_FNC_1 {
		return code128CType_FNC_1
	}
	if c < '0' || c > '9' {
		return code128CType_UNCODABLE
	}
	if start+1 >= last {
		return code128CType_ONE_DIGIT
	}
	c = value[start+1]
	if c < '0' || c > '9' {
		return code128CType_ONE_DIGIT
	}
	return code128CType_TWO_DIGITS
}

func code128ChooseCode(value []rune, start, oldCode int) int {
	lookahead := code128FindCType(value, start)
	if lookahead == code128CType_ONE_DIGIT {
		if oldCode == code128CODE_CODE_A {
			return code128CODE_CODE_A
		}
		return code128CODE_CODE_B
	}
	if lookahead == code128CType_UNCODABLE {
		if start < len(value) {
			c := value[start]
			if c < ' ' || (oldCode == code128CODE_CODE_A && (c < '`' ||
				(c >= code128ESCAPE_FNC_1 && c <= code128ESCAPE_FNC_4))) {

				return code128CODE_CODE_A
			}
		}
		return code128CODE_CODE_B
	}
	if oldCode == code128CODE_CODE_A && lookahead == code128CType_FNC_1 {
		return code128CODE_CODE_A
	}
	if oldCode == code128CODE_CODE_C {
		return code128CODE_CODE_C
	}
	if oldCode == code128CODE_CODE_B {
		if lookahead == code128CType_FNC_1 {
			return code128CODE_CODE_B
		}

		lookahead = code128FindCType(value, start+2)
		if lookahead == code128CType_UNCODABLE || lookahead == code128CType_ONE_DIGIT {
			return code128CODE_CODE_B
		}
		if lookahead == code128CType_FNC_1 {
			lookahead = code128FindCType(value, start+3)
			if lookahead == code128CType_TWO_DIGITS {
				return code128CODE_CODE_C
			} else {
				return code128CODE_CODE_B
			}
		}

		index := start + 4
		for {
			lookahead = code128FindCType(value, index)
			if lookahead != code128CType_TWO_DIGITS {
				break
			}
			index += 2
		}
		if lookahead == code128CType_ONE_DIGIT {
			return code128CODE_CODE_B
		}
		return code128CODE_CODE_C
	}

	if lookahead == code128CType_FNC_1 {
		lookahead = code128FindCType(value, start+1)
	}
	if lookahead == code128CType_TWO_DIGITS {
		return code128CODE_CODE_C
	}
	return code128CODE_CODE_B
}

var code39CharacterEncodings = []int{
	0x034, 0x121, 0x061, 0x160, 0x031, 0x130, 0x070, 0x025, 0x124, 0x064,
	0x109, 0x049, 0x148, 0x019, 0x118, 0x058, 0x00D, 0x10C, 0x04C, 0x01C,
	0x103, 0x043, 0x142, 0x013, 0x112, 0x052, 0x007, 0x106, 0x046, 0x016,
	0x181, 0x0C1, 0x1C0, 0x091, 0x190, 0x0D0, 0x085, 0x184, 0x0C4, 0x0A8,
	0x0A2, 0x08A, 0x02A,
}

type code39Reader struct {
	*RowReader
	usingCheckDigit bool
	extendedMode    bool
	decodeRowResult []byte
	counters        []int
}

func NewCode39Reader() symbology.Reader {
	return NewCode39ReaderWithCheckDigitFlag(false)
}

func NewCode39ReaderWithCheckDigitFlag(usingCheckDigit bool) symbology.Reader {
	return NewCode39ReaderWithFlags(usingCheckDigit, false)
}

func NewCode39ReaderWithFlags(usingCheckDigit, extendedMode bool) symbology.Reader {
	this := &code39Reader{
		usingCheckDigit: usingCheckDigit,
		extendedMode:    extendedMode,
		decodeRowResult: make([]byte, 0, 20),
		counters:        make([]int, 9),
	}
	this.RowReader = NewRowReader(this)
	return this
}

func (this *code39Reader) DecodeRow(rowNumber int, row *model.BitArray, hints model.DecodeHints) (*model.Result, error) {

	theCounters := this.counters
	for i := range theCounters {
		theCounters[i] = 0
	}
	result := this.decodeRowResult[:0]

	startLeft, startRight, e := code39FindAsteriskPattern(row, theCounters)
	if e != nil {
		return nil, e
	}

	nextStart := row.GetNextSet(startRight)
	end := row.GetSize()

	var lastStart int
	for {
		e := RecordPattern(row, nextStart, theCounters)
		if e != nil {
			return nil, model.WrapNotFoundException(e)
		}
		pattern := code39ToNarrowWidePattern(theCounters)
		if pattern < 0 {
			return nil, model.NewNotFoundException("counters = %v", theCounters)
		}
		decodedChar, e := code39PatternToChar(pattern)
		if e != nil {
			return nil, e
		}
		result = append(result, decodedChar)
		lastStart = nextStart
		for _, counter := range theCounters {
			nextStart += counter
		}

		nextStart = row.GetNextSet(nextStart)
		if decodedChar == '*' {
			break
		}
	}
	result = result[:len(result)-1]

	lastPatternSize := 0
	for _, counter := range theCounters {
		lastPatternSize += counter
	}
	whiteSpaceAfterEnd := nextStart - lastStart - lastPatternSize

	if nextStart != end && (whiteSpaceAfterEnd*2) < lastPatternSize {
		return nil, model.NewNotFoundException(
			"nextStart=%d, end=%d, whiteSpaceAfterEnd=%d, lastPatternSize=%d",
			nextStart, end, whiteSpaceAfterEnd, lastPatternSize)
	}

	if len(result) == 0 {

		return nil, model.NewNotFoundException("empty result")
	}

	if this.usingCheckDigit {
		max := len(result) - 1
		total := 0
		for i := 0; i < max; i++ {
			total += strings.Index(code39AlphabetString, string(result[i]))
		}
		if s, t := result[max], code39AlphabetString[total%43]; s != t {
			return nil, model.NewChecksumException("lastchar=0x%02x, wants 0x%02x", s, t)
		}
		result = result[:max]
	}

	var resultString string
	if this.extendedMode {
		var e error
		resultString, e = code39DecodeExtended(result)
		if e != nil {
			return nil, e
		}
	} else {
		resultString = string(result)
	}

	left := float64(startLeft+startRight) / 2.0
	right := float64(lastStart) + float64(lastPatternSize)/2.0
	rowNumberf := float64(rowNumber)
	resultObject := model.NewResult(
		resultString,
		nil,
		[]model.ResultPoint{
			model.NewResultPoint(left, rowNumberf),
			model.NewResultPoint(right, rowNumberf)},
		model.FormatCode39)
	resultObject.PutMetadata(model.MetadataSymbologyIdentifier, "]A0")
	return resultObject, nil
}

func code39FindAsteriskPattern(row *model.BitArray, counters []int) (int, int, error) {
	width := row.GetSize()
	rowOffset := row.GetNextSet(0)

	counterPosition := 0
	patternStart := rowOffset
	isWhite := false
	patternLength := len(counters)

	for i := rowOffset; i < width; i++ {
		if row.Get(i) != isWhite {
			counters[counterPosition]++
		} else {
			if counterPosition == patternLength-1 {

				if code39ToNarrowWidePattern(counters) == code39AsteriskEncoding {
					if b, _ := row.IsRange(max(0, patternStart-((i-patternStart)/2)), patternStart, false); b {
						return patternStart, i, nil
					}
				}
				patternStart += counters[0] + counters[1]
				copy(counters, counters[2:2+counterPosition-1])
				counters[counterPosition-1] = 0
				counters[counterPosition] = 0
				counterPosition--
			} else {
				counterPosition++
			}
			counters[counterPosition] = 1
			isWhite = !isWhite
		}
	}
	return 0, 0, model.NewNotFoundException()
}

func code39ToNarrowWidePattern(counters []int) int {
	numCounters := len(counters)
	maxNarrowCounter := 0
	wideCounters := 0
	for {
		minCounter := math.MaxInt32
		for _, counter := range counters {
			if counter < minCounter && counter > maxNarrowCounter {
				minCounter = counter
			}
		}
		maxNarrowCounter = minCounter
		wideCounters = 0
		totalWideCountersWidth := 0
		pattern := 0
		for i := 0; i < numCounters; i++ {
			counter := counters[i]
			if counter > maxNarrowCounter {
				pattern |= 1 << uint(numCounters-1-i)
				wideCounters++
				totalWideCountersWidth += counter
			}
		}
		if wideCounters == 3 {

			for i := 0; i < numCounters && wideCounters > 0; i++ {
				counter := counters[i]
				if counter > maxNarrowCounter {
					wideCounters--

					if (counter * 2) >= totalWideCountersWidth {
						return -1
					}
				}
			}
			return pattern
		}
		if !(wideCounters > 3) {
			break
		}
	}
	return -1
}

func code39PatternToChar(pattern int) (byte, error) {
	for i := 0; i < len(code39CharacterEncodings); i++ {
		if code39CharacterEncodings[i] == pattern {
			return code39AlphabetString[i], nil
		}
	}
	if pattern == code39AsteriskEncoding {
		return '*', nil
	}
	return 0, model.NewNotFoundException("pattern = %d", pattern)
}

func code39DecodeExtended(encoded []byte) (string, error) {
	length := len(encoded)
	decoded := make([]byte, 0, length)
	for i := 0; i < length; i++ {
		c := encoded[i]
		if c == '+' || c == '$' || c == '%' || c == '/' {
			if i+1 >= length {
				return string(decoded), model.NewFormatException("encoded = %c", c)
			}
			next := encoded[i+1]
			decodedChar := byte(0)
			switch c {
			case '+':

				if next >= 'A' && next <= 'Z' {
					decodedChar = next + 32
				} else {
					return string(decoded), model.NewFormatException("encoded = '+'0x%02x", next)
				}
				break
			case '$':

				if next >= 'A' && next <= 'Z' {
					decodedChar = next - 64
				} else {
					return string(decoded), model.NewFormatException("encoded = '$'0x%02x", next)
				}
				break
			case '%':

				if next >= 'A' && next <= 'E' {
					decodedChar = next - 38
				} else if next >= 'F' && next <= 'J' {
					decodedChar = next - 11
				} else if next >= 'K' && next <= 'O' {
					decodedChar = next + 16
				} else if next >= 'P' && next <= 'T' {
					decodedChar = next + 43
				} else if next == 'U' {
					decodedChar = 0
				} else if next == 'V' {
					decodedChar = '@'
				} else if next == 'W' {
					decodedChar = '`'
				} else if next == 'X' || next == 'Y' || next == 'Z' {
					decodedChar = 127
				} else {
					return string(decoded), model.NewFormatException("encoded = '%%'0x%02x", next)
				}
				break
			case '/':

				if next >= 'A' && next <= 'O' {
					decodedChar = next - 32
				} else if next == 'Z' {
					decodedChar = ':'
				} else {
					return string(decoded), model.NewFormatException("encoded = '/'0x%02x", next)
				}
				break
			}
			decoded = append(decoded, decodedChar)

			i++
		} else {
			decoded = append(decoded, c)
		}
	}
	return string(decoded), nil
}

type code39Encoder struct{}

func NewCode39Writer() symbology.Writer {
	return NewCodeWriter(code39Encoder{})
}

func (code39Encoder) getSupportedWriteFormats() model.BarcodeFormats {
	return model.BarcodeFormats{model.FormatCode39}
}

func (e code39Encoder) encode(contents string) ([]bool, error) {
	return e.encodeWithHints(contents, nil)
}

func (code39Encoder) encodeWithHints(contents string, hints model.EncodeHints) ([]bool, error) {
	length := len(contents)
	if length > 80 {
		return nil, model.NewWriterException("IllegalArgumentException: "+
			"Requested contents should be less than 80 digits long, but got %v", length)
	}
	for i := 0; i < length; i++ {
		indexInString := strings.Index(code39AlphabetString, string(contents[i]))
		if indexInString < 0 {
			var e error
			contents, e = code39TryToConvertToExtendedMode(contents)
			if e != nil {
				return nil, e
			}
			length = len(contents)
			if length > 80 {
				return nil, model.NewWriterException("IllegalArgumentException: "+
					"Requested contents should be less than 80 digits long, but got %v (extended full ASCII mode)", length)
			}
			break
		}
	}

	widths := make([]int, 9)
	codeWidth := 24 + 1 + (13 * length)
	result := make([]bool, codeWidth)
	code39ToIntArray(code39AsteriskEncoding, widths)
	pos := onedAppendPattern(result, 0, widths, true)
	narrowWhite := []int{1}
	pos += onedAppendPattern(result, pos, narrowWhite, false)

	for i := 0; i < length; i++ {
		indexInString := strings.Index(code39AlphabetString, string(contents[i]))
		code39ToIntArray(code39CharacterEncodings[indexInString], widths)
		pos += onedAppendPattern(result, pos, widths, true)
		pos += onedAppendPattern(result, pos, narrowWhite, false)
	}
	code39ToIntArray(code39AsteriskEncoding, widths)
	onedAppendPattern(result, pos, widths, true)
	return result, nil
}

func code39ToIntArray(a int, toReturn []int) {
	for i := 0; i < 9; i++ {
		temp := a & (1 << uint(8-i))
		if temp == 0 {
			toReturn[i] = 1
		} else {
			toReturn[i] = 2
		}
	}
}

func code39TryToConvertToExtendedMode(contents string) (string, error) {
	length := len(contents)
	extendedContent := make([]byte, 0)
	for i := 0; i < length; i++ {
		character := contents[i]
		switch character {
		case '\u0000':
			extendedContent = append(extendedContent, []byte("%U")...)
			break
		case ' ', '-', '.':
			extendedContent = append(extendedContent, character)
			break
		case '@':
			extendedContent = append(extendedContent, []byte("%V")...)
			break
		case '`':
			extendedContent = append(extendedContent, []byte("%W")...)
			break
		default:
			if character <= 26 {
				extendedContent = append(extendedContent, '$')
				extendedContent = append(extendedContent, 'A'+(character-1))
			} else if character < ' ' {
				extendedContent = append(extendedContent, '%')
				extendedContent = append(extendedContent, 'A'+(character-27))
			} else if character <= ',' || character == '/' || character == ':' {
				extendedContent = append(extendedContent, '/')
				extendedContent = append(extendedContent, 'A'+(character-33))
			} else if character <= '9' {
				extendedContent = append(extendedContent, '0'+(character-48))
			} else if character <= '?' {
				extendedContent = append(extendedContent, '%')
				extendedContent = append(extendedContent, 'F'+(character-59))
			} else if character <= 'Z' {
				extendedContent = append(extendedContent, 'A'+(character-65))
			} else if character <= '_' {
				extendedContent = append(extendedContent, '%')
				extendedContent = append(extendedContent, 'K'+(character-91))
			} else if character <= 'z' {
				extendedContent = append(extendedContent, '+')
				extendedContent = append(extendedContent, 'A'+(character-97))
			} else if character <= 127 {
				extendedContent = append(extendedContent, '%')
				extendedContent = append(extendedContent, 'P'+(character-123))
			} else {
				return string(extendedContent), model.NewWriterException(
					"IllegalArgumentException: Requested content contains a non-encodable character: '%v'", contents[i])
			}
			break
		}
	}

	return string(extendedContent), nil
}

var code93Alphabet = []byte(code93AlphabetString)

var code93CharacterEncodings = []int{
	0x114, 0x148, 0x144, 0x142, 0x128, 0x124, 0x122, 0x150, 0x112, 0x10A,
	0x1A8, 0x1A4, 0x1A2, 0x194, 0x192, 0x18A, 0x168, 0x164, 0x162, 0x134,
	0x11A, 0x158, 0x14C, 0x146, 0x12C, 0x116, 0x1B4, 0x1B2, 0x1AC, 0x1A6,
	0x196, 0x19A, 0x16C, 0x166, 0x136, 0x13A,
	0x12E, 0x1D4, 0x1D2, 0x1CA, 0x16E, 0x176, 0x1AE,
	0x126, 0x1DA, 0x1D6, 0x132, 0x15E,
}

var code93AsteriskEncoding = code93CharacterEncodings[47]

type code93Reader struct {
	*RowReader
	decodeRowResult []byte
	counters        []int
}

func NewCode93Reader() symbology.Reader {
	this := &code93Reader{
		decodeRowResult: make([]byte, 0, 20),
		counters:        make([]int, 6),
	}
	this.RowReader = NewRowReader(this)
	return this
}

func (this *code93Reader) DecodeRow(rowNumber int, row *model.BitArray, hints model.DecodeHints) (*model.Result, error) {

	startLeft, startRight, e := this.findAsteriskPattern(row)
	if e != nil {
		return nil, e
	}

	nextStart := row.GetNextSet(startRight)
	end := row.GetSize()

	theCounters := this.counters
	for i := range theCounters {
		theCounters[i] = 0
	}
	result := this.decodeRowResult[:0]

	var lastStart int
	for {
		e := RecordPattern(row, nextStart, theCounters)
		if e != nil {
			return nil, model.WrapNotFoundException(e)
		}
		pattern := code93ToPattern(theCounters)
		if pattern < 0 {
			return nil, model.NewNotFoundException("counters = %v", theCounters)
		}
		decodedChar, e := code93PatternToChar(pattern)
		if e != nil {
			return nil, e
		}
		result = append(result, decodedChar)
		lastStart = nextStart
		for _, counter := range theCounters {
			nextStart += counter
		}

		nextStart = row.GetNextSet(nextStart)
		if decodedChar == '*' {
			break
		}
	}
	result = result[:len(result)-1]

	lastPatternSize := 0
	for _, counter := range theCounters {
		lastPatternSize += counter
	}

	if nextStart == end || !row.Get(nextStart) {
		return nil, model.NewNotFoundException("nextStart=%d, end=%d", nextStart, end)
	}

	if len(result) < 2 {

		return nil, model.NewNotFoundException("len(result) = %d", len(result))
	}

	if e := code93CheckChecksums(result); e != nil {
		return nil, e
	}

	result = result[:len(result)-2]

	resultString, e := code93DecodeExtended(result)
	if e != nil {
		return nil, e
	}

	left := float64(startLeft+startRight) / 2.0
	right := float64(lastStart) + float64(lastPatternSize)/2.0
	rowNumberf := float64(rowNumber)
	resultObject := model.NewResult(
		resultString,
		nil,
		[]model.ResultPoint{
			model.NewResultPoint(left, rowNumberf),
			model.NewResultPoint(right, rowNumberf)},
		model.FormatCode93)
	resultObject.PutMetadata(model.MetadataSymbologyIdentifier, "]G0")
	return resultObject, nil
}

func (this *code93Reader) findAsteriskPattern(row *model.BitArray) (int, int, error) {
	width := row.GetSize()
	rowOffset := row.GetNextSet(0)

	theCounters := this.counters
	for i := range theCounters {
		theCounters[i] = 0
	}
	patternStart := rowOffset
	isWhite := false
	patternLength := len(theCounters)

	counterPosition := 0
	for i := rowOffset; i < width; i++ {
		if row.Get(i) != isWhite {
			theCounters[counterPosition]++
		} else {
			if counterPosition == patternLength-1 {
				if code93ToPattern(theCounters) == code93AsteriskEncoding {
					return patternStart, i, nil
				}
				patternStart += theCounters[0] + theCounters[1]
				copy(theCounters, theCounters[2:2+counterPosition-1])
				theCounters[counterPosition-1] = 0
				theCounters[counterPosition] = 0
				counterPosition--
			} else {
				counterPosition++
			}
			theCounters[counterPosition] = 1
			isWhite = !isWhite
		}
	}
	return 0, 0, model.NewNotFoundException()
}

func code93ToPattern(counters []int) int {
	sum := 0
	for _, counter := range counters {
		sum += counter
	}
	sumf := float64(sum)
	pattern := 0
	max := len(counters)
	for i := 0; i < max; i++ {
		scaled := int(float64(counters[i])*9/sumf + 0.5)
		if scaled < 1 || scaled > 4 {
			return -1
		}
		if (i & 0x01) == 0 {
			for j := 0; j < scaled; j++ {
				pattern = (pattern << 1) | 0x01
			}
		} else {
			pattern <<= uint(scaled)
		}
	}
	return pattern
}

func code93PatternToChar(pattern int) (byte, error) {
	for i := 0; i < len(code93CharacterEncodings); i++ {
		if code93CharacterEncodings[i] == pattern {
			return code93Alphabet[i], nil
		}
	}
	return 0, model.NewNotFoundException("pattern = %d", pattern)
}

func code93DecodeExtended(encoded []byte) (string, error) {
	length := len(encoded)
	decoded := make([]byte, 0, length)
	for i := 0; i < length; i++ {
		c := encoded[i]

		if c >= 'a' && c <= 'd' {
			if i >= length-1 {
				return "", model.NewFormatException("i=%d, length=%d", i, length)
			}
			next := encoded[i+1]
			decodedChar := byte(0)
			switch c {
			case 'd':

				if next >= 'A' && next <= 'Z' {
					decodedChar = next + 32
				} else {
					return "", model.NewFormatException("encoded = (+)0x02x", next)
				}
				break
			case 'a':

				if next >= 'A' && next <= 'Z' {
					decodedChar = next - 64
				} else {
					return "", model.NewFormatException("encoded = ($)0x02x", next)
				}
				break
			case 'b':
				if next >= 'A' && next <= 'E' {

					decodedChar = next - 38
				} else if next >= 'F' && next <= 'J' {

					decodedChar = next - 11
				} else if next >= 'K' && next <= 'O' {

					decodedChar = next + 16
				} else if next >= 'P' && next <= 'T' {

					decodedChar = next + 43
				} else if next == 'U' {
					decodedChar = 0
				} else if next == 'V' {
					decodedChar = '@'
				} else if next == 'W' {
					decodedChar = '`'
				} else if next >= 'X' && next <= 'Z' {

					decodedChar = 127
				} else {
					return "", model.NewFormatException("encoded = (%)0x02x", next)
				}
				break
			case 'c':

				if next >= 'A' && next <= 'O' {
					decodedChar = next - 32
				} else if next == 'Z' {
					decodedChar = ':'
				} else {
					return "", model.NewFormatException("encoded = (/)0x02x", next)
				}
				break
			}
			decoded = append(decoded, decodedChar)

			i++
		} else {
			decoded = append(decoded, c)
		}
	}
	return string(decoded), nil
}

func code93CheckChecksums(result []byte) error {
	length := len(result)
	e := code93CheckOneChecksum(result, length-2, 20)
	if e == nil {
		e = code93CheckOneChecksum(result, length-1, 15)
	}
	return e
}

func code93CheckOneChecksum(result []byte, checkPosition, weightMax int) error {
	weight := 1
	total := 0
	for i := checkPosition - 1; i >= 0; i-- {
		total += weight * strings.Index(code93AlphabetString, string(result[i]))
		weight++
		if weight > weightMax {
			weight = 1
		}
	}
	if s, t := result[checkPosition], code93Alphabet[total%47]; s != t {
		return model.NewChecksumException("checkPosition=%d, total=%d", s, t)
	}
	return nil
}

type code93Encoder struct{}

func NewCode93Writer() symbology.Writer {
	return NewCodeWriter(code93Encoder{})
}

func (code93Encoder) getSupportedWriteFormats() model.BarcodeFormats {
	return model.BarcodeFormats{model.FormatCode93}
}

func (e code93Encoder) encode(contents string) ([]bool, error) {
	return e.encodeWithHints(contents, nil)
}

func (code93Encoder) encodeWithHints(contents string, hints model.EncodeHints) ([]bool, error) {
	var e error
	contents, e = code93ConvertToExtended(contents)
	if e != nil {
		return nil, e
	}
	length := len(contents)
	if length > 80 {
		return nil, model.NewWriterException("IllegalArgumentException: "+
			"Requested contents should be less than 80 digits long "+
			"after converting to extended encoding, but got %v", length)
	}

	codeWidth := (len(contents)+2+2)*9 + 1

	result := make([]bool, codeWidth)

	pos := code93AppendPattern(result, 0, code93AsteriskEncoding)

	for i := 0; i < length; i++ {
		indexInString := strings.Index(code93AlphabetString, string(contents[i]))
		pos += code93AppendPattern(result, pos, code93CharacterEncodings[indexInString])
	}

	check1 := code93ComputeChecksumIndex(contents, 20)
	pos += code93AppendPattern(result, pos, code93CharacterEncodings[check1])

	contents += string(code93AlphabetString[check1])

	check2 := code93ComputeChecksumIndex(contents, 15)
	pos += code93AppendPattern(result, pos, code93CharacterEncodings[check2])

	pos += code93AppendPattern(result, pos, code93AsteriskEncoding)

	result[pos] = true

	return result, nil
}

func code93AppendPattern(target []bool, pos, a int) int {
	for i := 0; i < 9; i++ {
		temp := a & (1 << uint(8-i))
		target[pos+i] = temp != 0
	}
	return 9
}

func code93ComputeChecksumIndex(contents string, maxWeight int) int {
	weight := 1
	total := 0

	for i := len(contents) - 1; i >= 0; i-- {
		indexInString := strings.Index(code93AlphabetString, string(contents[i]))
		total += indexInString * weight
		weight++
		if weight > maxWeight {
			weight = 1
		}
	}
	return total % 47
}

func code93ConvertToExtended(contents string) (string, error) {
	length := len(contents)
	extendedContent := make([]byte, 0, length*2)
	for i := 0; i < length; i++ {
		character := contents[i]

		if character == 0 {

			extendedContent = append(extendedContent, []byte("bU")...)
		} else if character <= 26 {

			extendedContent = append(extendedContent, 'a')
			extendedContent = append(extendedContent, 'A'+character-1)
		} else if character <= 31 {

			extendedContent = append(extendedContent, 'b')
			extendedContent = append(extendedContent, 'A'+character-27)
		} else if character == ' ' || character == '$' || character == '%' || character == '+' {

			extendedContent = append(extendedContent, character)
		} else if character <= ',' {

			extendedContent = append(extendedContent, 'c')
			extendedContent = append(extendedContent, 'A'+character-'!')
		} else if character <= '9' {
			extendedContent = append(extendedContent, character)
		} else if character == ':' {

			extendedContent = append(extendedContent, []byte("cZ")...)
		} else if character <= '?' {

			extendedContent = append(extendedContent, 'b')
			extendedContent = append(extendedContent, 'F'+character-';')
		} else if character == '@' {

			extendedContent = append(extendedContent, []byte("bV")...)
		} else if character <= 'Z' {

			extendedContent = append(extendedContent, character)
		} else if character <= '_' {

			extendedContent = append(extendedContent, 'b')
			extendedContent = append(extendedContent, 'K'+character-'[')
		} else if character == '`' {

			extendedContent = append(extendedContent, []byte("bW")...)
		} else if character <= 'z' {

			extendedContent = append(extendedContent, 'd')
			extendedContent = append(extendedContent, 'A'+character-'a')
		} else if character <= 127 {

			extendedContent = append(extendedContent, 'b')
			extendedContent = append(extendedContent, 'P'+character-'{')
		} else {
			return string(extendedContent), model.NewWriterException("IllegalArgumentException: "+
				"Requested content contains a non-encodable character: '%v'", character)
		}
	}
	return string(extendedContent), nil
}

var (
	itfReader_DEFAULT_ALLOWED_LENGTHS = []int{6, 8, 10, 12, 14}

	itfReader_START_PATTERN        = []int{itfReader_N, itfReader_N, itfReader_N, itfReader_N}
	itfReader_END_PATTERN_REVERSED = [][]int{
		{itfReader_N, itfReader_N, itfReader_w},
		{itfReader_N, itfReader_N, itfReader_W},
	}

	itfReader_PATTERNS = [][]int{
		{itfReader_N, itfReader_N, itfReader_w, itfReader_w, itfReader_N},
		{itfReader_w, itfReader_N, itfReader_N, itfReader_N, itfReader_w},
		{itfReader_N, itfReader_w, itfReader_N, itfReader_N, itfReader_w},
		{itfReader_w, itfReader_w, itfReader_N, itfReader_N, itfReader_N},
		{itfReader_N, itfReader_N, itfReader_w, itfReader_N, itfReader_w},
		{itfReader_w, itfReader_N, itfReader_w, itfReader_N, itfReader_N},
		{itfReader_N, itfReader_w, itfReader_w, itfReader_N, itfReader_N},
		{itfReader_N, itfReader_N, itfReader_N, itfReader_w, itfReader_w},
		{itfReader_w, itfReader_N, itfReader_N, itfReader_w, itfReader_N},
		{itfReader_N, itfReader_w, itfReader_N, itfReader_w, itfReader_N},
		{itfReader_N, itfReader_N, itfReader_W, itfReader_W, itfReader_N},
		{itfReader_W, itfReader_N, itfReader_N, itfReader_N, itfReader_W},
		{itfReader_N, itfReader_W, itfReader_N, itfReader_N, itfReader_W},
		{itfReader_W, itfReader_W, itfReader_N, itfReader_N, itfReader_N},
		{itfReader_N, itfReader_N, itfReader_W, itfReader_N, itfReader_W},
		{itfReader_W, itfReader_N, itfReader_W, itfReader_N, itfReader_N},
		{itfReader_N, itfReader_W, itfReader_W, itfReader_N, itfReader_N},
		{itfReader_N, itfReader_N, itfReader_N, itfReader_W, itfReader_W},
		{itfReader_W, itfReader_N, itfReader_N, itfReader_W, itfReader_N},
		{itfReader_N, itfReader_W, itfReader_N, itfReader_W, itfReader_N},
	}
)

type itfReader struct {
	*RowReader

	narrowLineWidth int
}

func NewITFReader() symbology.Reader {
	reader := &itfReader{
		narrowLineWidth: -1,
	}
	reader.RowReader = NewRowReader(reader)
	return reader
}

func (this *itfReader) DecodeRow(rowNumber int, row *model.BitArray, hints model.DecodeHints) (*model.Result, error) {

	startRange, e := this.decodeStart(row)
	if e != nil {
		return nil, e
	}
	endRange, e := this.decodeEnd(row)
	if e != nil {
		return nil, e
	}

	result := make([]byte, 0, 20)
	result, e = this.decodeMiddle(row, startRange[1], endRange[0], result)
	if e != nil {
		return nil, e
	}

	resultString := string(result)

	allowedLengths, ok := hints[model.DecodeHintAllowedLengths].([]int)
	if !ok {
		allowedLengths = itfReader_DEFAULT_ALLOWED_LENGTHS
	}

	length := len(resultString)
	lengthOK := false
	maxAllowedLength := 0
	for _, allowedLength := range allowedLengths {
		if length == allowedLength {
			lengthOK = true
			break
		}
		if allowedLength > maxAllowedLength {
			maxAllowedLength = allowedLength
		}
	}
	if !lengthOK && length > maxAllowedLength {
		lengthOK = true
	}
	if !lengthOK {
		return nil, model.NewFormatException("length=%v", length)
	}

	resultObject := model.NewResult(
		resultString,
		nil,
		[]model.ResultPoint{
			model.NewResultPoint(float64(startRange[1]), float64(rowNumber)),
			model.NewResultPoint(float64(endRange[0]), float64(rowNumber)),
		},
		model.FormatITF)
	resultObject.PutMetadata(model.MetadataSymbologyIdentifier, "]I0")
	return resultObject, nil
}

func (*itfReader) decodeMiddle(row *model.BitArray, payloadStart, payloadEnd int, resultString []byte) ([]byte, error) {

	counterDigitPair := make([]int, 10)
	counterBlack := make([]int, 5)
	counterWhite := make([]int, 5)

	for payloadStart < payloadEnd {

		e := RecordPattern(row, payloadStart, counterDigitPair)
		if e != nil {
			return resultString, model.WrapNotFoundException(e)
		}

		for k := 0; k < 5; k++ {
			twoK := 2 * k
			counterBlack[k] = counterDigitPair[twoK]
			counterWhite[k] = counterDigitPair[twoK+1]
		}

		bestMatch, e := itfDecodeDigit(counterBlack)
		if e != nil {
			return resultString, model.WrapNotFoundException(e)
		}
		resultString = append(resultString, byte('0'+bestMatch))
		bestMatch, e = itfDecodeDigit(counterWhite)
		if e != nil {
			return resultString, model.WrapNotFoundException(e)
		}
		resultString = append(resultString, byte('0'+bestMatch))

		for _, counterDigit := range counterDigitPair {
			payloadStart += counterDigit
		}
	}
	return resultString, nil
}

func (this *itfReader) decodeStart(row *model.BitArray) ([]int, error) {
	endStart, e := itfSkipWhiteSpace(row)
	if e != nil {
		return nil, model.WrapNotFoundException(e)
	}
	startPattern, e := itfFindGuardPattern(row, endStart, itfReader_START_PATTERN)
	if e != nil {
		return nil, model.WrapNotFoundException(e)
	}

	this.narrowLineWidth = (startPattern[1] - startPattern[0]) / 4

	e = this.validateQuietZone(row, startPattern[0])
	if e != nil {
		return nil, model.WrapNotFoundException(e)
	}

	return startPattern, nil
}

func (this *itfReader) validateQuietZone(row *model.BitArray, startPattern int) error {
	quietCount := this.narrowLineWidth * 10

	if !(quietCount < startPattern) {
		quietCount = startPattern
	}

	for i := startPattern - 1; quietCount > 0 && i >= 0; i-- {
		if row.Get(i) {
			break
		}
		quietCount--
	}
	if quietCount != 0 {

		return model.NewNotFoundException()
	}
	return nil
}

func itfSkipWhiteSpace(row *model.BitArray) (int, error) {
	width := row.GetSize()
	endStart := row.GetNextSet(0)
	if endStart == width {
		return endStart, model.NewNotFoundException()
	}

	return endStart, nil
}

func (this *itfReader) decodeEnd(row *model.BitArray) ([]int, error) {

	row.Reverse()
	defer row.Reverse()

	endStart, e := itfSkipWhiteSpace(row)
	if e != nil {
		return nil, model.WrapNotFoundException(e)
	}

	endPattern, e := itfFindGuardPattern(row, endStart, itfReader_END_PATTERN_REVERSED[0])
	if _, ok := e.(model.NotFoundException); ok {
		endPattern, e = itfFindGuardPattern(row, endStart, itfReader_END_PATTERN_REVERSED[1])
	}
	if e != nil {
		return nil, model.WrapNotFoundException(e)
	}

	e = this.validateQuietZone(row, endPattern[0])
	if e != nil {
		return nil, model.WrapNotFoundException(e)
	}

	temp := endPattern[0]
	endPattern[0] = row.GetSize() - endPattern[1]
	endPattern[1] = row.GetSize() - temp

	return endPattern, nil
}

func itfFindGuardPattern(row *model.BitArray, rowOffset int, pattern []int) ([]int, error) {
	patternLength := len(pattern)
	counters := make([]int, patternLength)
	width := row.GetSize()
	isWhite := false

	counterPosition := 0
	patternStart := rowOffset
	for x := rowOffset; x < width; x++ {
		if row.Get(x) != isWhite {
			counters[counterPosition]++
		} else {
			if counterPosition == patternLength-1 {
				if PatternMatchVariance(counters, pattern, itfReader_MAX_INDIVIDUAL_VARIANCE) < itfReader_MAX_AVG_VARIANCE {
					return []int{patternStart, x}, nil
				}
				patternStart += counters[0] + counters[1]
				copy(counters, counters[2:2+counterPosition-1])
				counters[counterPosition-1] = 0
				counters[counterPosition] = 0
				counterPosition--
			} else {
				counterPosition++
			}
			counters[counterPosition] = 1
			isWhite = !isWhite
		}
	}
	return nil, model.NewNotFoundException()
}

func itfDecodeDigit(counters []int) (int, error) {
	bestVariance := itfReader_MAX_AVG_VARIANCE
	bestMatch := -1
	max := len(itfReader_PATTERNS)
	for i := 0; i < max; i++ {
		pattern := itfReader_PATTERNS[i]
		variance := PatternMatchVariance(counters, pattern, itfReader_MAX_INDIVIDUAL_VARIANCE)
		if variance < bestVariance {
			bestVariance = variance
			bestMatch = i
		} else if variance == bestVariance {

			bestMatch = -1
		}
	}
	if bestMatch >= 0 {
		return bestMatch % 10, nil
	} else {
		return 0, model.NewNotFoundException()
	}
}

var (
	itfWriter_START_PATTERN = []int{1, 1, 1, 1}
	itfWriter_END_PATTERN   = []int{3, 1, 1}

	itfWriter_PATTERNS = [][]int{
		{itfWriter_N, itfWriter_N, itfWriter_W, itfWriter_W, itfWriter_N},
		{itfWriter_W, itfWriter_N, itfWriter_N, itfWriter_N, itfWriter_W},
		{itfWriter_N, itfWriter_W, itfWriter_N, itfWriter_N, itfWriter_W},
		{itfWriter_W, itfWriter_W, itfWriter_N, itfWriter_N, itfWriter_N},
		{itfWriter_N, itfWriter_N, itfWriter_W, itfWriter_N, itfWriter_W},
		{itfWriter_W, itfWriter_N, itfWriter_W, itfWriter_N, itfWriter_N},
		{itfWriter_N, itfWriter_W, itfWriter_W, itfWriter_N, itfWriter_N},
		{itfWriter_N, itfWriter_N, itfWriter_N, itfWriter_W, itfWriter_W},

		{itfWriter_W, itfWriter_N, itfWriter_N, itfWriter_W, itfWriter_N},
		{itfWriter_N, itfWriter_W, itfWriter_N, itfWriter_W, itfWriter_N},
	}
)

type itfEncoder struct{}

func NewITFWriter() symbology.Writer {
	return NewCodeWriter(itfEncoder{})
}

func (itfEncoder) getSupportedWriteFormats() model.BarcodeFormats {
	return model.BarcodeFormats{model.FormatITF}
}

func (e itfEncoder) encode(contents string) ([]bool, error) {
	return e.encodeWithHints(contents, nil)
}

func (itfEncoder) encodeWithHints(contents string, hints model.EncodeHints) ([]bool, error) {
	length := len(contents)
	if length%2 != 0 {
		return nil, model.NewWriterException(
			"IllegalArgumentException: The length of the input should be even, %v", length)
	}
	if length > 80 {
		return nil, model.NewWriterException("IllegalArgumentException: "+
			"Requested contents should be less than 80 digits long, but got %v", length)
	}

	if e := onedCheckNumeric(contents); e != nil {
		return nil, model.WrapWriterException(e)
	}

	result := make([]bool, 9+9*length)
	pos := onedAppendPattern(result, 0, itfWriter_START_PATTERN, true)
	for i := 0; i < length; i += 2 {
		one := contents[i] - '0'
		two := contents[i+1] - '0'
		encoding := make([]int, 10)
		for j := 0; j < 5; j++ {
			encoding[2*j] = itfWriter_PATTERNS[one][j]
			encoding[2*j+1] = itfWriter_PATTERNS[two][j]
		}
		pos += onedAppendPattern(result, pos, encoding, true)
	}
	onedAppendPattern(result, pos, itfWriter_END_PATTERN, true)

	return result, nil
}

type AbstractRSSReader struct {
	decodeFinderCounters  []int
	dataCharacterCounters []int
	oddRoundingErrors     []float64
	evenRoundingErrors    []float64
	oddCounts             []int
	evenCounts            []int
}

func NewAbstractRSSReader() *AbstractRSSReader {
	dcCountersLen := 8
	reader := &AbstractRSSReader{
		decodeFinderCounters:  make([]int, 4),
		dataCharacterCounters: make([]int, dcCountersLen),
		oddRoundingErrors:     make([]float64, 4),
		evenRoundingErrors:    make([]float64, 4),
		oddCounts:             make([]int, dcCountersLen/2),
		evenCounts:            make([]int, dcCountersLen/2),
	}
	return reader
}

func (this *AbstractRSSReader) GetDecodeFinderCounters() []int {
	return this.decodeFinderCounters
}

func (this *AbstractRSSReader) GetDataCharacterCounters() []int {
	return this.dataCharacterCounters
}

func (this *AbstractRSSReader) GetOddRoundingErrors() []float64 {
	return this.oddRoundingErrors
}

func (this *AbstractRSSReader) GetEvenRoundingErrors() []float64 {
	return this.evenRoundingErrors
}

func (this *AbstractRSSReader) GetOddCounts() []int {
	return this.oddCounts
}

func (this *AbstractRSSReader) GetEvenCounts() []int {
	return this.evenCounts
}

func rssParseFinderValue(counters []int, finderPatterns [][]int) (int, error) {
	for value := 0; value < len(finderPatterns); value++ {
		v := PatternMatchVariance(counters, finderPatterns[value], rssReader_MAX_INDIVIDUAL_VARIANCE)
		if v < rssReader_MAX_AVG_VARIANCE {
			return value, nil
		}
	}
	return 0, model.NewNotFoundException("No matched finder pattern")
}

func rssIncrement(array []int, errors []float64) {
	index := 0
	biggestError := errors[0]
	for i := 1; i < len(array); i++ {
		if errors[i] > biggestError {
			biggestError = errors[i]
			index = i
		}
	}
	array[index]++
}

func rssDecrement(array []int, errors []float64) {
	index := 0
	biggestError := errors[0]
	for i := 1; i < len(array); i++ {
		if errors[i] < biggestError {
			biggestError = errors[i]
			index = i
		}
	}
	array[index]--
}

func rssIsFinderPattern(counters []int) bool {
	firstTwoSum := counters[0] + counters[1]
	sum := firstTwoSum + counters[2] + counters[3]
	ratio := float64(firstTwoSum) / float64(sum)
	if ratio >= rssReader_MIN_FINDER_PATTERN_RATIO && ratio <= rssReader_MAX_FINDER_PATTERN_RATIO {

		minCounter := math.MaxInt32
		maxCounter := math.MinInt32
		for _, counter := range counters {
			if counter > maxCounter {
				maxCounter = counter
			}
			if counter < minCounter {
				minCounter = counter
			}
		}
		return maxCounter < 10*minCounter
	}
	return false
}

type DataCharacter struct {
	value           int
	checksumPortion int
}

func NewDataCharacter(value, checksumPortion int) *DataCharacter {
	return &DataCharacter{value, checksumPortion}
}

func (this *DataCharacter) GetValue() int {
	return this.value
}

func (this *DataCharacter) GetChecksumPortion() int {
	return this.checksumPortion
}

func (this *DataCharacter) String() string {
	return fmt.Sprintf("%v(%v)", this.value, this.checksumPortion)
}

func (this *DataCharacter) Equals(o interface{}) bool {
	that, ok := o.(*DataCharacter)
	if !ok {
		return false
	}
	return this.value == that.value &&
		this.checksumPortion == that.checksumPortion
}

func (this *DataCharacter) HashCode() int {
	return this.value ^ this.checksumPortion
}

type FinderPattern struct {
	value        int
	startEnd     []int
	resultPoints []model.ResultPoint
}

func NewFinderPattern(value int, startEnd []int, start, end, rowNumber int) *FinderPattern {
	return &FinderPattern{
		value:    value,
		startEnd: startEnd,
		resultPoints: []model.ResultPoint{
			model.NewResultPoint(float64(start), float64(rowNumber)),
			model.NewResultPoint(float64(end), float64(rowNumber)),
		},
	}
}

func (this *FinderPattern) GetValue() int {
	return this.value
}

func (this *FinderPattern) GetStartEnd() []int {
	return this.startEnd
}

func (this *FinderPattern) GetResultPoints() []model.ResultPoint {
	return this.resultPoints
}

func (this *FinderPattern) Equals(o interface{}) bool {
	that, ok := o.(*FinderPattern)
	if !ok {
		return false
	}
	return this.value == that.value
}

func (this *FinderPattern) HashCode() int {
	return this.value
}

type Pair struct {
	*DataCharacter
	finderPattern *FinderPattern
	count         int
}

func NewPair(value, checksumPortion int, finderPattern *FinderPattern) *Pair {
	return &Pair{
		DataCharacter: NewDataCharacter(value, checksumPortion),
		finderPattern: finderPattern,
	}
}

func (this *Pair) GetFinderPattern() *FinderPattern {
	return this.finderPattern
}

func (this *Pair) GetCount() int {
	return this.count
}

func (this *Pair) IncrementCount() {
	this.count++
}

var (
	rss14_OUTSIDE_EVEN_TOTAL_SUBSET = []int{1, 10, 34, 70, 126}
	rss14_INSIDE_ODD_TOTAL_SUBSET   = []int{4, 20, 48, 81}
	rss14_OUTSIDE_GSUM              = []int{0, 161, 961, 2015, 2715}
	rss14_INSIDE_GSUM               = []int{0, 336, 1036, 1516}
	rss14_OUTSIDE_ODD_WIDEST        = []int{8, 6, 4, 3, 1}
	rss14_INSIDE_ODD_WIDEST         = []int{2, 4, 6, 8}

	rss14_FINDER_PATTERNS = [][]int{
		{3, 8, 2, 1},
		{3, 5, 5, 1},
		{3, 3, 7, 1},
		{3, 1, 9, 1},
		{2, 7, 4, 1},
		{2, 5, 6, 1},
		{2, 3, 8, 1},
		{1, 5, 7, 1},
		{1, 3, 9, 1},
	}
)

type rss14Reader struct {
	*RowReader
	*AbstractRSSReader
	possibleLeftPairs  []*Pair
	possibleRightPairs []*Pair
}

func NewRSS14Reader() symbology.Reader {
	reader := &rss14Reader{
		AbstractRSSReader:  NewAbstractRSSReader(),
		possibleLeftPairs:  make([]*Pair, 0),
		possibleRightPairs: make([]*Pair, 0),
	}
	reader.RowReader = NewRowReader(reader)
	return reader
}

func (this *rss14Reader) DecodeRow(rowNumber int, row *model.BitArray, hints model.DecodeHints) (*model.Result, error) {
	leftPair := this.decodePair(row, false, rowNumber, hints)
	this.possibleLeftPairs = this.addOrTally(this.possibleLeftPairs, leftPair)
	row.Reverse()
	rightPair := this.decodePair(row, true, rowNumber, hints)
	this.possibleRightPairs = this.addOrTally(this.possibleRightPairs, rightPair)
	row.Reverse()
	for _, left := range this.possibleLeftPairs {
		if left.GetCount() > 1 {
			for _, right := range this.possibleRightPairs {
				if right.GetCount() > 1 && checkChecksum(left, right) {
					return constructResult(left, right), nil
				}
			}
		}
	}
	return nil, model.NewNotFoundException("no possible left/right pairs")
}

func (this *rss14Reader) addOrTally(possiblePairs []*Pair, pair *Pair) []*Pair {
	if pair == nil {
		return possiblePairs
	}
	found := false
	for _, other := range possiblePairs {
		if other.GetValue() == pair.GetValue() {
			other.IncrementCount()
			found = true
			break
		}
	}
	if !found {
		possiblePairs = append(possiblePairs, pair)
	}
	return possiblePairs
}

func (this *rss14Reader) Reset() {
	this.possibleLeftPairs = this.possibleLeftPairs[:0]
	this.possibleRightPairs = this.possibleRightPairs[:0]
}

func constructResult(leftPair, rightPair *Pair) *model.Result {
	symbolValue := int64(4537077)*int64(leftPair.GetValue()) + int64(rightPair.GetValue())
	text := strconv.FormatInt(symbolValue, 10)

	buffer := make([]byte, 0, 14)
	for i := 13 - len(text); i > 0; i-- {
		buffer = append(buffer, '0')
	}
	buffer = append(buffer, []byte(text)...)

	checkDigit := byte(0)
	for i := 0; i < 13; i++ {
		digit := buffer[i] - '0'
		if (i & 0x01) == 0 {
			checkDigit += 3 * digit
		} else {
			checkDigit += digit
		}
	}
	checkDigit = 10 - (checkDigit % 10)
	if checkDigit == 10 {
		checkDigit = 0
	}
	buffer = append(buffer, checkDigit+'0')

	leftPoints := leftPair.GetFinderPattern().GetResultPoints()
	rightPoints := rightPair.GetFinderPattern().GetResultPoints()
	result := model.NewResult(
		string(buffer),
		nil,
		[]model.ResultPoint{leftPoints[0], leftPoints[1], rightPoints[0], rightPoints[1]},
		model.FormatRSS14)
	result.PutMetadata(model.MetadataSymbologyIdentifier, "]e0")
	return result
}

func checkChecksum(leftPair, rightPair *Pair) bool {
	checkValue := (leftPair.GetChecksumPortion() + 16*rightPair.GetChecksumPortion()) % 79
	targetCheckValue :=
		9*leftPair.GetFinderPattern().GetValue() + rightPair.GetFinderPattern().GetValue()
	if targetCheckValue > 72 {
		targetCheckValue--
	}
	if targetCheckValue > 8 {
		targetCheckValue--
	}
	return checkValue == targetCheckValue
}

func (this *rss14Reader) decodePair(row *model.BitArray, right bool, rowNumber int, hints model.DecodeHints) *Pair {

	startEnd, e := this.findFinderPattern(row, right)
	if e != nil {
		return nil
	}

	pattern, e := this.parseFoundFinderPattern(row, rowNumber, right, startEnd)
	if e != nil {
		return nil
	}

	if resultPointCallback, ok := hints[model.DecodeHintNeedResultPointCallback].(model.ResultPointCallback); ok {
		startEnd = pattern.GetStartEnd()
		center := float64(startEnd[0]+startEnd[1]-1) / 2.0
		if right {

			center = float64(row.GetSize()) - 1 - center
		}
		resultPointCallback(model.NewResultPoint(center, float64(rowNumber)))
	}

	outside, e := this.decodeDataCharacter(row, pattern, true)
	if e != nil {
		return nil
	}

	inside, e := this.decodeDataCharacter(row, pattern, false)
	if e != nil {
		return nil
	}

	return NewPair(1597*outside.GetValue()+inside.GetValue(),
		outside.GetChecksumPortion()+4*inside.GetChecksumPortion(),
		pattern)
}

func (this *rss14Reader) decodeDataCharacter(row *model.BitArray, pattern *FinderPattern, outsideChar bool) (*DataCharacter, error) {

	counters := this.GetDataCharacterCounters()
	for x := 0; x < len(counters); x++ {
		counters[x] = 0
	}

	if outsideChar {
		if e := RecordPatternInReverse(row, pattern.GetStartEnd()[0], counters); e != nil {
			return nil, model.WrapNotFoundException(e)
		}
	} else {
		if e := RecordPattern(row, pattern.GetStartEnd()[1], counters); e != nil {
			return nil, model.WrapNotFoundException(e)
		}

		for i, j := 0, len(counters)-1; i < j; i, j = i+1, j-1 {
			counters[i], counters[j] = counters[j], counters[i]
		}
	}

	numModules := 15
	if outsideChar {
		numModules = 16
	}
	elementWidth := float64(codec.Sum(counters)) / float64(numModules)

	oddCounts := this.GetOddCounts()
	evenCounts := this.GetEvenCounts()
	oddRoundingErrors := this.GetOddRoundingErrors()
	evenRoundingErrors := this.GetEvenRoundingErrors()

	for i := 0; i < len(counters); i++ {
		value := float64(counters[i]) / elementWidth
		count := int(value + 0.5)
		if count < 1 {
			count = 1
		} else if count > 8 {
			count = 8
		}
		offset := i / 2
		if (i & 0x01) == 0 {
			oddCounts[offset] = count
			oddRoundingErrors[offset] = value - float64(count)
		} else {
			evenCounts[offset] = count
			evenRoundingErrors[offset] = value - float64(count)
		}
	}

	e := this.adjustOddEvenCounts(outsideChar, numModules)
	if e != nil {
		return nil, e
	}

	oddSum := 0
	oddChecksumPortion := 0
	for i := len(oddCounts) - 1; i >= 0; i-- {
		oddChecksumPortion *= 9
		oddChecksumPortion += oddCounts[i]
		oddSum += oddCounts[i]
	}
	evenChecksumPortion := 0
	evenSum := 0
	for i := len(evenCounts) - 1; i >= 0; i-- {
		evenChecksumPortion *= 9
		evenChecksumPortion += evenCounts[i]
		evenSum += evenCounts[i]
	}
	checksumPortion := oddChecksumPortion + 3*evenChecksumPortion

	if outsideChar {
		if (oddSum&0x01) != 0 || oddSum > 12 || oddSum < 4 {
			return nil, model.NewNotFoundException("oddSum = %v", oddSum)
		}
		group := (12 - oddSum) / 2
		oddWidest := rss14_OUTSIDE_ODD_WIDEST[group]
		evenWidest := 9 - oddWidest
		vOdd := getRSSValue(oddCounts, oddWidest, false)
		vEven := getRSSValue(evenCounts, evenWidest, true)
		tEven := rss14_OUTSIDE_EVEN_TOTAL_SUBSET[group]
		gSum := rss14_OUTSIDE_GSUM[group]
		return NewDataCharacter(vOdd*tEven+vEven+gSum, checksumPortion), nil
	} else {
		if (evenSum&0x01) != 0 || evenSum > 10 || evenSum < 4 {
			return nil, model.NewNotFoundException("evenSum = %v", oddSum)
		}
		group := (10 - evenSum) / 2
		oddWidest := rss14_INSIDE_ODD_WIDEST[group]
		evenWidest := 9 - oddWidest
		vOdd := getRSSValue(oddCounts, oddWidest, true)
		vEven := getRSSValue(evenCounts, evenWidest, false)
		tOdd := rss14_INSIDE_ODD_TOTAL_SUBSET[group]
		gSum := rss14_INSIDE_GSUM[group]
		return NewDataCharacter(vEven*tOdd+vOdd+gSum, checksumPortion), nil
	}
}

func (this *rss14Reader) findFinderPattern(row *model.BitArray, rightFinderPattern bool) ([]int, error) {

	counters := this.GetDecodeFinderCounters()
	counters[0] = 0
	counters[1] = 0
	counters[2] = 0
	counters[3] = 0

	width := row.GetSize()
	isWhite := false
	rowOffset := 0
	for rowOffset < width {
		isWhite = !row.Get(rowOffset)
		if rightFinderPattern == isWhite {

			break
		}
		rowOffset++
	}

	counterPosition := 0
	patternStart := rowOffset
	for x := rowOffset; x < width; x++ {
		if row.Get(x) != isWhite {
			counters[counterPosition]++
		} else {
			if counterPosition == 3 {
				if rssIsFinderPattern(counters) {
					return []int{patternStart, x}, nil
				}
				patternStart += counters[0] + counters[1]
				counters[0] = counters[2]
				counters[1] = counters[3]
				counters[2] = 0
				counters[3] = 0
				counterPosition--
			} else {
				counterPosition++
			}
			counters[counterPosition] = 1
			isWhite = !isWhite
		}
	}
	return nil, model.NewNotFoundException("finder pattern not found")
}

func (this *rss14Reader) parseFoundFinderPattern(row *model.BitArray, rowNumber int, right bool, startEnd []int) (*FinderPattern, error) {

	firstIsBlack := row.Get(startEnd[0])
	firstElementStart := startEnd[0] - 1

	for firstElementStart >= 0 && firstIsBlack != row.Get(firstElementStart) {
		firstElementStart--
	}
	firstElementStart++
	firstCounter := startEnd[0] - firstElementStart

	counters := this.GetDecodeFinderCounters()
	copy(counters[1:], counters[:len(counters)-1])
	counters[0] = firstCounter
	value, e := rssParseFinderValue(counters, rss14_FINDER_PATTERNS)
	if e != nil {
		return nil, e
	}
	start := firstElementStart
	end := startEnd[1]
	if right {

		start = row.GetSize() - 1 - start
		end = row.GetSize() - 1 - end
	}
	return NewFinderPattern(value, []int{firstElementStart, startEnd[1]}, start, end, rowNumber), nil
}

func (this *rss14Reader) adjustOddEvenCounts(outsideChar bool, numModules int) error {

	oddSum := codec.Sum(this.GetOddCounts())
	evenSum := codec.Sum(this.GetEvenCounts())

	incrementOdd := false
	decrementOdd := false
	incrementEven := false
	decrementEven := false

	if outsideChar {
		if oddSum > 12 {
			decrementOdd = true
		} else if oddSum < 4 {
			incrementOdd = true
		}
		if evenSum > 12 {
			decrementEven = true
		} else if evenSum < 4 {
			incrementEven = true
		}
	} else {
		if oddSum > 11 {
			decrementOdd = true
		} else if oddSum < 5 {
			incrementOdd = true
		}
		if evenSum > 10 {
			decrementEven = true
		} else if evenSum < 4 {
			incrementEven = true
		}
	}

	mismatch := oddSum + evenSum - numModules
	oddParityBad := (oddSum & 0x01) == 0
	if outsideChar {
		oddParityBad = (oddSum & 0x01) == 1
	}
	evenParityBad := (evenSum & 0x01) == 1

	switch mismatch {
	case 1:
		if oddParityBad {
			if evenParityBad {
				return model.NewNotFoundException("adjustOddEvenCounts mismatch=1")
			}
			decrementOdd = true
		} else {
			if !evenParityBad {
				return model.NewNotFoundException("adjustOddEvenCounts mismatch=1")
			}
			decrementEven = true
		}
		break
	case -1:
		if oddParityBad {
			if evenParityBad {
				return model.NewNotFoundException("adjustOddEvenCounts mismatch=-1")
			}
			incrementOdd = true
		} else {
			if !evenParityBad {
				return model.NewNotFoundException("adjustOddEvenCounts mismatch=-1")
			}
			incrementEven = true
		}
		break
	case 0:
		if oddParityBad {
			if !evenParityBad {
				return model.NewNotFoundException("adjustOddEvenCounts mismatch=0")
			}

			if oddSum < evenSum {
				incrementOdd = true
				decrementEven = true
			} else {
				decrementOdd = true
				incrementEven = true
			}
		} else {
			if evenParityBad {
				return model.NewNotFoundException("adjustOddEvenCounts mismatch=0")
			}

		}
		break
	default:
		return model.NewNotFoundException("adjustOddEvenCounts mismatch=%v", mismatch)
	}

	if incrementOdd {
		if decrementOdd {
			return model.NewNotFoundException("adjustOddEvenCounts incrementOdd & decrementOdd")
		}
		rssIncrement(this.GetOddCounts(), this.GetOddRoundingErrors())
	}
	if decrementOdd {
		rssDecrement(this.GetOddCounts(), this.GetOddRoundingErrors())
	}
	if incrementEven {
		if decrementEven {
			return model.NewNotFoundException("adjustOddEvenCounts incrementEven & decrementEven")
		}
		rssIncrement(this.GetEvenCounts(), this.GetEvenRoundingErrors())
	}
	if decrementEven {
		rssDecrement(this.GetEvenCounts(), this.GetEvenRoundingErrors())
	}
	return nil
}

func getRSSValue(widths []int, maxWidth int, noNarrow bool) int {
	n := 0
	for _, width := range widths {
		n += width
	}
	val := 0
	narrowMask := uint(0)
	elements := len(widths)
	for bar := 0; bar < elements-1; bar++ {
		elmWidth := 1
		narrowMask |= 1 << uint(bar)
		for ; elmWidth < widths[bar]; elmWidth, narrowMask = elmWidth+1, narrowMask&^(1<<uint(bar)) {
			subVal := combins(n-elmWidth-1, elements-bar-2)
			if noNarrow && (narrowMask == 0) && (n-elmWidth-(elements-bar-1) >= elements-bar-1) {
				subVal -= combins(n-elmWidth-(elements-bar), elements-bar-2)
			}
			if elements-bar-1 > 1 {
				lessVal := 0
				for mxwElement := n - elmWidth - (elements - bar - 2); mxwElement > maxWidth; mxwElement-- {
					lessVal += combins(n-elmWidth-mxwElement-1,
						elements-bar-3)
				}
				subVal -= lessVal * (elements - 1 - bar)
			} else if n-elmWidth > maxWidth {
				subVal--
			}
			val += subVal
		}
		n -= elmWidth
	}
	return val
}

func combins(n, r int) int {
	maxDenom := n - r
	minDenom := r
	if n-r > r {
		minDenom = r
		maxDenom = n - r
	}
	val := 1
	j := 1
	for i := n; i > maxDenom; i-- {
		val *= i
		if j <= minDenom {
			val /= j
			j++
		}
	}
	for j <= minDenom {
		val /= j
		j++
	}
	return val
}

var (
	upceanStartEndPattern = []int{1, 1, 1}

	upceanMiddlePattern = []int{1, 1, 1, 1, 1}

	upceanEndPattern = []int{1, 1, 1, 1, 1, 1}

	upceanLPatterns = [][]int{
		{3, 2, 1, 1},
		{2, 2, 2, 1},
		{2, 1, 2, 2},
		{1, 4, 1, 1},
		{1, 1, 3, 2},
		{1, 2, 3, 1},
		{1, 1, 1, 4},
		{1, 3, 1, 2},
		{1, 2, 1, 3},
		{3, 1, 1, 2},
	}

	upceanLAndGPatterns [][]int
)

func init() {
	upceanLAndGPatterns = make([][]int, 20)
	copy(upceanLAndGPatterns, upceanLPatterns)
	for i := 10; i < 20; i++ {
		widths := upceanLPatterns[i-10]
		reversedWidths := make([]int, len(widths))
		for j := 0; j < len(widths); j++ {
			reversedWidths[j] = widths[len(widths)-j-1]
		}
		upceanLAndGPatterns[i] = reversedWidths
	}
}

type upceanRowDecoder interface {
	RowDecoder

	getBarcodeFormat() model.BarcodeFormat

	decodeMiddle(row *model.BitArray, startRange []int, result []byte) (int, []byte, error)

	decodeEnd(row *model.BitArray, endStart int) ([]int, error)

	checkChecksum(s string) (bool, error)
}

type upceanReader struct {
	upceanRowDecoder
	*RowReader
	decodeRowStringBuffer []byte
	extensionReader       *UPCEANExtensionSupport
}

func newUPCEANReader(rowDecoder upceanRowDecoder) *upceanReader {
	this := &upceanReader{
		upceanRowDecoder:      rowDecoder,
		decodeRowStringBuffer: make([]byte, 13),
		extensionReader:       NewUPCEANExtensionSupport(),
	}
	this.RowReader = NewRowReader(rowDecoder)
	return this
}

func upceanFindStartGuardPattern(row *model.BitArray) ([]int, error) {
	foundStart := false
	var startRange []int
	nextStart := 0
	counters := make([]int, len(upceanStartEndPattern))
	for !foundStart {
		for i := range counters {
			counters[i] = 0
		}
		var e error
		startRange, e = upceanFindGuardPatternWithCounters(
			row, nextStart, false, upceanStartEndPattern, counters)
		if e != nil {
			return nil, e
		}
		start := startRange[0]
		nextStart = startRange[1]

		quietStart := start - (nextStart - start)
		if quietStart >= 0 {
			foundStart, _ = row.IsRange(quietStart, start, false)
		}
	}
	return startRange, nil
}

func (this *upceanReader) DecodeRow(rowNumber int, row *model.BitArray, hints model.DecodeHints) (*model.Result, error) {
	start, e := upceanFindStartGuardPattern(row)
	if e != nil {
		return nil, model.WrapNotFoundException(e)
	}
	return this.decodeRowWithStartRange(rowNumber, row, start, hints)
}

func (this *upceanReader) decodeRowWithStartRange(
	rowNumber int, row *model.BitArray, startGuardRange []int,
	hints model.DecodeHints) (*model.Result, error) {

	var resultPointCallback model.ResultPointCallback
	if hint, ok := hints[model.DecodeHintNeedResultPointCallback]; ok {
		resultPointCallback = hint.(model.ResultPointCallback)
	}
	symbologyIdentifier := 0

	if resultPointCallback != nil {
		resultPointCallback(model.NewResultPoint(
			float64(startGuardRange[0]+startGuardRange[1])/2.0, float64(rowNumber)))
	}

	result := this.decodeRowStringBuffer[:0]
	endStart, result, e := this.decodeMiddle(row, startGuardRange, result)
	if e != nil {
		return nil, e
	}

	rowNumberf := float64(rowNumber)
	if resultPointCallback != nil {
		resultPointCallback(model.NewResultPoint(float64(endStart), rowNumberf))
	}

	endRange, e := this.decodeEnd(row, endStart)
	if e != nil {
		return nil, model.WrapNotFoundException(e)
	}

	if resultPointCallback != nil {
		resultPointCallback(model.NewResultPoint(
			float64(endRange[0]+endRange[1])/2.0, rowNumberf))
	}

	end := endRange[1]
	quietEnd := end + (end - endRange[0])
	if quietEnd >= row.GetSize() {
		return nil, model.NewNotFoundException("quietEnd=%v, row size=%v", quietEnd, row.GetSize())
	}
	rowIsRange, _ := row.IsRange(end, quietEnd, false)
	if !rowIsRange {
		return nil, model.NewNotFoundException("raw is not range")
	}

	this.decodeRowStringBuffer = result

	resultString := string(result)

	if len(resultString) < 8 {
		return nil, model.NewFormatException("len(resultString) = %v", len(resultString))
	}
	ok, e := this.checkChecksum(resultString)
	if e != nil {
		return nil, model.WrapChecksumException(e)
	}
	if !ok {
		return nil, model.NewChecksumException()
	}

	left := float64(startGuardRange[1]+startGuardRange[0]) / 2.0
	right := float64(endRange[1]+endRange[0]) / 2.0
	format := this.getBarcodeFormat()
	decodeResult := model.NewResult(
		resultString,
		nil,
		[]model.ResultPoint{
			model.NewResultPoint(left, float64(rowNumber)),
			model.NewResultPoint(right, float64(rowNumber)),
		},
		format)

	extensionLength := 0

	extensionResult, e := this.extensionReader.decodeRow(rowNumber, row, endRange[1])
	if e == nil {
		decodeResult.PutMetadata(model.MetadataUPCEANExtension, extensionResult.GetText())
		decodeResult.PutAllMetadata(extensionResult.GetResultMetadata())
		decodeResult.AddResultPoints(extensionResult.GetResultPoints())
		extensionLength = len(extensionResult.GetText())
	} else {

		if _, ok := e.(model.ReaderException); !ok {
			return nil, model.WrapReaderException(e)
		}
	}

	if hint, ok := hints[model.DecodeHintAllowedEANExtensions]; ok {
		allowedExtensions, ok := hint.([]int)
		if ok {
			valid := false
			for _, length := range allowedExtensions {
				if extensionLength == length {
					valid = true
					break
				}
			}
			if !valid {
				return nil, model.NewNotFoundException()
			}
		}
	}

	if format == model.FormatEAN13 || format == model.FormatUPCA {
		countryID := eanManufacturerOrgSupportLookupCountryIdentifier(resultString)
		if countryID != "" {
			decodeResult.PutMetadata(model.MetadataPossibleCountry, countryID)
		}
	}
	if format == model.FormatEAN8 {
		symbologyIdentifier = 4
	}

	decodeResult.PutMetadata(
		model.MetadataSymbologyIdentifier, "]E"+strconv.Itoa(symbologyIdentifier))

	return decodeResult, nil
}

func upceanCheckChecksum(s string) (bool, error) {
	return upceanCheckStandardChecksum(s)
}

func upceanCheckStandardChecksum(s string) (bool, error) {
	length := len(s)
	if length == 0 {
		return false, nil
	}
	check := int(s[length-1] - '0')
	sum, e := upceanGetStandardChecksum(s[:length-1])
	if e != nil {
		return false, e
	}
	return sum == check, nil
}

func upceanGetStandardChecksum(s string) (int, error) {
	length := len(s)
	sum := 0
	for i := length - 1; i >= 0; i -= 2 {
		digit := int(s[i] - '0')
		if digit < 0 || digit > 9 {
			return 0, model.NewFormatException("0x%02x is not digit", s[i])
		}
		sum += digit
	}
	sum *= 3
	for i := length - 2; i >= 0; i -= 2 {
		digit := int(s[i] - '0')
		if digit < 0 || digit > 9 {
			return 0, model.NewFormatException("0x%02x is not digit", s[i])
		}
		sum += digit
	}
	return (1000 - sum) % 10, nil
}

func upceanDecodeEnd(row *model.BitArray, endStart int) ([]int, error) {
	return upceanFindGuardPattern(row, endStart, false, upceanStartEndPattern)
}

func upceanFindGuardPattern(row *model.BitArray, rowOffset int, whiteFirst bool, pattern []int) ([]int, error) {
	counters := make([]int, len(pattern))
	return upceanFindGuardPatternWithCounters(row, rowOffset, whiteFirst, pattern, counters)
}

func upceanFindGuardPatternWithCounters(
	row *model.BitArray, rowOffset int, whiteFirst bool, pattern, counters []int) ([]int, error) {

	width := row.GetSize()
	if whiteFirst {
		rowOffset = row.GetNextUnset(rowOffset)
	} else {
		rowOffset = row.GetNextSet(rowOffset)
	}
	counterPosition := 0
	patternStart := rowOffset
	patternLength := len(pattern)
	isWhite := whiteFirst
	for x := rowOffset; x < width; x++ {
		if row.Get(x) != isWhite {
			counters[counterPosition]++
		} else {
			if counterPosition == patternLength-1 {
				if PatternMatchVariance(counters, pattern, upceanMaxIndividualVariance) < upceanMaxAvgVariance {
					return []int{patternStart, x}, nil
				}
				patternStart += counters[0] + counters[1]
				copy(counters[:counterPosition-1], counters[2:counterPosition+1])
				counters[counterPosition-1] = 0
				counters[counterPosition] = 0
				counterPosition--
			} else {
				counterPosition++
			}
			counters[counterPosition] = 1
			isWhite = !isWhite
		}
	}
	return nil, model.NewNotFoundException()
}

func upceanDecodeDigit(row *model.BitArray, counters []int, rowOffset int, patterns [][]int) (int, error) {
	e := RecordPattern(row, rowOffset, counters)
	if e != nil {
		return 0, e
	}
	bestVariance := upceanMaxAvgVariance
	bestMatch := -1
	max := len(patterns)
	for i := 0; i < max; i++ {
		pattern := patterns[i]
		variance := PatternMatchVariance(counters, pattern, upceanMaxIndividualVariance)
		if variance < bestVariance {
			bestVariance = variance
			bestMatch = i
		}
	}
	if bestMatch < 0 {
		return 0, model.NewNotFoundException()
	}
	return bestMatch, nil
}

func NewUPCEANWriter(enc encoder) *CodeWriter {
	writer := NewCodeWriter(enc)
	writer.defaultMargin = 18
	return writer
}

var extensionStartPattern = []int{1, 1, 2}

type UPCEANExtensionSupport struct {
	twoSupport  *UPCEANExtension2Support
	fiveSupport *UPCEANExtension5Support
}

func NewUPCEANExtensionSupport() *UPCEANExtensionSupport {
	return &UPCEANExtensionSupport{
		twoSupport:  NewUPCEANExtension2Support(),
		fiveSupport: NewUPCEANExtension5Support(),
	}
}

func (this *UPCEANExtensionSupport) decodeRow(rowNumber int, row *model.BitArray, rowOffset int) (*model.Result, error) {
	extensionStartRange, e := upceanFindGuardPattern(row, rowOffset, false, extensionStartPattern)
	if e != nil {
		return nil, e
	}

	result, e := this.fiveSupport.decodeRow(rowNumber, row, extensionStartRange)
	if e == nil {
		return result, nil
	}
	if _, ok := e.(model.ReaderException); ok {
		result, e = this.twoSupport.decodeRow(rowNumber, row, extensionStartRange)
		if e == nil {
			return result, nil
		}
	}
	return nil, e
}

type UPCEANExtension2Support struct {
	decodeMiddleCounters  []int
	decodeRowStringBuffer []byte
}

func NewUPCEANExtension2Support() *UPCEANExtension2Support {
	return &UPCEANExtension2Support{
		make([]int, 4),
		make([]byte, 0, 2),
	}
}

func (this *UPCEANExtension2Support) decodeRow(
	rowNumber int, row *model.BitArray, extensionStartRange []int) (*model.Result, error) {

	this.decodeRowStringBuffer = this.decodeRowStringBuffer[:0]
	end, e := this.decodeMiddle(row, extensionStartRange)
	if e != nil {
		return nil, e
	}

	resultString := string(this.decodeRowStringBuffer)
	extensionData := this.parseExtensionString(resultString)

	extensionResult := model.NewResult(
		resultString,
		nil,
		[]model.ResultPoint{
			model.NewResultPoint(float64(extensionStartRange[0]+extensionStartRange[1])/2.0, float64(rowNumber)),
			model.NewResultPoint(float64(end), float64(rowNumber)),
		},
		model.FormatUPCEANExtension)
	if extensionData != nil {
		extensionResult.PutAllMetadata(extensionData)
	}
	return extensionResult, nil
}

func (this *UPCEANExtension2Support) decodeMiddle(row *model.BitArray, startRange []int) (int, error) {
	resultString := this.decodeRowStringBuffer
	counters := this.decodeMiddleCounters
	counters[0] = 0
	counters[1] = 0
	counters[2] = 0
	counters[3] = 0
	end := row.GetSize()
	rowOffset := startRange[1]

	checkParity := 0

	for x := 0; x < 2 && rowOffset < end; x++ {
		bestMatch, e := upceanDecodeDigit(row, counters, rowOffset, upceanLAndGPatterns)
		if e != nil {
			return 0, model.WrapNotFoundException(e)
		}
		resultString = append(resultString, byte('0'+bestMatch%10))
		for _, counter := range counters {
			rowOffset += counter
		}
		if bestMatch >= 10 {
			checkParity |= 1 << uint(1-x)
		}
		if x != 1 {

			rowOffset = row.GetNextSet(rowOffset)
			rowOffset = row.GetNextUnset(rowOffset)
		}
	}

	this.decodeRowStringBuffer = resultString

	if len(resultString) != 2 {
		return 0, model.NewNotFoundException("len(resultString) = %v", len(resultString))
	}

	rstr, _ := strconv.Atoi(string(resultString))
	if parity := rstr % 4; parity != checkParity {
		return 0, model.NewChecksumException("parity=%v, wants %v", parity, checkParity)
	}

	return rowOffset, nil
}

func (this *UPCEANExtension2Support) parseExtensionString(raw string) map[model.ResultMetadataType]interface{} {
	if len(raw) != 2 {
		return nil
	}
	num, e := strconv.Atoi(raw)
	if e != nil {
		return nil
	}
	result := map[model.ResultMetadataType]interface{}{
		model.MetadataIssueNumber: num,
	}
	return result
}

var checkDigitEncodings = []int{
	0x18, 0x14, 0x12, 0x11, 0x0C, 0x06, 0x03, 0x0A, 0x09, 0x05,
}

type UPCEANExtension5Support struct {
	decodeMiddleCounters  []int
	decodeRowStringBuffer []byte
}

func NewUPCEANExtension5Support() *UPCEANExtension5Support {
	return &UPCEANExtension5Support{
		make([]int, 4),
		make([]byte, 0, 5),
	}
}

func (this *UPCEANExtension5Support) decodeRow(
	rowNumber int, row *model.BitArray, extensionStartRange []int) (*model.Result, error) {

	this.decodeRowStringBuffer = this.decodeRowStringBuffer[:0]
	end, e := this.decodeMiddle(row, extensionStartRange)
	if e != nil {
		return nil, e
	}

	resultString := string(this.decodeRowStringBuffer)
	extensionData := this.parseExtensionString(resultString)

	extensionResult := model.NewResult(
		resultString,
		nil,
		[]model.ResultPoint{
			model.NewResultPoint(float64(extensionStartRange[0]+extensionStartRange[1])/2.0, float64(rowNumber)),
			model.NewResultPoint(float64(end), float64(rowNumber)),
		},
		model.FormatUPCEANExtension)
	if extensionData != nil {
		extensionResult.PutAllMetadata(extensionData)
	}
	return extensionResult, nil
}

func (this *UPCEANExtension5Support) decodeMiddle(row *model.BitArray, startRange []int) (int, error) {
	resultString := this.decodeRowStringBuffer
	counters := this.decodeMiddleCounters
	counters[0] = 0
	counters[1] = 0
	counters[2] = 0
	counters[3] = 0
	end := row.GetSize()
	rowOffset := startRange[1]

	lgPatternFound := 0

	for x := 0; x < 5 && rowOffset < end; x++ {
		bestMatch, e := upceanDecodeDigit(row, counters, rowOffset, upceanLAndGPatterns)
		if e != nil {
			return 0, model.WrapNotFoundException(e)
		}
		resultString = append(resultString, byte('0'+bestMatch%10))
		for _, counter := range counters {
			rowOffset += counter
		}
		if bestMatch >= 10 {
			lgPatternFound |= 1 << uint(4-x)
		}
		if x != 4 {

			rowOffset = row.GetNextSet(rowOffset)
			rowOffset = row.GetNextUnset(rowOffset)
		}
	}

	this.decodeRowStringBuffer = resultString

	if len(resultString) != 5 {
		return 0, model.NewNotFoundException("len(resultString) = %v", len(resultString))
	}

	checkDigit, e := this.determineCheckDigit(lgPatternFound)
	if e != nil {
		return 0, e
	}
	if checksum := this.extensionChecksum(string(resultString)); checksum != checkDigit {
		return 0, model.NewChecksumException("chechsum = %v, wants %v", checksum, checkDigit)
	}

	return rowOffset, nil
}

func (this *UPCEANExtension5Support) extensionChecksum(s string) int {
	length := len(s)
	sum := 0
	for i := length - 2; i >= 0; i -= 2 {
		sum += int(s[i]) - '0'
	}
	sum *= 3
	for i := length - 1; i >= 0; i -= 2 {
		sum += int(s[i] - '0')
	}
	sum *= 3
	return sum % 10
}

func (this *UPCEANExtension5Support) determineCheckDigit(lgPatternFound int) (int, error) {
	for d := 0; d < 10; d++ {
		if lgPatternFound == checkDigitEncodings[d] {
			return d, nil
		}
	}
	return 0, model.NewNotFoundException()
}

func (this *UPCEANExtension5Support) parseExtensionString(raw string) map[model.ResultMetadataType]interface{} {
	if len(raw) != 5 {
		return nil
	}
	value := this.parseExtension5String(raw)
	if value == "" {
		return nil
	}
	result := map[model.ResultMetadataType]interface{}{
		model.MetadataSuggestedPrice: value,
	}
	return result
}

func (this *UPCEANExtension5Support) parseExtension5String(raw string) string {
	var currency string
	switch raw[0] {
	case '0':
		currency = "£"
	case '5':
		currency = "$"
	case '9':

		switch raw {
		case "90000":

			return ""
		case "99991":

			return "0.00"
		case "99990":
			return "Used"
		}

		currency = ""
	default:
		currency = ""
	}
	rawAmount, e := strconv.Atoi(raw[1:])
	if e != nil {
		return ""
	}
	units := rawAmount / 100
	hundredths := rawAmount % 100
	return fmt.Sprintf("%s%d.%02d", currency, units, hundredths)
}

var eanManufacturerOrgSupportList = []struct {
	start              int
	end                int
	countryIdentifiers string
}{
	{0, 19, "US/CA"},
	{30, 39, "US"},
	{60, 139, "US/CA"},
	{300, 379, "FR"},
	{380, 380, "BG"},
	{383, 383, "SI"},
	{385, 385, "HR"},
	{387, 387, "BA"},
	{400, 440, "DE"},
	{450, 459, "JP"},
	{460, 469, "RU"},
	{471, 471, "TW"},
	{474, 474, "EE"},
	{475, 475, "LV"},
	{476, 476, "AZ"},
	{477, 477, "LT"},
	{478, 478, "UZ"},
	{479, 479, "LK"},
	{480, 480, "PH"},
	{481, 481, "BY"},
	{482, 482, "UA"},
	{484, 484, "MD"},
	{485, 485, "AM"},
	{486, 486, "GE"},
	{487, 487, "KZ"},
	{489, 489, "HK"},
	{490, 499, "JP"},
	{500, 509, "GB"},
	{520, 520, "GR"},
	{528, 528, "LB"},
	{529, 529, "CY"},
	{531, 531, "MK"},
	{535, 535, "MT"},
	{539, 539, "IE"},
	{540, 549, "BE/LU"},
	{560, 560, "PT"},
	{569, 569, "IS"},
	{570, 579, "DK"},
	{590, 590, "PL"},
	{594, 594, "RO"},
	{599, 599, "HU"},
	{600, 601, "ZA"},
	{603, 603, "GH"},
	{608, 608, "BH"},
	{609, 609, "MU"},
	{611, 611, "MA"},
	{613, 613, "DZ"},
	{616, 616, "KE"},
	{618, 618, "CI"},
	{619, 619, "TN"},
	{621, 621, "SY"},
	{622, 622, "EG"},
	{624, 624, "LY"},
	{625, 625, "JO"},
	{626, 626, "IR"},
	{627, 627, "KW"},
	{628, 628, "SA"},
	{629, 629, "AE"},
	{640, 649, "FI"},
	{690, 695, "CN"},
	{700, 709, "NO"},
	{729, 729, "IL"},
	{730, 739, "SE"},
	{740, 740, "GT"},
	{741, 741, "SV"},
	{742, 742, "HN"},
	{743, 743, "NI"},
	{744, 744, "CR"},
	{745, 745, "PA"},
	{746, 746, "DO"},
	{750, 750, "MX"},
	{754, 755, "CA"},
	{759, 759, "VE"},
	{760, 769, "CH"},
	{770, 770, "CO"},
	{773, 773, "UY"},
	{775, 775, "PE"},
	{777, 777, "BO"},
	{779, 779, "AR"},
	{780, 780, "CL"},
	{784, 784, "PY"},
	{785, 785, "PE"},
	{786, 786, "EC"},
	{789, 790, "BR"},
	{800, 839, "IT"},
	{840, 849, "ES"},
	{850, 850, "CU"},
	{858, 858, "SK"},
	{859, 859, "CZ"},
	{860, 860, "YU"},
	{865, 865, "MN"},
	{867, 867, "KP"},
	{868, 869, "TR"},
	{870, 879, "NL"},
	{880, 880, "KR"},
	{885, 885, "TH"},
	{888, 888, "SG"},
	{890, 890, "IN"},
	{893, 893, "VN"},
	{896, 896, "PK"},
	{899, 899, "ID"},
	{900, 919, "AT"},
	{930, 939, "AU"},
	{940, 949, "AZ"},
	{955, 955, "MY"},
	{958, 958, "MO"},
}

func eanManufacturerOrgSupportLookupCountryIdentifier(productCode string) string {
	if len(productCode) < 3 {
		return ""
	}
	prefix, e := strconv.Atoi(productCode[0:3])
	if e != nil {
		return ""
	}
	for _, manu := range eanManufacturerOrgSupportList {
		if prefix >= manu.start && prefix <= manu.end {
			return manu.countryIdentifiers
		}
	}
	return ""
}

var ean13FirstDigitEncodings = []int{
	0x00, 0x0B, 0x0D, 0xE, 0x13, 0x19, 0x1C, 0x15, 0x16, 0x1A,
}

type ean13Reader struct {
	*upceanReader
	decodeMiddleCounters []int
}

func NewEAN13Reader() symbology.Reader {
	this := &ean13Reader{
		decodeMiddleCounters: make([]int, 4),
	}
	this.upceanReader = newUPCEANReader(this)
	return this
}

func (this *ean13Reader) decodeMiddle(row *model.BitArray, startRange []int, resultString []byte) (int, []byte, error) {
	counters := this.decodeMiddleCounters
	counters[0] = 0
	counters[1] = 0
	counters[2] = 0
	counters[3] = 0
	end := row.GetSize()
	rowOffset := startRange[1]

	lgPatternFound := 0
	resultString = append(resultString, '0')

	for x := 0; x < 6 && rowOffset < end; x++ {
		bestMatch, e := upceanDecodeDigit(row, counters, rowOffset, upceanLAndGPatterns)
		if e != nil {
			return 0, resultString, model.WrapNotFoundException(e)
		}
		resultString = append(resultString, byte('0'+bestMatch%10))
		for _, counter := range counters {
			rowOffset += counter
		}
		if bestMatch >= 10 {
			lgPatternFound |= 1 << uint(5-x)
		}
	}

	firstDigit, e := ean13DetermineFirstDigit(lgPatternFound)
	if e != nil {
		return 0, resultString, e
	}
	resultString[0] += firstDigit

	middleRange, e := upceanFindGuardPattern(row, rowOffset, true, upceanMiddlePattern)
	if e != nil {
		return 0, resultString, model.WrapNotFoundException(e)
	}
	rowOffset = middleRange[1]

	for x := 0; x < 6 && rowOffset < end; x++ {
		bestMatch, e := upceanDecodeDigit(row, counters, rowOffset, upceanLPatterns)
		if e != nil {
			return 0, resultString, model.WrapNotFoundException(e)
		}
		resultString = append(resultString, byte('0'+bestMatch))
		for _, counter := range counters {
			rowOffset += counter
		}
	}

	return rowOffset, resultString, nil
}

func (this *ean13Reader) getBarcodeFormat() model.BarcodeFormat {
	return model.FormatEAN13
}

func ean13DetermineFirstDigit(lgPatternFound int) (byte, error) {
	for d := 0; d < 10; d++ {
		if lgPatternFound == ean13FirstDigitEncodings[d] {
			return byte(d), nil
		}
	}
	return 0, model.NewNotFoundException()
}

func (this *ean13Reader) decodeEnd(row *model.BitArray, endStart int) ([]int, error) {
	return upceanDecodeEnd(row, endStart)
}

func (this *ean13Reader) checkChecksum(s string) (bool, error) {
	return upceanCheckChecksum(s)
}

type ean13Encoder struct{}

func NewEAN13Writer() symbology.Writer {
	return NewUPCEANWriter(ean13Encoder{})
}

func (ean13Encoder) getSupportedWriteFormats() model.BarcodeFormats {
	return model.BarcodeFormats{model.FormatEAN13}
}

func (e ean13Encoder) encode(contents string) ([]bool, error) {
	return e.encodeWithHints(contents, nil)
}

func (ean13Encoder) encodeWithHints(contents string, hints model.EncodeHints) ([]bool, error) {
	length := len(contents)
	switch length {
	case 12:

		check, e := upceanGetStandardChecksum(contents)
		if e != nil {
			return nil, model.NewWriterException("IllegalArgumentException: %s", e.Error())
		}
		contents += strconv.Itoa(check)
		break
	case 13:
		ok, e := upceanCheckStandardChecksum(contents)
		if e != nil {
			return nil, model.NewWriterException(
				"IllegalArgumentException: Illegal contents, %s", e.Error())
		}
		if !ok {
			return nil, model.NewWriterException(
				"IllegalArgumentException: Contents do not pass checksum")
		}
		break
	default:
		return nil, model.NewWriterException("IllegalArgumentException: "+
			"Requested contents should be 12 or 13 digits long, but got %v", length)
	}

	if e := onedCheckNumeric(contents); e != nil {
		return nil, e
	}

	firstDigit := contents[0] - '0'
	parities := ean13FirstDigitEncodings[firstDigit]
	result := make([]bool, ean13Writer_CODE_WIDTH)
	pos := 0

	pos += onedAppendPattern(result, pos, upceanStartEndPattern, true)

	for i := 1; i <= 6; i++ {
		digit := contents[i] - '0'
		if ((parities >> uint(6-i)) & 1) == 1 {
			digit += 10
		}
		pos += onedAppendPattern(result, pos, upceanLAndGPatterns[digit], false)
	}

	pos += onedAppendPattern(result, pos, upceanMiddlePattern, false)

	for i := 7; i <= 12; i++ {
		digit := contents[i] - '0'
		pos += onedAppendPattern(result, pos, upceanLPatterns[digit], true)
	}
	onedAppendPattern(result, pos, upceanStartEndPattern, true)

	return result, nil
}

type ean8Reader struct {
	*upceanReader
	decodeMiddleCounters []int
}

func NewEAN8Reader() symbology.Reader {
	this := &ean8Reader{
		decodeMiddleCounters: make([]int, 4),
	}
	this.upceanReader = newUPCEANReader(this)
	return this
}

func (this *ean8Reader) decodeMiddle(row *model.BitArray, startRange []int, result []byte) (int, []byte, error) {
	counters := this.decodeMiddleCounters
	counters[0] = 0
	counters[1] = 0
	counters[2] = 0
	counters[3] = 0
	end := row.GetSize()
	rowOffset := startRange[1]

	for x := 0; x < 4 && rowOffset < end; x++ {
		bestMatch, e := upceanDecodeDigit(row, counters, rowOffset, upceanLPatterns)
		if e != nil {
			return 0, result, model.WrapNotFoundException(e)
		}
		result = append(result, byte('0'+bestMatch))
		for _, counter := range counters {
			rowOffset += counter
		}
	}

	middleRange, e := upceanFindGuardPattern(row, rowOffset, true, upceanMiddlePattern)
	if e != nil {
		return 0, result, model.WrapNotFoundException(e)
	}
	rowOffset = middleRange[1]

	for x := 0; x < 4 && rowOffset < end; x++ {
		bestMatch, e := upceanDecodeDigit(row, counters, rowOffset, upceanLPatterns)
		if e != nil {
			return 0, result, model.WrapNotFoundException(e)
		}
		result = append(result, byte('0'+bestMatch))
		for _, counter := range counters {
			rowOffset += counter
		}
	}

	return rowOffset, result, nil
}

func (this *ean8Reader) getBarcodeFormat() model.BarcodeFormat {
	return model.FormatEAN8
}

func (this *ean8Reader) decodeEnd(row *model.BitArray, endStart int) ([]int, error) {
	return upceanDecodeEnd(row, endStart)
}

func (this *ean8Reader) checkChecksum(s string) (bool, error) {
	return upceanCheckChecksum(s)
}

type ean8Encoder struct{}

func NewEAN8Writer() symbology.Writer {
	return NewUPCEANWriter(ean8Encoder{})
}

func (ean8Encoder) getSupportedWriteFormats() model.BarcodeFormats {
	return model.BarcodeFormats{model.FormatEAN8}
}

func (e ean8Encoder) encode(contents string) ([]bool, error) {
	return e.encodeWithHints(contents, nil)
}

func (ean8Encoder) encodeWithHints(contents string, hints model.EncodeHints) ([]bool, error) {
	length := len(contents)
	switch length {
	case 7:

		check, e := upceanGetStandardChecksum(convertUPCEtoUPCA(contents))
		if e != nil {
			return nil, model.NewWriterException("IllegalArgumentException: %s", e.Error())
		}
		contents += strconv.Itoa(check)
		break
	case 8:
		ok, e := upceanCheckStandardChecksum(contents)
		if e != nil {
			return nil, model.NewWriterException(
				"IllegalArgumentException: Illegal contents, %s", e.Error())
		}
		if !ok {
			return nil, model.NewWriterException(
				"IllegalArgumentException: Contents do not pass checksum")
		}
		break
	default:
		return nil, model.NewWriterException("IllegalArgumentException: "+
			"Requested contents should be 7 or 8 digits long, but got %v", length)
	}

	if e := onedCheckNumeric(contents); e != nil {
		return nil, e
	}

	result := make([]bool, ean8Writer_CODE_WIDTH)
	pos := 0

	pos += onedAppendPattern(result, pos, upceanStartEndPattern, true)

	for i := 0; i <= 3; i++ {
		digit := int(contents[i] - '0')
		pos += onedAppendPattern(result, pos, upceanLPatterns[digit], false)
	}

	pos += onedAppendPattern(result, pos, upceanMiddlePattern, false)

	for i := 4; i <= 7; i++ {
		digit := int(contents[i] - '0')
		pos += onedAppendPattern(result, pos, upceanLPatterns[digit], true)
	}
	onedAppendPattern(result, pos, upceanStartEndPattern, true)

	return result, nil
}

type upcAReader struct {
	*upceanReader
	ean13Reader *ean13Reader
}

func NewUPCAReader() symbology.Reader {
	this := &upcAReader{
		ean13Reader: NewEAN13Reader().(*ean13Reader),
	}
	this.upceanReader = newUPCEANReader(this)
	return this
}

func (this *upcAReader) DecodeRow(rowNumber int, row *model.BitArray, hints model.DecodeHints) (*model.Result, error) {
	return maybeReturnResult(this.ean13Reader.DecodeRow(rowNumber, row, hints))
}

func (this *upcAReader) decodeRowWithStartRange(
	rowNumber int, row *model.BitArray, startGuardRange []int,
	hints model.DecodeHints) (*model.Result, error) {
	return maybeReturnResult(this.ean13Reader.decodeRowWithStartRange(rowNumber, row, startGuardRange, hints))
}

func (this *upcAReader) DecodeWithoutHints(image *model.BinaryBitmap) (*model.Result, error) {
	return maybeReturnResult(this.ean13Reader.DecodeWithoutHints(image))
}

func (this *upcAReader) Decode(image *model.BinaryBitmap, hints model.DecodeHints) (*model.Result, error) {
	return maybeReturnResult(this.ean13Reader.Decode(image, hints))
}

func (this *upcAReader) getBarcodeFormat() model.BarcodeFormat {
	return model.FormatUPCA
}

func maybeReturnResult(result *model.Result, e error) (*model.Result, error) {
	if e != nil {
		return nil, e
	}
	text := result.GetText()
	if text[0] == '0' {
		upcaResult := model.NewResult(
			text[1:],
			nil,
			result.GetResultPoints(),
			model.FormatUPCA)
		if result.GetResultMetadata() != nil {
			upcaResult.PutAllMetadata(result.GetResultMetadata())
		}
		return upcaResult, nil
	} else {
		return nil, model.NewFormatException()
	}
}

type upcAWriter struct {
	subWriter symbology.Writer
}

func NewUPCAWriter() symbology.Writer {
	return &upcAWriter{
		subWriter: NewEAN13Writer(),
	}
}

func (this *upcAWriter) EncodeWithoutHint(contents string, format model.BarcodeFormat, width, height int) (*model.BitMatrix, error) {
	return this.Encode(contents, format, width, height, nil)
}

func (this *upcAWriter) Encode(contents string, format model.BarcodeFormat, width, height int, hints model.EncodeHints) (*model.BitMatrix, error) {
	if format != model.FormatUPCA {
		return nil, model.NewWriterException(
			"IllegalArgumentException: Can only encode UPC-A, but got %v", format)
	}
	return this.subWriter.Encode("0"+contents, model.FormatEAN13, width, height, hints)
}

var upceMiddleEndPattern = []int{1, 1, 1, 1, 1, 1}

var upceNumsysAndCheckDigitPatterns = [][]int{
	{0x38, 0x34, 0x32, 0x31, 0x2C, 0x26, 0x23, 0x2A, 0x29, 0x25},
	{0x07, 0x0B, 0x0D, 0x0E, 0x13, 0x19, 0x1C, 0x15, 0x16, 0x1A},
}

type upcEReader struct {
	*upceanReader
	decodeMiddleCounters []int
}

func NewUPCEReader() symbology.Reader {
	this := &upcEReader{
		decodeMiddleCounters: make([]int, 4),
	}
	this.upceanReader = newUPCEANReader(this)
	return this
}

func (this *upcEReader) decodeMiddle(row *model.BitArray, startRange []int, result []byte) (int, []byte, error) {
	counters := this.decodeMiddleCounters
	counters[0] = 0
	counters[1] = 0
	counters[2] = 0
	counters[3] = 0
	end := row.GetSize()
	rowOffset := startRange[1]

	lgPatternFound := 0

	result = append(result, '0')

	for x := 0; x < 6 && rowOffset < end; x++ {
		bestMatch, e := upceanDecodeDigit(row, counters, rowOffset, upceanLAndGPatterns)
		if e != nil {
			return 0, result, model.WrapNotFoundException(e)
		}
		result = append(result, '0'+byte(bestMatch%10))
		for _, counter := range counters {
			rowOffset += counter
		}
		if bestMatch >= 10 {
			lgPatternFound |= 1 << uint(5-x)
		}
	}

	result, e := determineNumSysAndCheckDigit(result, lgPatternFound)
	if e != nil {
		return 0, result, e
	}

	return rowOffset, result, nil
}

func (this *upcEReader) decodeEnd(row *model.BitArray, endStart int) ([]int, error) {
	return upceanFindGuardPattern(row, endStart, true, upceMiddleEndPattern)
}

func (this *upcEReader) checkChecksum(s string) (bool, error) {
	return upceanCheckChecksum(convertUPCEtoUPCA(s))
}

func determineNumSysAndCheckDigit(resultString []byte, lgPatternFound int) ([]byte, error) {
	for numSys := byte(0); numSys <= 1; numSys++ {
		for d := byte(0); d < 10; d++ {
			if lgPatternFound == upceNumsysAndCheckDigitPatterns[numSys][d] {
				resultString[0] = '0' + numSys
				resultString = append(resultString, '0'+d)
				return resultString, nil
			}
		}
	}
	return resultString, model.NewNotFoundException()
}

func (this *upcEReader) getBarcodeFormat() model.BarcodeFormat {
	return model.FormatUPCE
}

func convertUPCEtoUPCA(upce string) string {
	upceChars := upce[1:7]
	result := make([]byte, 0, 12)
	result = append(result, upce[0])
	lastChar := upceChars[5]
	switch lastChar {
	case '0', '1', '2':
		result = append(result, upceChars[0:2]...)
		result = append(result, lastChar)
		result = append(result, []byte("0000")...)
		result = append(result, upceChars[2:5]...)
	case '3':
		result = append(result, upceChars[0:3]...)
		result = append(result, []byte("00000")...)
		result = append(result, upceChars[3:5]...)
	case '4':
		result = append(result, upceChars[0:4]...)
		result = append(result, []byte("00000")...)
		result = append(result, upceChars[4])
	default:
		result = append(result, upceChars[0:5]...)
		result = append(result, []byte("0000")...)
		result = append(result, lastChar)
	}

	if len(upce) >= 8 {
		result = append(result, upce[7])
	}
	return string(result)
}

type upcEEncoder struct{}

func NewUPCEWriter() symbology.Writer {
	return NewUPCEANWriter(upcEEncoder{})
}

func (upcEEncoder) getSupportedWriteFormats() model.BarcodeFormats {
	return model.BarcodeFormats{model.FormatUPCE}
}

func (e upcEEncoder) encode(contents string) ([]bool, error) {
	return e.encodeWithHints(contents, nil)
}

func (upcEEncoder) encodeWithHints(contents string, hints model.EncodeHints) ([]bool, error) {
	length := len(contents)
	switch length {
	case 7:

		check, e := upceanGetStandardChecksum(convertUPCEtoUPCA(contents))
		if e != nil {
			return nil, model.NewWriterException("IllegalArgumentException: %s", e.Error())
		}
		contents += strconv.Itoa(check)
		break
	case 8:
		ok, e := upceanCheckStandardChecksum(convertUPCEtoUPCA(contents))
		if e != nil {
			return nil, model.NewWriterException("IllegalArgumentException: Illegal contents")
		}
		if !ok {
			return nil, model.NewWriterException("IllegalArgumentException: Contents do not pass checksum")
		}
		break
	default:
		return nil, model.NewWriterException("IllegalArgumentException: "+
			"Requested contents should be 7 or 8 digits long, but got %v", length)
	}

	if e := onedCheckNumeric(contents); e != nil {
		return nil, e
	}

	firstDigit := contents[0] - '0'
	if firstDigit != 0 && firstDigit != 1 {
		return nil, model.NewWriterException("IllegalArgumentException: Number system must be 0 or 1")
	}

	checkDigit := contents[7] - '0'
	parities := upceNumsysAndCheckDigitPatterns[firstDigit][checkDigit]
	result := make([]bool, upcEWriter_CODE_WIDTH)

	pos := onedAppendPattern(result, 0, upceanStartEndPattern, true)

	for i := 1; i <= 6; i++ {
		digit := contents[i] - '0'
		if (parities >> uint(6-i) & 1) == 1 {
			digit += 10
		}
		pos += onedAppendPattern(result, pos, upceanLAndGPatterns[digit], false)
	}

	onedAppendPattern(result, pos, upceanEndPattern, false)

	return result, nil
}
