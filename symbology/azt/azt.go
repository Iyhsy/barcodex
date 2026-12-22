package azt

import (
	"fmt"
	"github.com/Iyhsy/barcodex/codec"
	"github.com/Iyhsy/barcodex/model"
	"github.com/Iyhsy/barcodex/symbology"
	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/transform"
	"math"
	"math/bits"
	"strconv"
	"strings"
	"time"
)

const (
	TableUPPER = Table(iota)
	TableLOWER
	TableMIXED
	TableDIGIT
	TablePUNCT
	TableBINARY
)

type Table int

var (
	upperTable = []string{
		"CTRL_PS", " ", "A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L", "M", "N", "O", "P",
		"Q", "R", "S", "T", "U", "V", "W", "X", "Y", "Z", "CTRL_LL", "CTRL_ML", "CTRL_DL", "CTRL_BS",
	}

	lowerTable = []string{
		"CTRL_PS", " ", "a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l", "m", "n", "o", "p",
		"q", "r", "s", "t", "u", "v", "w", "x", "y", "z", "CTRL_US", "CTRL_ML", "CTRL_DL", "CTRL_BS",
	}

	mixedTable = []string{
		"CTRL_PS", " ", "\001", "\002", "\003", "\004", "\005", "\006", "\007", "\b", "\t", "\n",
		"\013", "\f", "\r", "\033", "\034", "\035", "\036", "\037", "@", "\\", "^", "_",
		"`", "|", "~", "\177", "CTRL_LL", "CTRL_UL", "CTRL_PL", "CTRL_BS",
	}

	punctTable = []string{
		"FLG(n)", "\r", "\r\n", ". ", ", ", ": ", "!", "\"", "#", "$", "%", "&", "'", "(", ")",
		"*", "+", ",", "-", ".", "/", ":", ";", "<", "=", ">", "?", "[", "]", "{", "}", "CTRL_UL",
	}

	digitTable = []string{
		"CTRL_PS", " ", "0", "1", "2", "3", "4", "5", "6", "7", "8", "9", ",", ".", "CTRL_UL", "CTRL_US",
	}

	defaultEncoding encoding.Encoding = charmap.ISO8859_1
)

type Decoder struct {
	ddata *DetectorResult
}

func NewDecoder() *Decoder {
	return &Decoder{}
}

func (this *Decoder) Decode(detectorResult *DetectorResult) (*codec.DecoderResult, error) {
	d := &Decoder{ddata: detectorResult}
	return d.decode()
}

func (this *Decoder) decode() (*codec.DecoderResult, error) {
	matrix := this.ddata.GetBits()
	rawbits := this.extractBits(matrix)
	correctedBits, err := this.correctBits(rawbits)
	if err != nil {
		return nil, model.WrapFormatException(err)
	}
	rawBytes := convertBoolArrayToByteArray(correctedBits.correctBits)
	result, e := this.getEncodedData(correctedBits.correctBits)
	if e != nil {
		return nil, model.WrapFormatException(e)
	}
	decoderResult := codec.NewDecoderResult(rawBytes, result, nil, fmt.Sprintf("%d%%", correctedBits.ecLevel))
	decoderResult.SetNumBits(len(correctedBits.correctBits))
	return decoderResult, nil
}

func (this *Decoder) HighLevelDecode(correctedBits []bool) (string, error) {
	return this.getEncodedData(correctedBits)
}

func (this *Decoder) getEncodedData(correctedBits []bool) (string, error) {
	endIndex := len(correctedBits)
	latchTable := TableUPPER
	shiftTable := TableUPPER

	capHint := 0
	if n := (len(correctedBits) - 5) / 4; n > 0 {
		capHint = n
	}
	result := make([]byte, 0, capHint)

	decodedBytes := make([]byte, 0)
	encoding := defaultEncoding

	index := 0
	for index < endIndex {
		if shiftTable == TableBINARY {
			if endIndex-index < 5 {
				break
			}
			length := readCode(correctedBits, index, 5)
			index += 5
			if length == 0 {
				if endIndex-index < 11 {
					break
				}
				length = readCode(correctedBits, index, 11) + 31
				index += 11
			}
			for charCount := 0; charCount < length; charCount++ {
				if endIndex-index < 8 {
					index = endIndex
					break
				}
				code := readCode(correctedBits, index, 8)
				decodedBytes = append(decodedBytes, byte(code))
				index += 8
			}

			shiftTable = latchTable
		} else {
			size := 5
			if shiftTable == TableDIGIT {
				size = 4
			}
			if endIndex-index < size {
				break
			}
			code := readCode(correctedBits, index, size)
			index += size
			str, e := getCharacter(shiftTable, code)
			if e != nil {
				return string(result), e
			}
			if str == "FLG(n)" {
				if endIndex-index < 3 {
					break
				}
				n := readCode(correctedBits, index, 3)
				index += 3

				result, _, e = transform.Append(encoding.NewDecoder(), result, decodedBytes)
				if e != nil {
					return string(result), e
				}
				decodedBytes = decodedBytes[:0]
				switch n {
				case 0:
					result = append(result, 29)
					break
				case 7:
					return string(result), model.NewFormatException("FLG(7) is reserved and illegal")
				default:

					eci := 0
					if endIndex-index < 4*n {
						return string(result), model.NewFormatException("truncated FLG(%d) ECI", n)
					}
					for n > 0 {
						n--
						nextDigit := readCode(correctedBits, index, 4)
						index += 4
						if nextDigit < 2 || nextDigit > 11 {
							return string(result), model.NewFormatException("Not a decimal digit")
						}
						eci = eci*10 + (nextDigit - 2)
					}
					charsetECI, e := codec.GetCharacterSetECIByValue(eci)
					if e != nil {
						return string(result), model.WrapFormatException(e)
					}
					if charsetECI == nil {
						return string(result), model.NewFormatException("ECI value %d is not registered", eci)
					}
					encoding = charsetECI.GetCharset()
				}

				shiftTable = latchTable
			} else if strings.HasPrefix(str, "CTRL_") {

				latchTable = shiftTable
				shiftTable = getTable(str[5])
				if str[6] == 'L' {
					latchTable = shiftTable
				}
			} else {

				decodedBytes = append(decodedBytes, str...)

				shiftTable = latchTable
			}
		}
	}
	result, _, e := transform.Append(encoding.NewDecoder(), result, decodedBytes)
	if e != nil {

		return string(result), model.WrapFormatException(e)
	}
	return string(result), nil
}

func getTable(t byte) Table {
	switch t {
	case 'L':
		return TableLOWER
	case 'P':
		return TablePUNCT
	case 'M':
		return TableMIXED
	case 'D':
		return TableDIGIT
	case 'B':
		return TableBINARY
	case 'U':
	default:
	}
	return TableUPPER
}

func getCharacter(table Table, code int) (string, error) {
	var tbl []string
	switch table {
	case TableUPPER:
		tbl = upperTable
	case TableLOWER:
		tbl = lowerTable
	case TableMIXED:
		tbl = mixedTable
	case TablePUNCT:
		tbl = punctTable
	case TableDIGIT:
		tbl = digitTable
	default:

		return "", model.NewFormatException("IllegalStateException: Bad table")
	}
	if code >= len(tbl) {
		return "", model.NewFormatException("OutOfRange: code(%v) > %v", code, len(tbl))
	}
	return tbl[code], nil
}

type correctedBitsResult struct {
	correctBits []bool
	ecLevel     int
}

func (this *Decoder) correctBits(rawbits []bool) (*correctedBitsResult, error) {
	var gf *codec.GenericGF
	var codewordSize int

	if this.ddata.GetNbLayers() <= 2 {
		codewordSize = 6
		gf = codec.GFAztecData6
	} else if this.ddata.GetNbLayers() <= 8 {
		codewordSize = 8
		gf = codec.GFAztecData8
	} else if this.ddata.GetNbLayers() <= 22 {
		codewordSize = 10
		gf = codec.GFAztecData10
	} else {
		codewordSize = 12
		gf = codec.GFAztecData12
	}

	numDataCodewords := this.ddata.GetNbDatablocks()
	numCodewords := len(rawbits) / codewordSize
	if numCodewords < numDataCodewords {
		return nil, model.NewFormatException("numCodewords (%v) < numDataCodewords (%v)", numCodewords, numDataCodewords)
	}
	offset := len(rawbits) % codewordSize

	dataWords := make([]int, numCodewords)
	for i := 0; i < numCodewords; i, offset = i+1, offset+codewordSize {
		dataWords[i] = readCode(rawbits, offset, codewordSize)
	}

	rsDecoder := codec.NewReedSolomonDecoder(gf)
	if ex := rsDecoder.Decode(dataWords, numCodewords-numDataCodewords); ex != nil {
		return nil, model.WrapFormatException(ex)
	}

	mask := (1 << codewordSize) - 1
	stuffedBits := 0
	for i := 0; i < numDataCodewords; i++ {
		dataWord := dataWords[i]
		if dataWord == 0 || dataWord == mask {
			return nil, model.NewFormatException("dataWord = %v, mask = %v", dataWord, mask)
		} else if dataWord == 1 || dataWord == mask-1 {
			stuffedBits++
		}
	}

	correctedBits := make([]bool, numDataCodewords*codewordSize-stuffedBits)
	index := 0
	for i := 0; i < numDataCodewords; i++ {
		dataWord := dataWords[i]
		if dataWord == 1 || dataWord == mask-1 {

			v := dataWord > 1
			for j := index; j < index+codewordSize-1; j++ {
				correctedBits[j] = v
			}
			index += codewordSize - 1
		} else {
			for bit := codewordSize - 1; bit >= 0; bit-- {
				correctedBits[index] = (dataWord & (1 << bit)) != 0
				index++
			}
		}
	}

	return &correctedBitsResult{
		correctBits: correctedBits,
		ecLevel:     100 * (numCodewords - numDataCodewords) / numCodewords,
	}, nil
}

func (this *Decoder) extractBits(matrix *model.BitMatrix) []bool {
	compact := this.ddata.IsCompact()
	layers := this.ddata.GetNbLayers()
	baseMatrixSize := layers * 4
	if compact {
		baseMatrixSize += 11
	} else {
		baseMatrixSize += 14
	}
	alignmentMap := make([]int, baseMatrixSize)
	rawbits := make([]bool, totalBitsInLayer(layers, compact))

	if compact {
		for i := 0; i < len(alignmentMap); i++ {
			alignmentMap[i] = i
		}
	} else {
		matrixSize := baseMatrixSize + 1 + 2*((baseMatrixSize/2-1)/15)
		origCenter := baseMatrixSize / 2
		center := matrixSize / 2
		for i := 0; i < origCenter; i++ {
			newOffset := i + i/15
			alignmentMap[origCenter-i-1] = center - newOffset - 1
			alignmentMap[origCenter+i] = center + newOffset + 1
		}
	}
	for i, rowOffset := 0, 0; i < layers; i++ {
		rowSize := (layers - i) * 4
		if compact {
			rowSize += 9
		} else {
			rowSize += 12
		}

		low := i * 2

		high := baseMatrixSize - 1 - low

		for j := 0; j < rowSize; j++ {
			columnOffset := j * 2
			for k := 0; k < 2; k++ {

				rawbits[rowOffset+columnOffset+k] =
					matrix.Get(alignmentMap[low+k], alignmentMap[low+j])

				rawbits[rowOffset+2*rowSize+columnOffset+k] =
					matrix.Get(alignmentMap[low+j], alignmentMap[high-k])

				rawbits[rowOffset+4*rowSize+columnOffset+k] =
					matrix.Get(alignmentMap[high-k], alignmentMap[high-j])

				rawbits[rowOffset+6*rowSize+columnOffset+k] =
					matrix.Get(alignmentMap[high-j], alignmentMap[low+k])
			}
		}
		rowOffset += rowSize * 8
	}
	return rawbits
}

func readCode(rawbits []bool, startIndex, length int) int {
	res := 0
	for i := startIndex; i < startIndex+length; i++ {
		res <<= 1
		if rawbits[i] {
			res |= 0x01
		}
	}
	return res
}

func readByte(rawbites []bool, startIndex int) byte {
	n := len(rawbites) - startIndex
	if n >= 8 {
		return byte(readCode(rawbites, startIndex, 8))
	}
	return byte(readCode(rawbites, startIndex, n) << (8 - n))
}

func convertBoolArrayToByteArray(boolArr []bool) []byte {
	byteArr := make([]byte, (len(boolArr)+7)/8)
	for i := 0; i < len(byteArr); i++ {
		byteArr[i] = readByte(boolArr, 8*i)
	}
	return byteArr
}

func totalBitsInLayer(layers int, compact bool) int {
	n := 112
	if compact {
		n = 88
	}
	return (n + 16*layers) * layers
}

type DetectorResult struct {
	*codec.DetectorResult

	compact      bool
	nbDatablocks int
	nbLayers     int
}

func NewDetectorResult(bits *model.BitMatrix, points []model.ResultPoint, compact bool, nbDatablocks, nbLayers int) *DetectorResult {
	return &DetectorResult{
		DetectorResult: codec.NewDetectorResult(bits, points),
		compact:        compact,
		nbDatablocks:   nbDatablocks,
		nbLayers:       nbLayers,
	}
}

func (d *DetectorResult) GetNbLayers() int {
	return d.nbLayers
}

func (d *DetectorResult) GetNbDatablocks() int {
	return d.nbDatablocks
}

func (d *DetectorResult) IsCompact() bool {
	return d.compact
}

var (
	expectedCornerBits = []int{
		0xee0,
		0x1dc,
		0x83b,
		0x707,
	}
)

type Detector struct {
	image *model.BitMatrix

	compact        bool
	nbLayers       int
	nbDataBlocks   int
	nbCenterLayers int
	shift          int
}

func NewDetector(image *model.BitMatrix) *Detector {
	return &Detector{
		image: image,
	}
}

func (this *Detector) DetectNoMirror() (*DetectorResult, error) {
	return this.Detect(false)
}

func (this *Detector) Detect(isMirror bool) (*DetectorResult, error) {
	det := &Detector{image: this.image}
	return det.detect(isMirror)
}

func (this *Detector) detect(isMirror bool) (*DetectorResult, error) {

	pCenter := this.getMatrixCenter()

	bullsEyeCorners, e := this.getBullsEyeCorners(pCenter)
	if e != nil {
		return nil, model.WrapNotFoundException(e)
	}

	if isMirror {
		bullsEyeCorners[0], bullsEyeCorners[2] = bullsEyeCorners[2], bullsEyeCorners[0]
	}

	e = this.extractParameters(bullsEyeCorners)
	if e != nil {
		return nil, model.WrapNotFoundException(e)
	}

	bits, e := this.sampleGrid(this.image,
		bullsEyeCorners[this.shift%4],
		bullsEyeCorners[(this.shift+1)%4],
		bullsEyeCorners[(this.shift+2)%4],
		bullsEyeCorners[(this.shift+3)%4])
	if e != nil {
		return nil, model.WrapNotFoundException(e)
	}

	corners := this.getMatrixCornerPoints(bullsEyeCorners)

	return NewDetectorResult(bits, corners, this.compact, this.nbDataBlocks, this.nbLayers), nil
}

func (this *Detector) extractParameters(bullsEyeCorners []model.ResultPoint) (e error) {
	if !this.isValidPoint(bullsEyeCorners[0]) || !this.isValidPoint(bullsEyeCorners[1]) ||
		!this.isValidPoint(bullsEyeCorners[2]) || !this.isValidPoint(bullsEyeCorners[3]) {
		return model.NewNotFoundException("invalid bulls eye enters: %v", bullsEyeCorners)
	}
	length := 2 * this.nbCenterLayers

	sides := []int{
		this.sampleLine(bullsEyeCorners[0], bullsEyeCorners[1], length),
		this.sampleLine(bullsEyeCorners[1], bullsEyeCorners[2], length),
		this.sampleLine(bullsEyeCorners[2], bullsEyeCorners[3], length),
		this.sampleLine(bullsEyeCorners[3], bullsEyeCorners[0], length),
	}

	this.shift, e = getRotation(sides, length)
	if e != nil {
		return model.WrapNotFoundException(e)
	}

	parameterData := int64(0)
	for i := 0; i < 4; i++ {
		side := int64(sides[(this.shift+i)%4])
		if this.compact {

			parameterData <<= 7
			parameterData += (side >> 1) & 0x7F
		} else {

			parameterData <<= 10
			parameterData += ((side >> 2) & (0x1f << 5)) + ((side >> 1) & 0x1F)
		}
	}

	correctedData, err := this.getCorrectedParameterData(parameterData, this.compact)
	if err != nil {
		return err
	}

	if this.compact {

		this.nbLayers = (correctedData >> 6) + 1
		this.nbDataBlocks = (correctedData & 0x3F) + 1
	} else {

		this.nbLayers = (correctedData >> 11) + 1
		this.nbDataBlocks = (correctedData & 0x7FF) + 1
	}
	return nil
}

func getRotation(sides []int, length int) (int, error) {

	cornerBits := 0
	for _, side := range sides {

		t := ((side >> (length - 2)) << 1) + (side & 1)
		cornerBits = (cornerBits << 3) + t
	}

	cornerBits = ((cornerBits & 1) << 11) + (cornerBits >> 1)

	for shift := 0; shift < 4; shift++ {
		if bits.OnesCount16(uint16(cornerBits^expectedCornerBits[shift])) <= 2 {
			return shift, nil
		}
	}
	return 0, model.NewNotFoundException("rotation not found")
}

func (this *Detector) getCorrectedParameterData(parameterData int64, compact bool) (int, error) {
	var numCodewords int
	var numDataCodewords int

	if compact {
		numCodewords = 7
		numDataCodewords = 2
	} else {
		numCodewords = 10
		numDataCodewords = 4
	}

	numECCodewords := numCodewords - numDataCodewords
	parameterWords := make([]int, numCodewords)
	for i := numCodewords - 1; i >= 0; i-- {
		parameterWords[i] = int(parameterData) & 0xF
		parameterData >>= 4
	}

	rsDecoder := codec.NewReedSolomonDecoder(codec.GFAztecParam)
	if err := rsDecoder.Decode(parameterWords, numECCodewords); err != nil {
		return 0, model.WrapNotFoundException(err)
	}

	result := 0
	for i := 0; i < numDataCodewords; i++ {
		result = (result << 4) + parameterWords[i]
	}
	return result, nil
}

func (this *Detector) getBullsEyeCorners(pCenter Point) ([]model.ResultPoint, error) {

	pina := pCenter
	pinb := pCenter
	pinc := pCenter
	pind := pCenter

	color := true

	for this.nbCenterLayers = 1; this.nbCenterLayers < 9; this.nbCenterLayers++ {
		pouta := this.getFirstDifferent(pina, color, 1, -1)
		poutb := this.getFirstDifferent(pinb, color, 1, 1)
		poutc := this.getFirstDifferent(pinc, color, -1, 1)
		poutd := this.getFirstDifferent(pind, color, -1, -1)

		if this.nbCenterLayers > 2 {
			q := distanceP(poutd, pouta) * float64(this.nbCenterLayers) / (distanceP(pind, pina) * float64(this.nbCenterLayers+2))
			if q < 0.75 || q > 1.25 || !this.isWhiteOrBlackRectangle(pouta, poutb, poutc, poutd) {
				break
			}
		}

		pina = pouta
		pinb = poutb
		pinc = poutc
		pind = poutd

		color = !color
	}

	if this.nbCenterLayers != 5 && this.nbCenterLayers != 7 {
		return nil, model.NewNotFoundException("nbCenterLayers = %v", this.nbCenterLayers)
	}

	this.compact = this.nbCenterLayers == 5

	pinax := model.NewResultPoint(float64(pina.getX())+0.5, float64(pina.getY())-0.5)
	pinbx := model.NewResultPoint(float64(pinb.getX())+0.5, float64(pinb.getY())+0.5)
	pincx := model.NewResultPoint(float64(pinc.getX())-0.5, float64(pinc.getY())+0.5)
	pindx := model.NewResultPoint(float64(pind.getX())-0.5, float64(pind.getY())-0.5)

	return expandSquare([]model.ResultPoint{pinax, pinbx, pincx, pindx},
		2*this.nbCenterLayers-3,
		2*this.nbCenterLayers), nil
}

func (this *Detector) getMatrixCenter() Point {

	var pointA model.ResultPoint
	var pointB model.ResultPoint
	var pointC model.ResultPoint
	var pointD model.ResultPoint

	d, e := codec.NewWhiteRectangleDetectorFromImage(this.image)
	if e == nil {
		if cornerPoints, err := d.Detect(); err != nil {
			e = err
		} else {
			pointA = cornerPoints[0]
			pointB = cornerPoints[1]
			pointC = cornerPoints[2]
			pointD = cornerPoints[3]
		}
	}
	if e != nil {

		cx := this.image.GetWidth() / 2
		cy := this.image.GetHeight() / 2
		pointA = this.getFirstDifferent(newPoint(cx+7, cy-7), false, 1, -1).toResultPoint()
		pointB = this.getFirstDifferent(newPoint(cx+7, cy+7), false, 1, 1).toResultPoint()
		pointC = this.getFirstDifferent(newPoint(cx-7, cy+7), false, -1, 1).toResultPoint()
		pointD = this.getFirstDifferent(newPoint(cx-7, cy-7), false, -1, -1).toResultPoint()
	}

	cx := codec.Round((pointA.GetX() + pointD.GetX() + pointB.GetX() + pointC.GetX()) / 4.0)
	cy := codec.Round((pointA.GetY() + pointD.GetY() + pointB.GetY() + pointC.GetY()) / 4.0)

	d, e = codec.NewWhiteRectangleDetector(this.image, 15, cx, cy)
	if e == nil {
		if cornerPoints, err := d.Detect(); err != nil {
			e = err
		} else {
			pointA = cornerPoints[0]
			pointB = cornerPoints[1]
			pointC = cornerPoints[2]
			pointD = cornerPoints[3]
		}
	}
	if e != nil {

		pointA = this.getFirstDifferent(newPoint(cx+7, cy-7), false, 1, -1).toResultPoint()
		pointB = this.getFirstDifferent(newPoint(cx+7, cy+7), false, 1, 1).toResultPoint()
		pointC = this.getFirstDifferent(newPoint(cx-7, cy+7), false, -1, 1).toResultPoint()
		pointD = this.getFirstDifferent(newPoint(cx-7, cy-7), false, -1, -1).toResultPoint()
	}

	cx = codec.Round((pointA.GetX() + pointD.GetX() + pointB.GetX() + pointC.GetX()) / 4.0)
	cy = codec.Round((pointA.GetY() + pointD.GetY() + pointB.GetY() + pointC.GetY()) / 4.0)

	return newPoint(cx, cy)
}

func (this *Detector) getMatrixCornerPoints(bullsEyeCorners []model.ResultPoint) []model.ResultPoint {
	return expandSquare(bullsEyeCorners, 2*this.nbCenterLayers, this.getDimension())
}

func (this *Detector) sampleGrid(
	image *model.BitMatrix,
	topLeft, topRight, bottomRight, bottomLeft model.ResultPoint) (*model.BitMatrix, error) {

	sampler := codec.GetGridSampler()
	dimension := this.getDimension()

	low := float64(dimension)/2.0 - float64(this.nbCenterLayers)
	high := float64(dimension)/2.0 + float64(this.nbCenterLayers)

	return sampler.SampleGrid(
		image,
		dimension,
		dimension,
		low, low,
		high, low,
		high, high,
		low, high,
		topLeft.GetX(), topLeft.GetY(),
		topRight.GetX(), topRight.GetY(),
		bottomRight.GetX(), bottomRight.GetY(),
		bottomLeft.GetX(), bottomLeft.GetY())
}

func (this *Detector) sampleLine(p1, p2 model.ResultPoint, size int) int {
	result := 0

	d := distanceRP(p1, p2)
	moduleSize := d / float64(size)

	px := p1.GetX()
	py := p1.GetY()
	dx := moduleSize * (p2.GetX() - p1.GetX()) / d
	dy := moduleSize * (p2.GetY() - p1.GetY()) / d
	for i := 0; i < size; i++ {
		if this.image.Get(codec.Round(px+float64(i)*dx), codec.Round(py+float64(i)*dy)) {
			result |= 1 << (size - i - 1)
		}
	}
	return result
}

func (this *Detector) isWhiteOrBlackRectangle(p1, p2, p3, p4 Point) bool {

	corr := 3

	p1 = newPoint(max(0, p1.getX()-corr), min(this.image.GetHeight()-1, p1.getY()+corr))
	p2 = newPoint(max(0, p2.getX()-corr), max(0, p2.getY()-corr))
	p3 = newPoint(min(this.image.GetWidth()-1, p3.getX()+corr),
		max(0, min(this.image.GetHeight()-1, p3.getY()-corr)))
	p4 = newPoint(min(this.image.GetWidth()-1, p4.getX()+corr),
		min(this.image.GetHeight()-1, p4.getY()+corr))

	cInit := this.getColor(p4, p1)

	if cInit == 0 {
		return false
	}

	c := this.getColor(p1, p2)

	if c != cInit {
		return false
	}

	c = this.getColor(p2, p3)

	if c != cInit {
		return false
	}

	c = this.getColor(p3, p4)

	return c == cInit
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

func (this *Detector) getColor(p1, p2 Point) int {
	d := distanceP(p1, p2)
	if d == 0.0 {
		return 0
	}
	dx := float64(p2.getX()-p1.getX()) / d
	dy := float64(p2.getY()-p1.getY()) / d
	err := 0

	px := float64(p1.getX())
	py := float64(p1.getY())

	colorModel := this.image.Get(p1.getX(), p1.getY())

	iMax := int(math.Floor(d))
	for i := 0; i < iMax; i++ {
		if this.image.Get(codec.Round(px), codec.Round(py)) != colorModel {
			err++
		}
		px += dx
		py += dy
	}

	errRatio := float64(err) / d

	if errRatio > 0.1 && errRatio < 0.9 {
		return 0
	}

	if errRatio <= 0.1 == colorModel {
		return 1
	}
	return -1
}

func (this *Detector) getFirstDifferent(init Point, color bool, dx, dy int) Point {
	x := init.getX() + dx
	y := init.getY() + dy

	for this.isValid(x, y) && this.image.Get(x, y) == color {
		x += dx
		y += dy
	}

	x -= dx
	y -= dy

	for this.isValid(x, y) && this.image.Get(x, y) == color {
		x += dx
	}
	x -= dx

	for this.isValid(x, y) && this.image.Get(x, y) == color {
		y += dy
	}
	y -= dy

	return newPoint(x, y)
}

func expandSquare(cornerPoints []model.ResultPoint, oldSide, newSide int) []model.ResultPoint {
	ratio := float64(newSide) / float64(2*oldSide)
	dx := cornerPoints[0].GetX() - cornerPoints[2].GetX()
	dy := cornerPoints[0].GetY() - cornerPoints[2].GetY()
	centerx := (cornerPoints[0].GetX() + cornerPoints[2].GetX()) / 2.0
	centery := (cornerPoints[0].GetY() + cornerPoints[2].GetY()) / 2.0

	result0 := model.NewResultPoint(centerx+ratio*dx, centery+ratio*dy)
	result2 := model.NewResultPoint(centerx-ratio*dx, centery-ratio*dy)

	dx = cornerPoints[1].GetX() - cornerPoints[3].GetX()
	dy = cornerPoints[1].GetY() - cornerPoints[3].GetY()
	centerx = (cornerPoints[1].GetX() + cornerPoints[3].GetX()) / 2.0
	centery = (cornerPoints[1].GetY() + cornerPoints[3].GetY()) / 2.0
	result1 := model.NewResultPoint(centerx+ratio*dx, centery+ratio*dy)
	result3 := model.NewResultPoint(centerx-ratio*dx, centery-ratio*dy)

	return []model.ResultPoint{result0, result1, result2, result3}
}

func (this *Detector) isValid(x, y int) bool {
	return x >= 0 && x < this.image.GetWidth() && y >= 0 && y < this.image.GetHeight()
}

func (this *Detector) isValidPoint(point model.ResultPoint) bool {
	x := codec.Round(point.GetX())
	y := codec.Round(point.GetY())
	return this.isValid(x, y)
}

func distanceP(a, b Point) float64 {
	return codec.DistanceInt(a.getX(), a.getY(), b.getX(), b.getY())
}

func distanceRP(a, b model.ResultPoint) float64 {
	return codec.DistanceFloat(a.GetX(), a.GetY(), b.GetX(), b.GetY())
}

func (this *Detector) getDimension() int {
	if this.compact {
		return 4*this.nbLayers + 11
	}
	return 4*this.nbLayers + 2*((2*this.nbLayers+6)/15) + 15
}

type Point struct {
	x, y int
}

func (p Point) toResultPoint() model.ResultPoint {
	return model.NewResultPoint(float64(p.x), float64(p.y))
}

func newPoint(x, y int) Point {
	return Point{x: x, y: y}
}

func (p Point) getX() int {
	return p.x
}

func (p Point) getY() int {
	return p.y
}

func (p Point) String() string {
	return fmt.Sprintf("<%d %d>", p.x, p.y)
}

type Reader struct{}

var _ symbology.Reader = &Reader{}

func NewReader() *Reader {
	return &Reader{}
}

func (r *Reader) DecodeWithoutHints(image *model.BinaryBitmap) (*model.Result, error) {
	return r.Decode(image, nil)
}

func (r *Reader) Decode(image *model.BinaryBitmap, hints model.DecodeHints) (*model.Result, error) {

	var notFoundException error
	var formatException error
	bmp, err := image.GetBlackMatrix()
	if err != nil {
		return nil, model.WrapReaderException(err)
	}
	det := NewDetector(bmp)
	var points []model.ResultPoint
	var decoderResult *codec.DecoderResult

	detectorResult, err := det.Detect(false)
	if err != nil {
		notFoundException = model.WrapNotFoundException(err)
	} else {
		points = detectorResult.GetPoints()
		decoderResult, err = NewDecoder().Decode(detectorResult)
		if err != nil {
			formatException = model.WrapFormatException(err)
		}
	}
	if decoderResult == nil {
		detectorResult, err = det.Detect(true)
		if err != nil {
			err = model.WrapNotFoundException(err)
		} else {
			points = detectorResult.GetPoints()
			decoderResult, err = NewDecoder().Decode(detectorResult)
			if err != nil {
				err = model.WrapFormatException(err)
				formatException = err
			}
		}
	}
	if err != nil {
		if formatException != nil {
			return nil, formatException
		}
		if notFoundException != nil {
			return nil, notFoundException
		}
		return nil, model.WrapReaderException(err)
	}

	if hints != nil {
		rpcb, ok := hints[model.DecodeHintNeedResultPointCallback].(model.ResultPointCallback)
		if ok && rpcb != nil {
			for _, point := range points {
				rpcb(point)
			}
		}
	}

	result := model.NewResultWithNumBits(
		decoderResult.GetText(),
		decoderResult.GetRawBytes(),
		decoderResult.GetNumBits(),
		points,
		model.FormatAztec,
		time.Now().UnixNano()/int64(time.Millisecond))

	byteSegments := decoderResult.GetByteSegments()
	if byteSegments != nil {
		result.PutMetadata(model.MetadataByteSegments, byteSegments)
	}
	ecLevel := decoderResult.GetECLevel()
	if ecLevel != "" {
		result.PutMetadata(model.MetadataErrorCorrectionLevel, ecLevel)
	}
	result.PutMetadata(model.MetadataSymbologyIdentifier, "]z"+strconv.Itoa(decoderResult.GetSymbologyModifier()))

	return result, nil
}

func (r *Reader) Reset() {
}
