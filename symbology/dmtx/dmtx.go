package dmtx

import (
	"fmt"
	"github.com/Iyhsy/barcodex/codec"
	"github.com/Iyhsy/barcodex/model"
	"github.com/Iyhsy/barcodex/symbology"
	"github.com/Iyhsy/barcodex/symbology/qr"
	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"
	"math"
	"strconv"
	"strings"
)

const (
	ModePDAEncode Mode = iota
	ModeASCIIEncode
	ModeC40Encode
	ModeTextEncode
	ModeANSIX12Encode
	ModeEDIFACTEncode
	ModeBase256Encode
	ModeECIEncode

	pad = 129

	dmtxWriter_QUIET_ZONE_SIZE = 1

	latchToC40 = 230

	latchToBase256 = 231

	upperShift = 235

	macro05 = 236

	macro06 = 237

	latchToANSIX12 = 238

	latchToText = 239

	latchToEDIFACT = 240

	c40Unlatch = 254

	x12Unlatch = 254

	macro05Header = "[)>\u001E05\u001D"

	macro06Header = "[)>\u001E06\u001D"

	macroTrailer = "\u001E\u0004"

	asciiEncodation   = 0
	c40Encodation     = 1
	textEncodation    = 2
	x12Encodation     = 3
	edifactEncodation = 4
	base256Encodation = 5

	ShapeForceNone = SymbolShapeHint(iota - 28)
	ShapeForceSquare
	ShapeForceRectangle
)

type BitMatrixParser struct {
	mappingBitMatrix  *model.BitMatrix
	readMappingMatrix *model.BitMatrix
	version           *Version
}

func NewBitMatrixParser(bitMatrix *model.BitMatrix) (*BitMatrixParser, error) {
	dimension := bitMatrix.GetHeight()
	if dimension < 8 || dimension > 144 || (dimension&0x01) != 0 {
		return nil, model.NewFormatException("dimension = %v", dimension)
	}

	version, e := readVersion(bitMatrix)
	if e != nil {
		return nil, e
	}
	mappingBitMatrix, _ := extractDataRegion(version, bitMatrix)
	readMappingMatrix, _ := model.NewBitMatrix(mappingBitMatrix.GetWidth(), mappingBitMatrix.GetHeight())
	return &BitMatrixParser{
		mappingBitMatrix:  mappingBitMatrix,
		readMappingMatrix: readMappingMatrix,
		version:           version,
	}, nil
}

func (p *BitMatrixParser) GetVersion() *Version {
	return p.version
}

func readVersion(bitMatrix *model.BitMatrix) (*Version, error) {
	numRows := bitMatrix.GetHeight()
	numColumns := bitMatrix.GetWidth()
	return getVersionForDimensions(numRows, numColumns)
}

func (p *BitMatrixParser) readCodewords() ([]byte, error) {

	result := make([]byte, p.version.getTotalCodewords())
	resultOffset := 0

	row := 4
	column := 0

	numRows := p.mappingBitMatrix.GetHeight()
	numColumns := p.mappingBitMatrix.GetWidth()

	corner1Read := false
	corner2Read := false
	corner3Read := false
	corner4Read := false

	for {

		if (row == numRows) && (column == 0) && !corner1Read {
			result[resultOffset] = p.readCorner1(numRows, numColumns)
			resultOffset++
			row -= 2
			column += 2
			corner1Read = true
		} else if (row == numRows-2) && (column == 0) && ((numColumns & 0x03) != 0) && !corner2Read {
			result[resultOffset] = p.readCorner2(numRows, numColumns)
			resultOffset++
			row -= 2
			column += 2
			corner2Read = true
		} else if (row == numRows+4) && (column == 2) && ((numColumns & 0x07) == 0) && !corner3Read {
			result[resultOffset] = p.readCorner3(numRows, numColumns)
			resultOffset++
			row -= 2
			column += 2
			corner3Read = true
		} else if (row == numRows-2) && (column == 0) && ((numColumns & 0x07) == 4) && !corner4Read {
			result[resultOffset] = p.readCorner4(numRows, numColumns)
			resultOffset++
			row -= 2
			column += 2
			corner4Read = true
		} else {

			for {
				if (row < numRows) && (column >= 0) && !p.readMappingMatrix.Get(column, row) {
					result[resultOffset] = p.readUtah(row, column, numRows, numColumns)
					resultOffset++
				}
				row -= 2
				column += 2
				if !((row >= 0) && (column < numColumns)) {
					break
				}
			}
			row += 1
			column += 3

			for {
				if (row >= 0) && (column < numColumns) && !p.readMappingMatrix.Get(column, row) {
					result[resultOffset] = p.readUtah(row, column, numRows, numColumns)
					resultOffset++
				}
				row += 2
				column -= 2
				if !((row < numRows) && (column >= 0)) {
					break
				}
			}
			row += 3
			column += 1
		}

		if !((row < numRows) || (column < numColumns)) {
			break
		}
	}

	if t := p.version.getTotalCodewords(); resultOffset != t {
		return nil, model.NewFormatException(
			"resultOffset=%v, totalCodewords=%v", resultOffset, t)
	}
	return result, nil
}

func (p *BitMatrixParser) readModule(row, column, numRows, numColumns int) bool {

	if row < 0 {
		row += numRows
		column += 4 - ((numRows + 4) & 0x07)
	}
	if column < 0 {
		column += numColumns
		row += 4 - ((numColumns + 4) & 0x07)
	}
	if row >= numRows {
		row -= numRows
	}
	p.readMappingMatrix.Set(column, row)
	return p.mappingBitMatrix.Get(column, row)
}

func (p *BitMatrixParser) readUtah(row, column, numRows, numColumns int) byte {
	currentByte := byte(0)
	if p.readModule(row-2, column-2, numRows, numColumns) {
		currentByte |= 1
	}
	currentByte <<= 1
	if p.readModule(row-2, column-1, numRows, numColumns) {
		currentByte |= 1
	}
	currentByte <<= 1
	if p.readModule(row-1, column-2, numRows, numColumns) {
		currentByte |= 1
	}
	currentByte <<= 1
	if p.readModule(row-1, column-1, numRows, numColumns) {
		currentByte |= 1
	}
	currentByte <<= 1
	if p.readModule(row-1, column, numRows, numColumns) {
		currentByte |= 1
	}
	currentByte <<= 1
	if p.readModule(row, column-2, numRows, numColumns) {
		currentByte |= 1
	}
	currentByte <<= 1
	if p.readModule(row, column-1, numRows, numColumns) {
		currentByte |= 1
	}
	currentByte <<= 1
	if p.readModule(row, column, numRows, numColumns) {
		currentByte |= 1
	}
	return currentByte
}

func (p *BitMatrixParser) readCorner1(numRows, numColumns int) byte {
	currentByte := byte(0)
	if p.readModule(numRows-1, 0, numRows, numColumns) {
		currentByte |= 1
	}
	currentByte <<= 1
	if p.readModule(numRows-1, 1, numRows, numColumns) {
		currentByte |= 1
	}
	currentByte <<= 1
	if p.readModule(numRows-1, 2, numRows, numColumns) {
		currentByte |= 1
	}
	currentByte <<= 1
	if p.readModule(0, numColumns-2, numRows, numColumns) {
		currentByte |= 1
	}
	currentByte <<= 1
	if p.readModule(0, numColumns-1, numRows, numColumns) {
		currentByte |= 1
	}
	currentByte <<= 1
	if p.readModule(1, numColumns-1, numRows, numColumns) {
		currentByte |= 1
	}
	currentByte <<= 1
	if p.readModule(2, numColumns-1, numRows, numColumns) {
		currentByte |= 1
	}
	currentByte <<= 1
	if p.readModule(3, numColumns-1, numRows, numColumns) {
		currentByte |= 1
	}
	return currentByte
}

func (p *BitMatrixParser) readCorner2(numRows, numColumns int) byte {
	currentByte := byte(0)
	if p.readModule(numRows-3, 0, numRows, numColumns) {
		currentByte |= 1
	}
	currentByte <<= 1
	if p.readModule(numRows-2, 0, numRows, numColumns) {
		currentByte |= 1
	}
	currentByte <<= 1
	if p.readModule(numRows-1, 0, numRows, numColumns) {
		currentByte |= 1
	}
	currentByte <<= 1
	if p.readModule(0, numColumns-4, numRows, numColumns) {
		currentByte |= 1
	}
	currentByte <<= 1
	if p.readModule(0, numColumns-3, numRows, numColumns) {
		currentByte |= 1
	}
	currentByte <<= 1
	if p.readModule(0, numColumns-2, numRows, numColumns) {
		currentByte |= 1
	}
	currentByte <<= 1
	if p.readModule(0, numColumns-1, numRows, numColumns) {
		currentByte |= 1
	}
	currentByte <<= 1
	if p.readModule(1, numColumns-1, numRows, numColumns) {
		currentByte |= 1
	}
	return currentByte
}

func (p *BitMatrixParser) readCorner3(numRows, numColumns int) byte {
	currentByte := byte(0)
	if p.readModule(numRows-1, 0, numRows, numColumns) {
		currentByte |= 1
	}
	currentByte <<= 1
	if p.readModule(numRows-1, numColumns-1, numRows, numColumns) {
		currentByte |= 1
	}
	currentByte <<= 1
	if p.readModule(0, numColumns-3, numRows, numColumns) {
		currentByte |= 1
	}
	currentByte <<= 1
	if p.readModule(0, numColumns-2, numRows, numColumns) {
		currentByte |= 1
	}
	currentByte <<= 1
	if p.readModule(0, numColumns-1, numRows, numColumns) {
		currentByte |= 1
	}
	currentByte <<= 1
	if p.readModule(1, numColumns-3, numRows, numColumns) {
		currentByte |= 1
	}
	currentByte <<= 1
	if p.readModule(1, numColumns-2, numRows, numColumns) {
		currentByte |= 1
	}
	currentByte <<= 1
	if p.readModule(1, numColumns-1, numRows, numColumns) {
		currentByte |= 1
	}
	return currentByte
}

func (p *BitMatrixParser) readCorner4(numRows, numColumns int) byte {
	currentByte := byte(0)
	if p.readModule(numRows-3, 0, numRows, numColumns) {
		currentByte |= 1
	}
	currentByte <<= 1
	if p.readModule(numRows-2, 0, numRows, numColumns) {
		currentByte |= 1
	}
	currentByte <<= 1
	if p.readModule(numRows-1, 0, numRows, numColumns) {
		currentByte |= 1
	}
	currentByte <<= 1
	if p.readModule(0, numColumns-2, numRows, numColumns) {
		currentByte |= 1
	}
	currentByte <<= 1
	if p.readModule(0, numColumns-1, numRows, numColumns) {
		currentByte |= 1
	}
	currentByte <<= 1
	if p.readModule(1, numColumns-1, numRows, numColumns) {
		currentByte |= 1
	}
	currentByte <<= 1
	if p.readModule(2, numColumns-1, numRows, numColumns) {
		currentByte |= 1
	}
	currentByte <<= 1
	if p.readModule(3, numColumns-1, numRows, numColumns) {
		currentByte |= 1
	}
	return currentByte
}

func extractDataRegion(version *Version, bitMatrix *model.BitMatrix) (*model.BitMatrix, error) {
	symbolSizeRows := version.getSymbolSizeRows()
	symbolSizeColumns := version.getSymbolSizeColumns()

	if bitMatrix.GetHeight() != symbolSizeRows {
		return nil, model.NewFormatException(
			"IllegalArgumentException: Dimension of bitMatrix must match the version size")
	}

	dataRegionSizeRows := version.getDataRegionSizeRows()
	dataRegionSizeColumns := version.getDataRegionSizeColumns()

	numDataRegionsRow := symbolSizeRows / dataRegionSizeRows
	numDataRegionsColumn := symbolSizeColumns / dataRegionSizeColumns

	sizeDataRegionRow := numDataRegionsRow * dataRegionSizeRows
	sizeDataRegionColumn := numDataRegionsColumn * dataRegionSizeColumns

	bitMatrixWithoutAlignment, _ := model.NewBitMatrix(sizeDataRegionColumn, sizeDataRegionRow)
	for dataRegionRow := 0; dataRegionRow < numDataRegionsRow; dataRegionRow++ {
		dataRegionRowOffset := dataRegionRow * dataRegionSizeRows
		for dataRegionColumn := 0; dataRegionColumn < numDataRegionsColumn; dataRegionColumn++ {
			dataRegionColumnOffset := dataRegionColumn * dataRegionSizeColumns
			for i := 0; i < dataRegionSizeRows; i++ {
				readRowOffset := dataRegionRow*(dataRegionSizeRows+2) + 1 + i
				writeRowOffset := dataRegionRowOffset + i
				for j := 0; j < dataRegionSizeColumns; j++ {
					readColumnOffset := dataRegionColumn*(dataRegionSizeColumns+2) + 1 + j
					if bitMatrix.Get(readColumnOffset, readRowOffset) {
						writeColumnOffset := dataRegionColumnOffset + j
						bitMatrixWithoutAlignment.Set(writeColumnOffset, writeRowOffset)
					}
				}
			}
		}
	}
	return bitMatrixWithoutAlignment, nil
}

type DataBlock struct {
	numDataCodewords int
	codewords        []byte
}

func getDataBlocks(rawCodewords []byte, version *Version) ([]DataBlock, error) {

	ecBlocks := version.getECBlocks()

	totalBlocks := 0
	ecBlockArray := ecBlocks.getECBlocks()
	for _, ecBlock := range ecBlockArray {
		totalBlocks += ecBlock.getCount()
	}

	result := make([]DataBlock, totalBlocks)
	numResultBlocks := 0
	for _, ecBlock := range ecBlockArray {
		for i := 0; i < ecBlock.getCount(); i++ {
			numDataCodewords := ecBlock.getDataCodewords()
			numBlockCodewords := ecBlocks.getECCodewords() + numDataCodewords
			result[numResultBlocks].numDataCodewords = numDataCodewords
			result[numResultBlocks].codewords = make([]byte, numBlockCodewords)
			numResultBlocks++
		}
	}

	longerBlocksTotalCodewords := len(result[0].codewords)

	longerBlocksNumDataCodewords := longerBlocksTotalCodewords - ecBlocks.getECCodewords()
	shorterBlocksNumDataCodewords := longerBlocksNumDataCodewords - 1

	rawCodewordsOffset := 0
	for i := 0; i < shorterBlocksNumDataCodewords; i++ {
		for j := 0; j < numResultBlocks; j++ {
			result[j].codewords[i] = rawCodewords[rawCodewordsOffset]
			rawCodewordsOffset++
		}
	}

	specialVersion := version.getVersionNumber() == 24
	numLongerBlocks := numResultBlocks
	if specialVersion {
		numLongerBlocks = 8
	}
	for j := 0; j < numLongerBlocks; j++ {
		result[j].codewords[longerBlocksNumDataCodewords-1] = rawCodewords[rawCodewordsOffset]
		rawCodewordsOffset++
	}

	max := len(result[0].codewords)
	for i := longerBlocksNumDataCodewords; i < max; i++ {
		for j := 0; j < numResultBlocks; j++ {
			jOffset := j
			iOffset := i
			if specialVersion {
				jOffset = (j + 8) % numResultBlocks
				if jOffset > 7 {
					iOffset = i - 1
				}
			}
			result[jOffset].codewords[iOffset] = rawCodewords[rawCodewordsOffset]
			rawCodewordsOffset++
		}
	}

	if rawCodewordsOffset != len(rawCodewords) {
		return nil, model.NewFormatException(
			"rawCodewordsOffset=%v, len(rawCodewords)=%v", rawCodewordsOffset, len(rawCodewords))
	}

	return result, nil
}

func (d *DataBlock) getNumDataCodewords() int {
	return d.numDataCodewords
}

func (d *DataBlock) getCodewords() []byte {
	return d.codewords
}

type Mode int

var (
	c40BasicSetChars = []byte{
		'*', '*', '*', ' ', '0', '1', '2', '3', '4', '5', '6', '7', '8', '9',
		'A', 'B', 'C', 'D', 'E', 'F', 'G', 'H', 'I', 'J', 'K', 'L', 'M', 'N',
		'O', 'P', 'Q', 'R', 'S', 'T', 'U', 'V', 'W', 'X', 'Y', 'Z',
	}

	c40Shift2SetChars = []byte{
		'!', '"', '#', '$', '%', '&', '\'', '(', ')', '*', '+', ',', '-', '.',
		'/', ':', ';', '<', '=', '>', '?', '@', '[', '\\', ']', '^', '_',
	}

	textBasicSetChars = []byte{
		'*', '*', '*', ' ', '0', '1', '2', '3', '4', '5', '6', '7', '8', '9',
		'a', 'b', 'c', 'd', 'e', 'f', 'g', 'h', 'i', 'j', 'k', 'l', 'm', 'n',
		'o', 'p', 'q', 'r', 's', 't', 'u', 'v', 'w', 'x', 'y', 'z',
	}

	textShift2SetChars = c40Shift2SetChars

	textShift3SetChars = []byte{
		'`', 'A', 'B', 'C', 'D', 'E', 'F', 'G', 'H', 'I', 'J', 'K', 'L', 'M', 'N',
		'O', 'P', 'Q', 'R', 'S', 'T', 'U', 'V', 'W', 'X', 'Y', 'Z', '{', '|', '}', '~', 127,
	}
)

type intSet map[int]struct{}

func (s intSet) add(n int) {
	s[n] = struct{}{}
}

func (s intSet) contains(n int) bool {
	_, ok := s[n]
	return ok
}

func decodeBitStream(bytes []byte) (*codec.DecoderResult, error) {
	bits := codec.NewBitSource(bytes)
	result := make([]byte, 0, 100)
	resultTrailer := make([]byte, 0)
	byteSegments := make([][]byte, 0, 1)
	mode := ModeASCIIEncode

	fnc1Positions := intSet{}
	symbologyModifier := 0
	isECIencoded := false
	var eciSegments []eciSegment

	for mode != ModePDAEncode && (bits.Available() > 0 || mode == ModeECIEncode) {
		var e error
		if mode == ModeASCIIEncode {
			mode, result, resultTrailer, e = decodeAsciiSegment(bits, result, resultTrailer, fnc1Positions)
		} else {
			switch mode {
			case ModeC40Encode:
				result, e = decodeC40Segment(bits, result, fnc1Positions)
			case ModeTextEncode:
				result, e = decodeTextSegment(bits, result, fnc1Positions)
			case ModeANSIX12Encode:
				result, e = decodeAnsiX12Segment(bits, result)
			case ModeEDIFACTEncode:
				result = decodeEdifactSegment(bits, result)
			case ModeBase256Encode:
				result, byteSegments, e = decodeBase256Segment(bits, result, byteSegments)
			case ModeECIEncode:
				var eci int
				eci, e = decodeECISegment(bits)
				if e == nil {
					var cs *codec.CharacterSetECI
					cs, e = codec.GetCharacterSetECIByValue(eci)
					if e == nil {
						eciSegments = append(eciSegments, eciSegment{len(result), cs.GetCharset()})
					}
				}
				isECIencoded = true
			default:
				return nil, model.NewFormatException("mode = %v", mode)
			}
			mode = ModeASCIIEncode
		}
		if e != nil {
			return nil, e
		}
	}
	if len(resultTrailer) > 0 {
		result = append(result, resultTrailer...)
	}

	if len(byteSegments) == 0 {
		byteSegments = nil
	}
	text, e := decodeTextWithECI(result, eciSegments)
	if e != nil {
		return nil, e
	}
	if isECIencoded {

		if fnc1Positions.contains(0) || fnc1Positions.contains(4) {
			symbologyModifier = 5
		} else if fnc1Positions.contains(1) || fnc1Positions.contains(5) {
			symbologyModifier = 6
		} else {
			symbologyModifier = 4
		}
	} else {
		if fnc1Positions.contains(0) || fnc1Positions.contains(4) {
			symbologyModifier = 2
		} else if fnc1Positions.contains(1) || fnc1Positions.contains(5) {
			symbologyModifier = 3
		} else {
			symbologyModifier = 1
		}
	}

	return codec.NewDecoderResultWithSymbologyModifier(bytes, text, byteSegments, "", symbologyModifier), nil
}

type eciSegment struct {
	pos     int
	charset encoding.Encoding
}

func decodeTextWithECI(result []byte, eciSegments []eciSegment) (string, error) {
	if len(eciSegments) == 0 {
		b, e := charmap.ISO8859_1.NewDecoder().Bytes(result)
		if e != nil {
			return "", e
		}
		return string(b), nil
	}
	out := make([]byte, 0, len(result))
	start := 0
	cur := encoding.Encoding(charmap.ISO8859_1)
	for _, seg := range eciSegments {
		if seg.pos < start {
			continue
		}
		if seg.pos > start {
			b, e := cur.NewDecoder().Bytes(result[start:seg.pos])
			if e != nil {
				return "", e
			}
			out = append(out, b...)
		}
		cur = seg.charset
		start = seg.pos
	}
	if start < len(result) {
		b, e := cur.NewDecoder().Bytes(result[start:])
		if e != nil {
			return "", e
		}
		out = append(out, b...)
	}
	return string(out), nil
}

func decodeECISegment(bits *codec.BitSource) (int, error) {
	if bits.Available() < 8 {
		return 0, model.NewFormatException("ECI: insufficient bits")
	}
	c1, _ := bits.ReadBits(8)
	if c1 == 0 {
		return 0, model.NewFormatException("ECI: invalid c1")
	}
	if c1 <= 127 {
		return c1 - 1, nil
	}
	if c1 <= 191 {
		if bits.Available() < 8 {
			return 0, model.NewFormatException("ECI: insufficient bits")
		}
		c2, _ := bits.ReadBits(8)
		if c2 == 0 || c2 == 255 {
			return 0, model.NewFormatException("ECI: invalid c2")
		}
		return (c1-128)*254 + (c2 - 1) + 127, nil
	}
	if c1 <= 207 {
		if bits.Available() < 16 {
			return 0, model.NewFormatException("ECI: insufficient bits")
		}
		c2, _ := bits.ReadBits(8)
		c3, _ := bits.ReadBits(8)
		if c2 == 0 || c2 == 255 || c3 == 0 || c3 == 255 {
			return 0, model.NewFormatException("ECI: invalid c2/c3")
		}
		return (c1-192)*64516 + (c2-1)*254 + (c3 - 1) + 16383, nil
	}
	return 0, model.NewFormatException("ECI: invalid c1")
}

func decodeAsciiSegment(bits *codec.BitSource, result, resultTrailer []byte, fnc1positions intSet) (Mode, []byte, []byte, error) {
	upperShift := false
	for bits.Available() > 0 {
		oneByte, _ := bits.ReadBits(8)
		if oneByte == 0 {
			return ModeASCIIEncode, result, resultTrailer, model.NewFormatException("oneByte == 0")
		} else if oneByte <= 128 {
			if upperShift {
				oneByte += 128

			}
			result = append(result, byte(oneByte-1))
			return ModeASCIIEncode, result, resultTrailer, nil
		} else if oneByte == 129 {
			return ModePDAEncode, result, resultTrailer, nil
		} else if oneByte <= 229 {
			value := oneByte - 130
			if value < 10 {
				result = append(result, '0')
			}
			result = append(result, []byte(strconv.Itoa(value))...)
		} else {
			switch oneByte {
			case 230:
				return ModeC40Encode, result, resultTrailer, nil
			case 231:
				return ModeBase256Encode, result, resultTrailer, nil
			case 232:
				fnc1positions.add(len(result))
				result = append(result, 29)
				break
			case 233, 234:

				break
			case 235:
				upperShift = true
				break
			case 236:
				result = append(result, []byte("[)>\u001E05\u001D")...)
				resultTrailer = append([]byte("\u001E\u0004"), resultTrailer...)
				break
			case 237:
				result = append(result, []byte("[)>\u001E06\u001D")...)
				resultTrailer = append([]byte("\u001E\u0004"), resultTrailer...)
				break
			case 238:
				return ModeANSIX12Encode, result, resultTrailer, nil
			case 239:
				return ModeTextEncode, result, resultTrailer, nil
			case 240:
				return ModeEDIFACTEncode, result, resultTrailer, nil
			case 241:
				return ModeECIEncode, result, resultTrailer, nil
			default:

				if oneByte != 254 || bits.Available() != 0 {
					return ModeASCIIEncode, result, resultTrailer, model.NewFormatException(
						"oneByte=%v, bits.Available()=%v", oneByte, bits.Available())
				}
				break
			}
		}
	}
	return ModeASCIIEncode, result, resultTrailer, nil
}

func decodeC40Segment(bits *codec.BitSource, result []byte, fnc1positions intSet) ([]byte, error) {

	upperShift := false

	cValues := make([]int, 3)
	shift := 0

	for bits.Available() > 0 {

		if bits.Available() == 8 {
			return result, nil
		}
		firstByte, _ := bits.ReadBits(8)
		if firstByte == 254 {
			return result, nil
		}

		secondByte, _ := bits.ReadBits(8)
		parseTwoBytes(firstByte, secondByte, cValues)

		for i := 0; i < 3; i++ {
			cValue := cValues[i]
			switch shift {
			case 0:
				if cValue < 3 {
					shift = cValue + 1
				} else if cValue < len(c40BasicSetChars) {
					c40char := c40BasicSetChars[cValue]
					if upperShift {
						result = append(result, c40char+128)
						upperShift = false
					} else {
						result = append(result, c40char)
					}
				} else {
					return result, model.NewFormatException("cValue = %v", cValue)
				}
				break
			case 1:
				if upperShift {
					result = append(result, byte(cValue+128))
					upperShift = false
				} else {
					result = append(result, byte(cValue))
				}
				shift = 0
				break
			case 2:
				if cValue < len(c40Shift2SetChars) {
					c40char := c40Shift2SetChars[cValue]
					if upperShift {
						result = append(result, c40char+128)
						upperShift = false
					} else {
						result = append(result, c40char)
					}
				} else {
					switch cValue {
					case 27:
						fnc1positions.add(len(result))
						result = append(result, 29)
						break
					case 30:
						upperShift = true
						break
					default:
						return result, model.NewFormatException("cValue = %v", cValue)
					}
				}
				shift = 0
				break
			case 3:
				if cValue > 31 {
					return result, model.NewFormatException("cValue = %v", cValue)
				}
				if upperShift {
					result = append(result, byte(cValue+224))
					upperShift = false
				} else {
					result = append(result, byte(cValue+96))
				}
				shift = 0
				break
			default:
				return result, model.NewFormatException("cValue = %v", cValue)
			}
		}
	}
	return result, nil
}

func decodeTextSegment(bits *codec.BitSource, result []byte, fnc1positions intSet) ([]byte, error) {

	upperShift := false

	cValues := make([]int, 3)
	shift := 0
	for bits.Available() > 0 {

		if bits.Available() == 8 {
			return result, nil
		}
		firstByte, _ := bits.ReadBits(8)
		if firstByte == 254 {
			return result, nil
		}

		secondByte, _ := bits.ReadBits(8)
		parseTwoBytes(firstByte, secondByte, cValues)

		for i := 0; i < 3; i++ {
			cValue := cValues[i]
			switch shift {
			case 0:
				if cValue < 3 {
					shift = cValue + 1
				} else if cValue < len(textBasicSetChars) {
					textChar := textBasicSetChars[cValue]
					if upperShift {
						result = append(result, textChar+128)
						upperShift = false
					} else {
						result = append(result, textChar)
					}
				} else {
					return result, model.NewFormatException("cValue = %v", cValue)
				}
				break
			case 1:
				if upperShift {
					result = append(result, byte(cValue+128))
					upperShift = false
				} else {
					result = append(result, byte(cValue))
				}
				shift = 0
				break
			case 2:

				if cValue < len(textShift2SetChars) {
					textChar := textShift2SetChars[cValue]
					if upperShift {
						result = append(result, textChar+128)
						upperShift = false
					} else {
						result = append(result, textChar)
					}
				} else {
					switch cValue {
					case 27:
						fnc1positions.add(len(result))
						result = append(result, 29)
						break
					case 30:
						upperShift = true
						break
					default:
						return result, model.NewFormatException("cValue = %v", cValue)
					}
				}
				shift = 0
				break
			case 3:
				if cValue < len(textShift3SetChars) {
					textChar := textShift3SetChars[cValue]
					if upperShift {
						result = append(result, textChar+128)
						upperShift = false
					} else {
						result = append(result, textChar)
					}
					shift = 0
				} else {
					return result, model.NewFormatException("cValue = %v", cValue)
				}
				break
			default:
				return result, model.NewFormatException("shift = %v", shift)
			}
		}
	}
	return result, nil
}

func decodeAnsiX12Segment(bits *codec.BitSource, result []byte) ([]byte, error) {

	cValues := make([]int, 3)
	for bits.Available() > 0 {

		if bits.Available() == 8 {
			return result, nil
		}
		firstByte, _ := bits.ReadBits(8)
		if firstByte == 254 {
			return result, nil
		}

		secondByte, _ := bits.ReadBits(8)
		parseTwoBytes(firstByte, secondByte, cValues)

		for i := 0; i < 3; i++ {
			cValue := cValues[i]
			switch cValue {
			case 0:
				result = append(result, '\r')
				break
			case 1:
				result = append(result, '*')
				break
			case 2:
				result = append(result, '>')
				break
			case 3:
				result = append(result, ' ')
				break
			default:
				if cValue < 14 {
					result = append(result, byte(cValue+44))
				} else if cValue < 40 {
					result = append(result, byte(cValue+51))
				} else {
					return result, model.NewFormatException("cValue = %v", cValue)
				}
				break
			}
		}
	}
	return result, nil
}

func parseTwoBytes(firstByte, secondByte int, result []int) {
	fullBitValue := (firstByte << 8) + secondByte - 1
	temp := fullBitValue / 1600
	result[0] = temp
	fullBitValue -= temp * 1600
	temp = fullBitValue / 40
	result[1] = temp
	result[2] = fullBitValue - temp*40
}

func decodeEdifactSegment(bits *codec.BitSource, result []byte) []byte {
	for bits.Available() > 0 {

		if bits.Available() <= 16 {
			return result
		}

		for i := 0; i < 4; i++ {
			edifactValue, _ := bits.ReadBits(6)

			if edifactValue == 0x1F {

				bitsLeft := 8 - bits.GetBitOffset()
				if bitsLeft != 8 {
					bits.ReadBits(bitsLeft)
				}
				return result
			}

			if (edifactValue & 0x20) == 0 {
				edifactValue |= 0x40
			}
			result = append(result, byte(edifactValue))
		}
	}
	return result
}

func decodeBase256Segment(bits *codec.BitSource, result []byte, byteSegments [][]byte) ([]byte, [][]byte, error) {

	codewordPosition := 1 + bits.GetByteOffset()
	b, _ := bits.ReadBits(8)
	d1 := unrandomize255State(b, codewordPosition)
	codewordPosition++
	var count int
	if d1 == 0 {
		count = bits.Available() / 8
	} else if d1 < 250 {
		count = d1
	} else {
		b, _ := bits.ReadBits(8)
		count = 250*(d1-249) + unrandomize255State(b, codewordPosition)
		codewordPosition++
	}

	if count < 0 {
		return result, byteSegments, model.NewFormatException("count = %v", count)
	}
	bytes := make([]byte, count)
	for i := 0; i < count; i++ {

		if bits.Available() < 8 {
			return result, byteSegments, model.NewFormatException("bits.Available = %v", bits.Available())
		}
		b, _ := bits.ReadBits(8)
		bytes[i] = byte(unrandomize255State(b, codewordPosition))
		codewordPosition++
	}
	byteSegments = append(byteSegments, bytes)
	result = append(result, bytes...)

	return result, byteSegments, nil
}

func unrandomize255State(randomizedBase256Codeword, base256CodewordPosition int) int {
	pseudoRandomNumber := ((149 * base256CodewordPosition) % 255) + 1
	tempVariable := randomizedBase256Codeword - pseudoRandomNumber
	if tempVariable >= 0 {
		return tempVariable
	}
	return tempVariable + 256
}

func (m Mode) String() string {
	switch m {
	case ModePDAEncode:
		return "PAD_ENCODE"
	case ModeASCIIEncode:
		return "ASCII_ENCODE"
	case ModeC40Encode:
		return "C40_ENCODE"
	case ModeTextEncode:
		return "TEXT_ENCODE"
	case ModeANSIX12Encode:
		return "ANSIX12_ENCODE"
	case ModeEDIFACTEncode:
		return "EDIFACT_ENCODE"
	case ModeBase256Encode:
		return "BASE256_ENCODE"
	case ModeECIEncode:
		return "ECI_ENCODE"
	}
	return ""
}

type Decoder struct {
	rsDecoder *codec.ReedSolomonDecoder
}

func NewDecoder() *Decoder {
	return &Decoder{
		rsDecoder: codec.NewReedSolomonDecoder(codec.GFDataMatrixField256),
	}
}

func (d *Decoder) DecodeBoolMap(image [][]bool) (*codec.DecoderResult, error) {
	bits, e := model.ParseBoolMapToBitMatrix(image)
	if e != nil {
		return nil, model.WrapReaderException(e)
	}
	return d.Decode(bits)
}

func (d *Decoder) Decode(bits *model.BitMatrix) (*codec.DecoderResult, error) {

	parser, e := NewBitMatrixParser(bits)
	if e != nil {
		return nil, e
	}
	version := parser.GetVersion()

	codewords, e := parser.readCodewords()
	if e != nil {
		return nil, e
	}

	dataBlocks, e := getDataBlocks(codewords, version)
	if e != nil {
		return nil, e
	}

	totalBytes := 0
	for _, db := range dataBlocks {
		totalBytes += db.getNumDataCodewords()
	}
	resultBytes := make([]byte, totalBytes)

	dataBlocksCount := len(dataBlocks)

	for j := 0; j < dataBlocksCount; j++ {
		dataBlock := dataBlocks[j]
		codewordBytes := dataBlock.getCodewords()
		numDataCodewords := dataBlock.getNumDataCodewords()
		e := d.correctErrors(codewordBytes, numDataCodewords)
		if e != nil {
			return nil, e
		}
		for i := 0; i < numDataCodewords; i++ {

			resultBytes[i*dataBlocksCount+j] = codewordBytes[i]
		}
	}

	return decodeBitStream(resultBytes)
}

func (d *Decoder) correctErrors(codewordBytes []byte, numDataCodewords int) error {
	numCodewords := len(codewordBytes)

	codewordsInts := make([]int, numCodewords)
	for i := 0; i < numCodewords; i++ {
		codewordsInts[i] = int(codewordBytes[i]) & 0xFF
	}
	e := d.rsDecoder.Decode(codewordsInts, len(codewordBytes)-numDataCodewords)
	if e != nil {
		return model.WrapChecksumException(e)
	}

	for i := 0; i < numDataCodewords; i++ {
		codewordBytes[i] = byte(codewordsInts[i])
	}
	return nil
}

type Version struct {
	versionNumber         int
	symbolSizeRows        int
	symbolSizeColumns     int
	dataRegionSizeRows    int
	dataRegionSizeColumns int
	ecBlocks              *ECBlocks
	totalCodewords        int
}

func NewVersion(
	versionNumber, symbolSizeRows, symbolSizeColumns,
	dataRegionSizeRows, dataRegionSizeColumns int, ecBlocks *ECBlocks) *Version {

	this := &Version{}
	this.versionNumber = versionNumber
	this.symbolSizeRows = symbolSizeRows
	this.symbolSizeColumns = symbolSizeColumns
	this.dataRegionSizeRows = dataRegionSizeRows
	this.dataRegionSizeColumns = dataRegionSizeColumns
	this.ecBlocks = ecBlocks

	total := 0
	ecCodewords := ecBlocks.getECCodewords()
	ecbArray := ecBlocks.getECBlocks()
	for _, ecBlock := range ecbArray {
		total += ecBlock.getCount() * (ecBlock.getDataCodewords() + ecCodewords)
	}
	this.totalCodewords = total

	return this
}

func (v *Version) getVersionNumber() int {
	return v.versionNumber
}

func (v *Version) getSymbolSizeRows() int {
	return v.symbolSizeRows
}

func (v *Version) getSymbolSizeColumns() int {
	return v.symbolSizeColumns
}

func (v *Version) getDataRegionSizeRows() int {
	return v.dataRegionSizeRows
}

func (v *Version) getDataRegionSizeColumns() int {
	return v.dataRegionSizeColumns
}

func (v *Version) getTotalCodewords() int {
	return v.totalCodewords
}

func (v *Version) getECBlocks() *ECBlocks {
	return v.ecBlocks
}

func getVersionForDimensions(numRows, numColumns int) (*Version, error) {
	if (numRows&0x01) != 0 || (numColumns&0x01) != 0 {
		return nil, model.NewFormatException("numRows=%v, numCols=%v", numRows, numColumns)
	}

	for _, version := range versions {
		if version.symbolSizeRows == numRows && version.symbolSizeColumns == numColumns {
			return version, nil
		}
	}

	return nil, model.NewFormatException("numRows=%v, numCols=%v", numRows, numColumns)
}

type ECBlocks struct {
	ecCodewords int
	ecBlocks    []ECB
}

func (ecbs *ECBlocks) getECCodewords() int {
	return ecbs.ecCodewords
}

func (ecbs *ECBlocks) getECBlocks() []ECB {
	return ecbs.ecBlocks
}

type ECB struct {
	count         int
	dataCodewords int
}

func (ecb *ECB) getCount() int {
	return ecb.count
}

func (ecb *ECB) getDataCodewords() int {
	return ecb.dataCodewords
}

func (v *Version) String() string {
	return strconv.Itoa(v.versionNumber)
}

var versions = []*Version{
	NewVersion(1, 10, 10, 8, 8,
		&ECBlocks{5, []ECB{{1, 3}}}),
	NewVersion(2, 12, 12, 10, 10,
		&ECBlocks{7, []ECB{{1, 5}}}),
	NewVersion(3, 14, 14, 12, 12,
		&ECBlocks{10, []ECB{{1, 8}}}),
	NewVersion(4, 16, 16, 14, 14,
		&ECBlocks{12, []ECB{{1, 12}}}),
	NewVersion(5, 18, 18, 16, 16,
		&ECBlocks{14, []ECB{{1, 18}}}),
	NewVersion(6, 20, 20, 18, 18,
		&ECBlocks{18, []ECB{{1, 22}}}),
	NewVersion(7, 22, 22, 20, 20,
		&ECBlocks{20, []ECB{{1, 30}}}),
	NewVersion(8, 24, 24, 22, 22,
		&ECBlocks{24, []ECB{{1, 36}}}),
	NewVersion(9, 26, 26, 24, 24,
		&ECBlocks{28, []ECB{{1, 44}}}),
	NewVersion(10, 32, 32, 14, 14,
		&ECBlocks{36, []ECB{{1, 62}}}),
	NewVersion(11, 36, 36, 16, 16,
		&ECBlocks{42, []ECB{{1, 86}}}),
	NewVersion(12, 40, 40, 18, 18,
		&ECBlocks{48, []ECB{{1, 114}}}),
	NewVersion(13, 44, 44, 20, 20,
		&ECBlocks{56, []ECB{{1, 144}}}),
	NewVersion(14, 48, 48, 22, 22,
		&ECBlocks{68, []ECB{{1, 174}}}),
	NewVersion(15, 52, 52, 24, 24,
		&ECBlocks{42, []ECB{{2, 102}}}),
	NewVersion(16, 64, 64, 14, 14,
		&ECBlocks{56, []ECB{{2, 140}}}),
	NewVersion(17, 72, 72, 16, 16,
		&ECBlocks{36, []ECB{{4, 92}}}),
	NewVersion(18, 80, 80, 18, 18,
		&ECBlocks{48, []ECB{{4, 114}}}),
	NewVersion(19, 88, 88, 20, 20,
		&ECBlocks{56, []ECB{{4, 144}}}),
	NewVersion(20, 96, 96, 22, 22,
		&ECBlocks{68, []ECB{{4, 174}}}),
	NewVersion(21, 104, 104, 24, 24,
		&ECBlocks{56, []ECB{{6, 136}}}),
	NewVersion(22, 120, 120, 18, 18,
		&ECBlocks{68, []ECB{{6, 175}}}),
	NewVersion(23, 132, 132, 20, 20,
		&ECBlocks{62, []ECB{{8, 163}}}),
	NewVersion(24, 144, 144, 22, 22,
		&ECBlocks{62, []ECB{{8, 156}, {2, 155}}}),
	NewVersion(25, 8, 18, 6, 16,
		&ECBlocks{7, []ECB{{1, 5}}}),
	NewVersion(26, 8, 32, 6, 14,
		&ECBlocks{11, []ECB{{1, 10}}}),
	NewVersion(27, 12, 26, 10, 24,
		&ECBlocks{14, []ECB{{1, 16}}}),
	NewVersion(28, 12, 36, 10, 16,
		&ECBlocks{18, []ECB{{1, 22}}}),
	NewVersion(29, 16, 36, 14, 16,
		&ECBlocks{24, []ECB{{1, 32}}}),
	NewVersion(30, 16, 48, 14, 22,
		&ECBlocks{28, []ECB{{1, 49}}}),

	NewVersion(31, 8, 48, 6, 22,
		&ECBlocks{15, []ECB{{1, 18}}}),
	NewVersion(32, 8, 64, 6, 14,
		&ECBlocks{18, []ECB{{1, 24}}}),
	NewVersion(33, 8, 80, 6, 18,
		&ECBlocks{22, []ECB{{1, 32}}}),
	NewVersion(34, 8, 96, 6, 22,
		&ECBlocks{28, []ECB{{1, 38}}}),
	NewVersion(35, 8, 120, 6, 18,
		&ECBlocks{32, []ECB{{1, 49}}}),
	NewVersion(36, 8, 144, 6, 22,
		&ECBlocks{36, []ECB{{1, 63}}}),
	NewVersion(37, 12, 64, 10, 14,
		&ECBlocks{27, []ECB{{1, 43}}}),
	NewVersion(38, 12, 88, 10, 20,
		&ECBlocks{36, []ECB{{1, 64}}}),
	NewVersion(39, 16, 64, 14, 14,
		&ECBlocks{36, []ECB{{1, 62}}}),
	NewVersion(40, 20, 36, 18, 16,
		&ECBlocks{28, []ECB{{1, 44}}}),
	NewVersion(41, 20, 44, 18, 20,
		&ECBlocks{34, []ECB{{1, 56}}}),
	NewVersion(42, 20, 64, 18, 14,
		&ECBlocks{42, []ECB{{1, 84}}}),
	NewVersion(43, 22, 48, 20, 22,
		&ECBlocks{38, []ECB{{1, 72}}}),
	NewVersion(44, 24, 48, 22, 22,
		&ECBlocks{41, []ECB{{1, 80}}}),
	NewVersion(45, 24, 64, 22, 14,
		&ECBlocks{46, []ECB{{1, 108}}}),
	NewVersion(46, 26, 40, 24, 18,
		&ECBlocks{38, []ECB{{1, 70}}}),
	NewVersion(47, 26, 48, 24, 22,
		&ECBlocks{42, []ECB{{1, 90}}}),
	NewVersion(48, 26, 64, 24, 14,
		&ECBlocks{50, []ECB{{1, 118}}}),
}

type EncoderContext struct {
	msg         []byte
	shape       SymbolShapeHint
	minSize     *model.Dimension
	maxSize     *model.Dimension
	codewords   []byte
	pos         int
	newEncoding int
	symbolInfo  *SymbolInfo
	skipAtEnd   int
}

func NewEncoderContext(msg string) (*EncoderContext, error) {

	msgBinary, e := charmap.ISO8859_1.NewEncoder().Bytes([]byte(msg))
	if e != nil {
		return nil, model.NewWriterException(
			"Message contains characters outside ISO-8859-1 encoding. %v", e)
	}
	sb := make([]byte, 0, len(msgBinary))
	for i, c := 0, len(msgBinary); i < c; i++ {
		ch := msgBinary[i] & 0xff
		sb = append(sb, ch)
	}
	return &EncoderContext{
		msg:         sb,
		shape:       ShapeForceNone,
		codewords:   make([]byte, 0, len(sb)),
		newEncoding: -1,
	}, nil
}

func (this *EncoderContext) SetSymbolShape(shape SymbolShapeHint) {
	this.shape = shape
}

func (this *EncoderContext) SetSizeConstraints(minSize, maxSize *model.Dimension) {
	this.minSize = minSize
	this.maxSize = maxSize
}

func (this *EncoderContext) GetMessage() []byte {
	return this.msg
}

func (this *EncoderContext) SetSkipAtEnd(count int) {
	this.skipAtEnd = count
}

func (this *EncoderContext) GetCurrentChar() byte {
	return this.msg[this.pos]
}

func (this *EncoderContext) GetCurrent() byte {
	return this.msg[this.pos]
}

func (this *EncoderContext) GetCodewords() []byte {
	return this.codewords
}

func (this *EncoderContext) WriteCodewords(codewords []byte) {
	this.codewords = append(this.codewords, codewords...)
}

func (this *EncoderContext) WriteCodeword(codeword byte) {
	this.codewords = append(this.codewords, codeword)
}

func (this *EncoderContext) GetCodewordCount() int {
	return len(this.codewords)
}

func (this *EncoderContext) GetNewEncoding() int {
	return this.newEncoding
}

func (this *EncoderContext) SignalEncoderChange(encoding int) {
	this.newEncoding = encoding
}

func (this *EncoderContext) ResetEncoderSignal() {
	this.newEncoding = -1
}

func (this *EncoderContext) HasMoreCharacters() bool {
	return this.pos < this.getTotalMessageCharCount()
}

func (this *EncoderContext) getTotalMessageCharCount() int {
	return len(this.msg) - this.skipAtEnd
}

func (this *EncoderContext) GetRemainingCharacters() int {
	return this.getTotalMessageCharCount() - this.pos
}

func (this *EncoderContext) GetSymbolInfo() *SymbolInfo {
	return this.symbolInfo
}

func (this *EncoderContext) UpdateSymbolInfo() error {
	return this.UpdateSymbolInfoByLength(this.GetCodewordCount())
}

func (this *EncoderContext) UpdateSymbolInfoByLength(len int) error {
	var e error
	if this.symbolInfo == nil || len > this.symbolInfo.GetDataCapacity() {
		this.symbolInfo, e = LookupSymbolInfo(len, this.shape, this.minSize, this.maxSize, true)
	}
	return e
}

func (this *EncoderContext) ResetSymbolInfo() {
	this.symbolInfo = nil
}

func randomize253State(codewordPosition int) byte {
	pseudoRandom := ((149 * codewordPosition) % 253) + 1
	tempVariable := pad + pseudoRandom
	if tempVariable <= 254 {
		return byte(tempVariable)
	}
	return byte(tempVariable - 254)
}

func EncodeHighLevel(msg string, shape SymbolShapeHint, minSize, maxSize *model.Dimension) ([]byte, error) {

	encoders := []Encoder{
		NewASCIIEncoder(), NewC40Encoder(), NewTextEncoder(),
		NewX12Encoder(), NewEdifactEncoder(), NewBase256Encoder(),
	}

	context, e := NewEncoderContext(msg)
	if e != nil {
		return nil, e
	}
	context.SetSymbolShape(shape)
	context.SetSizeConstraints(minSize, maxSize)

	if strings.HasPrefix(msg, macro05Header) &&
		strings.HasSuffix(msg, macroTrailer) {
		context.WriteCodeword(macro05)
		context.SetSkipAtEnd(2)
		context.pos += len(macro05Header)
	} else if strings.HasPrefix(msg, macro06Header) &&
		strings.HasSuffix(msg, macroTrailer) {
		context.WriteCodeword(macro06)
		context.SetSkipAtEnd(2)
		context.pos += len(macro06Header)
	}

	encodingMode := asciiEncodation
	for context.HasMoreCharacters() {
		if e := encoders[encodingMode].encode(context); e != nil {
			return nil, e
		}
		if context.GetNewEncoding() >= 0 {
			encodingMode = context.GetNewEncoding()
			context.ResetEncoderSignal()
		}
	}
	length := context.GetCodewordCount()
	e = context.UpdateSymbolInfo()
	if e != nil {
		return nil, model.WrapWriterException(e)
	}

	capacity := context.GetSymbolInfo().GetDataCapacity()
	if length < capacity &&
		encodingMode != asciiEncodation &&
		encodingMode != base256Encodation &&
		encodingMode != edifactEncodation {
		context.WriteCodeword(0xfe)
	}

	codewords := context.GetCodewords()
	if len(codewords) < capacity {
		codewords = append(codewords, pad)
	}
	for len(codewords) < capacity {
		codewords = append(codewords, randomize253State(len(codewords)+1))
	}
	context.codewords = codewords

	return context.GetCodewords(), nil
}

func lookAheadTest(msg []byte, startpos, currentMode int) int {
	if startpos >= len(msg) {
		return currentMode
	}
	var charCounts []float64

	if currentMode == asciiEncodation {
		charCounts = []float64{0, 1, 1, 1, 1, 1.25}
	} else {
		charCounts = []float64{1, 2, 2, 2, 2, 2.25}
		charCounts[currentMode] = 0
	}

	charsProcessed := 0
	for {

		if (startpos + charsProcessed) == len(msg) {
			min := math.MaxInt32
			mins := make([]byte, 6)
			intCharCounts := make([]int, 6)
			min = findMinimums(charCounts, intCharCounts, min, mins)
			minCount := getMinimumCount(mins)

			if intCharCounts[asciiEncodation] == min {
				return asciiEncodation
			}
			if minCount == 1 && mins[base256Encodation] > 0 {
				return base256Encodation
			}
			if minCount == 1 && mins[edifactEncodation] > 0 {
				return edifactEncodation
			}
			if minCount == 1 && mins[textEncodation] > 0 {
				return textEncodation
			}
			if minCount == 1 && mins[x12Encodation] > 0 {
				return x12Encodation
			}
			return c40Encodation
		}

		c := msg[startpos+charsProcessed]
		charsProcessed++

		if isDigit(c) {
			charCounts[asciiEncodation] += 0.5
		} else if isExtendedASCII(c) {
			charCounts[asciiEncodation] =
				math.Ceil(charCounts[asciiEncodation])
			charCounts[asciiEncodation] += 2.0
		} else {
			charCounts[asciiEncodation] =
				math.Ceil(charCounts[asciiEncodation])
			charCounts[asciiEncodation]++
		}

		if isNativeC40(c) {
			charCounts[c40Encodation] += 2.0 / 3.0
		} else if isExtendedASCII(c) {
			charCounts[c40Encodation] += 8.0 / 3.0
		} else {
			charCounts[c40Encodation] += 4.0 / 3.0
		}

		if isNativeText(c) {
			charCounts[textEncodation] += 2.0 / 3.0
		} else if isExtendedASCII(c) {
			charCounts[textEncodation] += 8.0 / 3.0
		} else {
			charCounts[textEncodation] += 4.0 / 3.0
		}

		if isNativeX12(c) {
			charCounts[x12Encodation] += 2.0 / 3.0
		} else if isExtendedASCII(c) {
			charCounts[x12Encodation] += 13.0 / 3.0
		} else {
			charCounts[x12Encodation] += 10.0 / 3.0
		}

		if isNativeEDIFACT(c) {
			charCounts[edifactEncodation] += 3.0 / 4.0
		} else if isExtendedASCII(c) {
			charCounts[edifactEncodation] += 17.0 / 4.0
		} else {
			charCounts[edifactEncodation] += 13.0 / 4.0
		}

		if isSpecialB256(c) {
			charCounts[base256Encodation] += 4.0
		} else {
			charCounts[base256Encodation]++
		}

		if charsProcessed >= 4 {
			intCharCounts := make([]int, 6)
			mins := make([]byte, 6)
			findMinimums(charCounts, intCharCounts, math.MaxInt32, mins)
			minCount := getMinimumCount(mins)

			if intCharCounts[asciiEncodation] < intCharCounts[base256Encodation] &&
				intCharCounts[asciiEncodation] < intCharCounts[c40Encodation] &&
				intCharCounts[asciiEncodation] < intCharCounts[textEncodation] &&
				intCharCounts[asciiEncodation] < intCharCounts[x12Encodation] &&
				intCharCounts[asciiEncodation] < intCharCounts[edifactEncodation] {
				return asciiEncodation
			}
			if intCharCounts[base256Encodation] < intCharCounts[asciiEncodation] ||
				(mins[c40Encodation]+mins[textEncodation]+mins[x12Encodation]+mins[edifactEncodation]) == 0 {
				return base256Encodation
			}
			if minCount == 1 && mins[edifactEncodation] > 0 {
				return edifactEncodation
			}
			if minCount == 1 && mins[textEncodation] > 0 {
				return textEncodation
			}
			if minCount == 1 && mins[x12Encodation] > 0 {
				return x12Encodation
			}
			if intCharCounts[c40Encodation]+1 < intCharCounts[asciiEncodation] &&
				intCharCounts[c40Encodation]+1 < intCharCounts[base256Encodation] &&
				intCharCounts[c40Encodation]+1 < intCharCounts[edifactEncodation] &&
				intCharCounts[c40Encodation]+1 < intCharCounts[textEncodation] {
				if intCharCounts[c40Encodation] < intCharCounts[x12Encodation] {
					return c40Encodation
				}
				if intCharCounts[c40Encodation] == intCharCounts[x12Encodation] {
					p := startpos + charsProcessed + 1
					for p < len(msg) {
						tc := msg[p]
						if isX12TermSep(tc) {
							return x12Encodation
						}
						if !isNativeX12(tc) {
							break
						}
						p++
					}
					return c40Encodation
				}
			}
		}
	}
}

func findMinimums(charCounts []float64, intCharCounts []int, min int, mins []byte) int {
	for i := range mins {
		mins[i] = 0
	}
	for i := 0; i < 6; i++ {
		intCharCounts[i] = int(math.Ceil(charCounts[i]))
		current := intCharCounts[i]
		if min > current {
			min = current
			for j := range mins {
				mins[j] = 0
			}
		}
		if min == current {
			mins[i]++
		}
	}
	return min
}

func getMinimumCount(mins []byte) int {
	minCount := 0
	for i := 0; i < 6; i++ {
		minCount += int(mins[i])
	}
	return minCount
}

func isDigit(ch byte) bool {
	return ch >= '0' && ch <= '9'
}

func isExtendedASCII(ch byte) bool {
	return ch >= 128 && ch <= 255
}

func isNativeC40(ch byte) bool {
	return (ch == ' ') || (ch >= '0' && ch <= '9') || (ch >= 'A' && ch <= 'Z')
}

func isNativeText(ch byte) bool {
	return (ch == ' ') || (ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'z')
}

func isNativeX12(ch byte) bool {
	return isX12TermSep(ch) || (ch == ' ') || (ch >= '0' && ch <= '9') || (ch >= 'A' && ch <= 'Z')
}

func isX12TermSep(ch byte) bool {
	return (ch == '\r') ||
		(ch == '*') ||
		(ch == '>')
}

func isNativeEDIFACT(ch byte) bool {
	return ch >= ' ' && ch <= '^'
}

func isSpecialB256(ch byte) bool {
	return false
}

func determineConsecutiveDigitCount(msg []byte, startpos int) int {
	len := len(msg)
	idx := startpos
	for idx < len && isDigit(msg[idx]) {
		idx++
	}
	return idx - startpos
}

var (
	factorSets = []int{
		5, 7, 10, 11, 12, 14, 18, 20, 24, 28, 36, 42, 48, 56, 62, 68,
	}

	factors = [][]int{
		{228, 48, 15, 111, 62},
		{23, 68, 144, 134, 240, 92, 254},
		{28, 24, 185, 166, 223, 248, 116, 255, 110, 61},
		{175, 138, 205, 12, 194, 168, 39, 245, 60, 97, 120},
		{41, 153, 158, 91, 61, 42, 142, 213, 97, 178, 100, 242},
		{156, 97, 192, 252, 95, 9, 157, 119, 138, 45, 18, 186, 83, 185},
		{83, 195, 100, 39, 188, 75, 66, 61, 241, 213, 109, 129, 94, 254, 225, 48, 90, 188},
		{15, 195, 244, 9, 233, 71, 168, 2, 188, 160, 153, 145, 253, 79, 108, 82, 27, 174, 186, 172},
		{52, 190, 88, 205, 109, 39, 176, 21, 155, 197, 251, 223, 155, 21, 5, 172,
			254, 124, 12, 181, 184, 96, 50, 193},
		{211, 231, 43, 97, 71, 96, 103, 174, 37, 151, 170, 53, 75, 34, 249, 121,
			17, 138, 110, 213, 141, 136, 120, 151, 233, 168, 93, 255},
		{245, 127, 242, 218, 130, 250, 162, 181, 102, 120, 84, 179, 220, 251, 80, 182,
			229, 18, 2, 4, 68, 33, 101, 137, 95, 119, 115, 44, 175, 184, 59, 25,
			225, 98, 81, 112},
		{77, 193, 137, 31, 19, 38, 22, 153, 247, 105, 122, 2, 245, 133, 242, 8,
			175, 95, 100, 9, 167, 105, 214, 111, 57, 121, 21, 1, 253, 57, 54, 101,
			248, 202, 69, 50, 150, 177, 226, 5, 9, 5},
		{245, 132, 172, 223, 96, 32, 117, 22, 238, 133, 238, 231, 205, 188, 237, 87,
			191, 106, 16, 147, 118, 23, 37, 90, 170, 205, 131, 88, 120, 100, 66, 138,
			186, 240, 82, 44, 176, 87, 187, 147, 160, 175, 69, 213, 92, 253, 225, 19},
		{175, 9, 223, 238, 12, 17, 220, 208, 100, 29, 175, 170, 230, 192, 215, 235,
			150, 159, 36, 223, 38, 200, 132, 54, 228, 146, 218, 234, 117, 203, 29, 232,
			144, 238, 22, 150, 201, 117, 62, 207, 164, 13, 137, 245, 127, 67, 247, 28,
			155, 43, 203, 107, 233, 53, 143, 46},
		{242, 93, 169, 50, 144, 210, 39, 118, 202, 188, 201, 189, 143, 108, 196, 37,
			185, 112, 134, 230, 245, 63, 197, 190, 250, 106, 185, 221, 175, 64, 114, 71,
			161, 44, 147, 6, 27, 218, 51, 63, 87, 10, 40, 130, 188, 17, 163, 31,
			176, 170, 4, 107, 232, 7, 94, 166, 224, 124, 86, 47, 11, 204},
		{220, 228, 173, 89, 251, 149, 159, 56, 89, 33, 147, 244, 154, 36, 73, 127,
			213, 136, 248, 180, 234, 197, 158, 177, 68, 122, 93, 213, 15, 160, 227, 236,
			66, 139, 153, 185, 202, 167, 179, 25, 220, 232, 96, 210, 231, 136, 223, 239,
			181, 241, 59, 52, 172, 25, 49, 232, 211, 189, 64, 54, 108, 153, 132, 63,
			96, 103, 82, 186},
	}

	moduloValue = 0x12d

	log  []int
	alog []int
)

func init() {

	log = make([]int, 256)
	alog = make([]int, 255)

	p := 1
	for i := 0; i < 255; i++ {
		alog[i] = p
		log[p] = i
		p *= 2
		if p >= 256 {
			p ^= moduloValue
		}
	}
}

func EncodeECC200(codewords []byte, symbolInfo *SymbolInfo) ([]byte, error) {
	if len(codewords) != symbolInfo.GetDataCapacity() {
		return nil, model.NewWriterException(
			"IllegalArgumentException: The number of codewords does not match the selected symbol")
	}
	sb := make([]byte, 0, symbolInfo.GetDataCapacity()+symbolInfo.GetErrorCodewords())
	sb = append(sb, codewords...)
	blockCount := symbolInfo.GetInterleavedBlockCount()
	if blockCount == 1 {
		ecc, e := createECCBlock(codewords, symbolInfo.GetErrorCodewords())
		if e != nil {
			return sb, e
		}
		sb = append(sb, ecc...)
	} else {
		sb = sb[:cap(sb)]
		dataSizes := make([]int, blockCount)
		errorSizes := make([]int, blockCount)
		for i := 0; i < blockCount; i++ {
			dataSizes[i] = symbolInfo.GetDataLengthForInterleavedBlock(i + 1)
			errorSizes[i] = symbolInfo.GetErrorLengthForInterleavedBlock(i + 1)
		}
		for block := 0; block < blockCount; block++ {
			temp := make([]byte, 0, dataSizes[block])
			for d := block; d < symbolInfo.GetDataCapacity(); d += blockCount {
				temp = append(temp, codewords[d])
			}
			ecc, err := createECCBlock(temp, errorSizes[block])
			if err != nil {
				return nil, err
			}
			slot := block
			if blockCount == 10 {
				slot = (block + 2) % blockCount
			}
			pos := 0
			for ; slot < errorSizes[block]*blockCount; slot += blockCount {
				sb[symbolInfo.GetDataCapacity()+slot] = ecc[pos]
				pos++
			}
		}
	}
	return sb, nil
}

func createECCBlock(codewords []byte, numECWords int) ([]byte, error) {
	table := -1
	for i := 0; i < len(factorSets); i++ {
		if factorSets[i] == numECWords {
			table = i
			break
		}
	}
	if table < 0 {
		return codewords, model.NewWriterException(
			"IllegalArgumentException: Illegal number of error correction codewords specified: %d",
			numECWords)
	}
	poly := factors[table]
	ecc := make([]int, numECWords)
	for i := 0; i < len(codewords); i++ {
		m := ecc[numECWords-1] ^ int(codewords[i])
		for k := numECWords - 1; k > 0; k-- {
			if m != 0 && poly[k] != 0 {
				ecc[k] = ecc[k-1] ^ alog[(log[m]+log[poly[k]])%255]
			} else {
				ecc[k] = ecc[k-1]
			}
		}
		if m != 0 && poly[0] != 0 {
			ecc[0] = alog[(log[m]+log[poly[0]])%255]
		} else {
			ecc[0] = 0
		}
	}
	eccReversed := make([]byte, numECWords)
	for i := 0; i < numECWords; i++ {
		eccReversed[i] = byte(ecc[numECWords-i-1])
	}
	return eccReversed, nil
}

var symbols = []*SymbolInfo{
	NewSymbolInfo(false, 3, 5, 8, 8, 1),
	NewSymbolInfo(false, 5, 7, 10, 10, 1),
	NewSymbolInfo(true, 5, 7, 16, 6, 1),
	NewSymbolInfo(false, 8, 10, 12, 12, 1),
	NewSymbolInfo(true, 10, 11, 14, 6, 2),
	NewSymbolInfo(false, 12, 12, 14, 14, 1),
	NewSymbolInfo(true, 16, 14, 24, 10, 1),

	NewSymbolInfo(false, 18, 14, 16, 16, 1),
	NewSymbolInfo(false, 22, 18, 18, 18, 1),
	NewSymbolInfo(true, 22, 18, 16, 10, 2),
	NewSymbolInfo(false, 30, 20, 20, 20, 1),
	NewSymbolInfo(true, 32, 24, 16, 14, 2),
	NewSymbolInfo(false, 36, 24, 22, 22, 1),
	NewSymbolInfo(false, 44, 28, 24, 24, 1),
	NewSymbolInfo(true, 49, 28, 22, 14, 2),

	NewSymbolInfo(false, 62, 36, 14, 14, 4),
	NewSymbolInfo(false, 86, 42, 16, 16, 4),
	NewSymbolInfo(false, 114, 48, 18, 18, 4),
	NewSymbolInfo(false, 144, 56, 20, 20, 4),
	NewSymbolInfo(false, 174, 68, 22, 22, 4),

	NewSymbolInfoRS(false, 204, 84, 24, 24, 4, 102, 42),
	NewSymbolInfoRS(false, 280, 112, 14, 14, 16, 140, 56),
	NewSymbolInfoRS(false, 368, 144, 16, 16, 16, 92, 36),
	NewSymbolInfoRS(false, 456, 192, 18, 18, 16, 114, 48),
	NewSymbolInfoRS(false, 576, 224, 20, 20, 16, 144, 56),
	NewSymbolInfoRS(false, 696, 272, 22, 22, 16, 174, 68),
	NewSymbolInfoRS(false, 816, 336, 24, 24, 16, 136, 56),
	NewSymbolInfoRS(false, 1050, 408, 18, 18, 36, 175, 68),
	NewSymbolInfoRS(false, 1304, 496, 20, 20, 36, 163, 62),
	NewSymbolInfo144(),
}

type SymbolInfo struct {
	rectangular    bool
	dataCapacity   int
	errorCodewords int
	matrixWidth    int
	matrixHeight   int
	dataRegions    int
	rsBlockData    int
	rsBlockError   int

	funcGetInterleavedBlockCount         func(*SymbolInfo) int
	funcGetDataLengthForInterleavedBlock func(*SymbolInfo, int) int
}

func NewSymbolInfo(rectangular bool, dataCapacity, errorCodewords,
	matrixWidth, matrixHeight, dataRegions int) *SymbolInfo {
	return NewSymbolInfoRS(rectangular, dataCapacity, errorCodewords,
		matrixWidth, matrixHeight, dataRegions, dataCapacity, errorCodewords)
}

func NewSymbolInfoRS(rectangular bool, dataCapacity, errorCodewords,
	matrixWidth, matrixHeight, dataRegions, rsBlockData, rsBlockError int) *SymbolInfo {
	return &SymbolInfo{
		rectangular:    rectangular,
		dataCapacity:   dataCapacity,
		errorCodewords: errorCodewords,
		matrixWidth:    matrixWidth,
		matrixHeight:   matrixHeight,
		dataRegions:    dataRegions,
		rsBlockData:    rsBlockData,
		rsBlockError:   rsBlockError,

		funcGetInterleavedBlockCount:         defaultGetInterleavedBlockCount,
		funcGetDataLengthForInterleavedBlock: defaultGetDataLengthForInterleavedBlock,
	}
}

func LookupSymbolInfo(dataCodewords int, shape SymbolShapeHint,
	minSize, maxSize *model.Dimension, fail bool) (*SymbolInfo, error) {

	for _, symbol := range symbols {
		if shape == ShapeForceSquare && symbol.rectangular {
			continue
		}
		if shape == ShapeForceRectangle && !symbol.rectangular {
			continue
		}
		if minSize != nil &&
			(symbol.GetSymbolWidth() < minSize.GetWidth() ||
				symbol.GetSymbolHeight() < minSize.GetHeight()) {
			continue
		}
		if maxSize != nil &&
			(symbol.GetSymbolWidth() > maxSize.GetWidth() ||
				symbol.GetSymbolHeight() > maxSize.GetHeight()) {
			continue
		}
		if dataCodewords <= symbol.dataCapacity {
			return symbol, nil
		}
	}
	if fail {
		return nil, model.NewWriterException("IllegalArgumentException: "+
			"Can't find a symbol arrangement that matches the message. Data codewords: %d",
			dataCodewords)
	}
	return nil, nil
}

func (this *SymbolInfo) getHorizontalDataRegions() int {
	switch this.dataRegions {
	case 1:
		return 1
	case 2, 4:
		return 2
	case 16:
		return 4
	case 36:
		return 6
	default:
		return 0
	}
}

func (this *SymbolInfo) getVerticalDataRegions() int {
	switch this.dataRegions {
	case 1, 2:
		return 1
	case 4:
		return 2
	case 16:
		return 4
	case 36:
		return 6
	default:
		return 0
	}
}

func (this *SymbolInfo) GetSymbolDataWidth() int {
	return this.getHorizontalDataRegions() * this.matrixWidth
}

func (this *SymbolInfo) GetSymbolDataHeight() int {
	return this.getVerticalDataRegions() * this.matrixHeight
}

func (this *SymbolInfo) GetSymbolWidth() int {
	return this.GetSymbolDataWidth() + (this.getHorizontalDataRegions() * 2)
}

func (this *SymbolInfo) GetSymbolHeight() int {
	return this.GetSymbolDataHeight() + (this.getVerticalDataRegions() * 2)
}

func (this *SymbolInfo) GetCodewordCount() int {
	return this.dataCapacity + this.errorCodewords
}

func (this *SymbolInfo) GetInterleavedBlockCount() int {
	return this.funcGetInterleavedBlockCount(this)
}

func defaultGetInterleavedBlockCount(this *SymbolInfo) int {
	return this.dataCapacity / this.rsBlockData
}

func (this *SymbolInfo) GetDataCapacity() int {
	return this.dataCapacity
}

func (this *SymbolInfo) GetErrorCodewords() int {
	return this.errorCodewords
}

func (this *SymbolInfo) GetMatrixWidth() int {
	return this.matrixWidth
}

func (this *SymbolInfo) GetMatrixHeight() int {
	return this.matrixHeight
}

func (this *SymbolInfo) GetDataLengthForInterleavedBlock(index int) int {
	return this.funcGetDataLengthForInterleavedBlock(this, index)
}

func defaultGetDataLengthForInterleavedBlock(this *SymbolInfo, index int) int {
	return this.rsBlockData
}

func (this *SymbolInfo) GetErrorLengthForInterleavedBlock(index int) int {
	return this.rsBlockError
}

func (this *SymbolInfo) String() string {
	shape := "Square"
	if this.rectangular {
		shape = "Rectangular"
	}
	return fmt.Sprintf(
		"%s Symbpl: data region %dx%d, symbol size %dx%d, symbol data size %dx%d, codewords %d+%d",
		shape, this.matrixWidth, this.matrixHeight,
		this.GetSymbolWidth(), this.GetSymbolHeight(),
		this.GetSymbolDataWidth(), this.GetSymbolDataHeight(),
		this.dataCapacity, this.errorCodewords)
}

type SymbolShapeHint int

func NewSymbolInfo144() *SymbolInfo {
	si := NewSymbolInfoRS(false, 1558, 620, 22, 22, 36, -1, 62)
	si.funcGetInterleavedBlockCount = symbolInfo144GetInterleavedBlockCount
	si.funcGetDataLengthForInterleavedBlock = symbolInfo144GetDataLengthForInterleavedBlock
	return si
}

func symbolInfo144GetInterleavedBlockCount(this *SymbolInfo) int {
	return 10
}

func symbolInfo144GetDataLengthForInterleavedBlock(this *SymbolInfo, index int) int {
	if index <= 8 {
		return 156
	}
	return 155
}

type ASCIIEncoder struct{}

func NewASCIIEncoder() Encoder {
	return ASCIIEncoder{}
}

func (this ASCIIEncoder) getEncodingMode() int {
	return asciiEncodation
}

func (this ASCIIEncoder) encode(context *EncoderContext) error {

	n := determineConsecutiveDigitCount(context.GetMessage(), context.pos)
	if n >= 2 {
		digits, _ := encodeASCIIDigits(
			context.GetMessage()[context.pos],
			context.GetMessage()[context.pos+1])
		context.WriteCodeword(digits)
		context.pos += 2
	} else {
		c := context.GetCurrentChar()
		newMode := lookAheadTest(context.GetMessage(), context.pos, this.getEncodingMode())
		if newMode != this.getEncodingMode() {
			switch newMode {
			case base256Encodation:
				context.WriteCodeword(latchToBase256)
				context.SignalEncoderChange(base256Encodation)
				return nil
			case c40Encodation:
				context.WriteCodeword(latchToC40)
				context.SignalEncoderChange(c40Encodation)
				return nil
			case x12Encodation:
				context.WriteCodeword(latchToANSIX12)
				context.SignalEncoderChange(x12Encodation)
				break
			case textEncodation:
				context.WriteCodeword(latchToText)
				context.SignalEncoderChange(textEncodation)
				break
			case edifactEncodation:
				context.WriteCodeword(latchToEDIFACT)
				context.SignalEncoderChange(edifactEncodation)
				break
			default:
				return model.NewWriterException("IllegalStateException: Illegal mode: %v", newMode)
			}
		} else if isExtendedASCII(c) {
			context.WriteCodeword(upperShift)
			context.WriteCodeword(byte(c - 128 + 1))
			context.pos++
		} else {
			context.WriteCodeword(byte(c + 1))
			context.pos++
		}
	}
	return nil
}

func encodeASCIIDigits(digit1, digit2 byte) (byte, error) {
	if isDigit(digit1) && isDigit(digit2) {
		num := (digit1-48)*10 + (digit2 - 48)
		return byte(num + 130), nil
	}
	return 0, model.NewWriterException("IllegalArgumentException: not digits: %c%c", digit1, digit2)
}

type Base256Encoder struct{}

func NewBase256Encoder() Encoder {
	return Base256Encoder{}
}

func (this Base256Encoder) getEncodingMode() int {
	return base256Encodation
}

func (this Base256Encoder) encode(context *EncoderContext) error {
	buffer := make([]byte, 0)
	buffer = append(buffer, 0)
	for context.HasMoreCharacters() {
		c := context.GetCurrentChar()
		buffer = append(buffer, c)

		context.pos++

		newMode := lookAheadTest(context.GetMessage(), context.pos, this.getEncodingMode())
		if newMode != this.getEncodingMode() {

			context.SignalEncoderChange(asciiEncodation)
			break
		}
	}
	dataCount := len(buffer) - 1
	if dataCount == 0 {
		return nil
	}
	lengthFieldSize := 1
	currentSize := context.GetCodewordCount() + dataCount + lengthFieldSize
	e := context.UpdateSymbolInfoByLength(currentSize)
	if e != nil {
		return model.WrapWriterException(e)
	}
	mustPad := (context.GetSymbolInfo().GetDataCapacity() - currentSize) > 0
	if context.HasMoreCharacters() || mustPad {
		if dataCount <= 249 {
			buffer[0] = byte(dataCount)
		} else if dataCount <= 1555 {
			buffer[0] = byte((dataCount / 250) + 249)
			buffer = append(buffer, 0)
			copy(buffer[2:], buffer[1:])
			buffer[1] = byte(dataCount % 250)
		} else {
			return model.NewWriterException(
				"IllegalStateException: Message length not in valid ranges: %v", dataCount)
		}
	}
	for i, c := 0, len(buffer); i < c; i++ {
		context.WriteCodeword(base256Randomize255State(
			buffer[i], context.GetCodewordCount()+1))
	}
	return nil
}

func base256Randomize255State(ch byte, codewordPosition int) byte {
	pseudoRandom := ((149 * codewordPosition) % 255) + 1
	tempVariable := int(ch) + pseudoRandom
	if tempVariable <= 255 {
		return byte(tempVariable)
	}
	return byte(tempVariable - 256)
}

type C40Encoder struct {
	encodingMode int
	encodeChar   func(byte, []byte) (int, []byte)
}

func NewC40Encoder() Encoder {
	return &C40Encoder{
		c40Encodation,
		c40EncodeChar,
	}
}

func (this *C40Encoder) getEncodingMode() int {
	return this.encodingMode
}

func (this *C40Encoder) encode(context *EncoderContext) error {

	buffer := make([]byte, 0)
	for context.HasMoreCharacters() {
		c := context.GetCurrentChar()
		context.pos++

		var lastCharSize int
		lastCharSize, buffer = this.encodeChar(c, buffer)

		unwritten := (len(buffer) / 3) * 2

		curCodewordCount := context.GetCodewordCount() + unwritten
		e := context.UpdateSymbolInfoByLength(curCodewordCount)
		if e != nil {
			return model.WrapWriterException(e)
		}
		available := context.GetSymbolInfo().GetDataCapacity() - curCodewordCount

		if !context.HasMoreCharacters() {

			removed := make([]byte, 0)
			if (len(buffer)%3) == 2 && available != 2 {
				lastCharSize, buffer, removed = this.backtrackOneCharacter(context, buffer, removed, lastCharSize)
			}
			for (len(buffer)%3) == 1 && (lastCharSize > 3 || available != 1) {
				lastCharSize, buffer, removed = this.backtrackOneCharacter(context, buffer, removed, lastCharSize)
			}
			break
		}

		count := len(buffer)
		if (count % 3) == 0 {
			newMode := lookAheadTest(context.GetMessage(), context.pos, this.getEncodingMode())
			if newMode != this.getEncodingMode() {

				context.SignalEncoderChange(asciiEncodation)
				break
			}
		}
	}

	return c40HandleEOD(context, buffer)
}

func (this *C40Encoder) backtrackOneCharacter(context *EncoderContext,
	buffer, removed []byte, lastCharSize int) (int, []byte, []byte) {

	count := len(buffer)
	buffer = buffer[:count-lastCharSize]
	context.pos--
	c := context.GetCurrentChar()
	lastCharSize, removed = this.encodeChar(c, removed)
	context.ResetSymbolInfo()
	return lastCharSize, buffer, removed
}

func c40WriteNextTriplet(context *EncoderContext, buffer []byte) []byte {
	context.WriteCodewords(c40EncodeToCodewords(buffer))
	return buffer[3:]
}

func c40HandleEOD(context *EncoderContext, buffer []byte) error {
	unwritten := (len(buffer) / 3) * 2
	rest := len(buffer) % 3

	curCodewordCount := context.GetCodewordCount() + unwritten
	e := context.UpdateSymbolInfoByLength(curCodewordCount)
	if e != nil {
		return model.WrapWriterException(e)
	}
	available := context.GetSymbolInfo().GetDataCapacity() - curCodewordCount

	if rest == 2 {
		buffer = append(buffer, 0)
		for len(buffer) >= 3 {
			buffer = c40WriteNextTriplet(context, buffer)
		}
		if context.HasMoreCharacters() {
			context.WriteCodeword(c40Unlatch)
		}
	} else if available == 1 && rest == 1 {
		for len(buffer) >= 3 {
			buffer = c40WriteNextTriplet(context, buffer)
		}
		if context.HasMoreCharacters() {
			context.WriteCodeword(c40Unlatch)
		}

		context.pos--
	} else if rest == 0 {
		for len(buffer) >= 3 {
			buffer = c40WriteNextTriplet(context, buffer)
		}
		if available > 0 || context.HasMoreCharacters() {
			context.WriteCodeword(c40Unlatch)
		}
	} else {
		return model.NewWriterException("IllegalStateException: Unexpected case. Please report!")
	}
	context.SignalEncoderChange(asciiEncodation)
	return nil
}

func c40EncodeChar(c byte, sb []byte) (int, []byte) {
	if c == ' ' {
		sb = append(sb, 3)
		return 1, sb
	}
	if c >= '0' && c <= '9' {
		sb = append(sb, c-48+4)
		return 1, sb
	}
	if c >= 'A' && c <= 'Z' {
		sb = append(sb, c-65+14)
		return 1, sb
	}
	if c < ' ' {
		sb = append(sb, 0)
		sb = append(sb, c)
		return 2, sb
	}
	if c <= '/' {
		sb = append(sb, '\x01')
		sb = append(sb, c-33)
		return 2, sb
	}
	if c <= '@' {
		sb = append(sb, 1)
		sb = append(sb, c-58+15)
		return 2, sb
	}
	if c <= '_' {
		sb = append(sb, 1)
		sb = append(sb, c-91+22)
		return 2, sb
	}
	if c <= 127 {
		sb = append(sb, 2)
		sb = append(sb, c-96)
		return 2, sb
	}
	sb = append(sb, []byte{1, 0x1e}...)
	len, sb := c40EncodeChar(c-128, sb)
	return len + 2, sb
}

func c40EncodeToCodewords(sb []byte) []byte {
	v := (1600 * int(sb[0])) + (40 * int(sb[1])) + int(sb[2]) + 1
	cw1 := byte(v / 256)
	cw2 := byte(v % 256)
	return []byte{cw1, cw2}
}

type EdifactEncoder struct{}

func NewEdifactEncoder() Encoder {
	return EdifactEncoder{}
}

func (this EdifactEncoder) getEncodingMode() int {
	return edifactEncodation
}

func (this EdifactEncoder) encode(context *EncoderContext) error {

	buffer := make([]byte, 0)
	for context.HasMoreCharacters() {
		c := context.GetCurrentChar()
		var e error
		buffer, e = edifactEncodeChar(c, buffer)
		if e != nil {
			return e
		}
		context.pos++

		count := len(buffer)
		if count >= 4 {
			codewords, _ := edifactEncodeToCodewords(buffer)
			context.WriteCodewords(codewords)
			buffer = buffer[4:]

			newMode := lookAheadTest(context.GetMessage(), context.pos, this.getEncodingMode())
			if newMode != this.getEncodingMode() {

				context.SignalEncoderChange(asciiEncodation)
				break
			}
		}
	}
	buffer = append(buffer, 31)
	return edifactHandleEOD(context, buffer)
}

func edifactHandleEOD(context *EncoderContext, buffer []byte) error {
	defer context.SignalEncoderChange(asciiEncodation)

	count := len(buffer)
	if count == 0 {
		return nil
	}
	if count == 1 {

		e := context.UpdateSymbolInfo()
		if e != nil {
			return model.WrapWriterException(e)
		}

		available := context.GetSymbolInfo().GetDataCapacity() - context.GetCodewordCount()
		remaining := context.GetRemainingCharacters()

		if remaining > available {
			e := context.UpdateSymbolInfoByLength(context.GetCodewordCount() + 1)
			if e != nil {
				return model.WrapWriterException(e)
			}
			available = context.GetSymbolInfo().GetDataCapacity() - context.GetCodewordCount()
		}
		if remaining <= available && available <= 2 {
			return nil
		}
	}

	if count > 4 {
		return model.NewWriterException("IllegalStateException: Count must not exceed 4, %v", count)
	}
	restChars := count - 1
	encoded, _ := edifactEncodeToCodewords(buffer)
	endOfSymbolReached := !context.HasMoreCharacters()
	restInAscii := endOfSymbolReached && restChars <= 2

	if restChars <= 2 {
		e := context.UpdateSymbolInfoByLength(context.GetCodewordCount() + restChars)
		if e != nil {
			return model.WrapWriterException(e)
		}
		available := context.GetSymbolInfo().GetDataCapacity() - context.GetCodewordCount()
		if available >= 3 {
			restInAscii = false
			e := context.UpdateSymbolInfoByLength(context.GetCodewordCount() + len(encoded))
			if e != nil {
				return model.WrapWriterException(e)
			}

		}
	}

	if restInAscii {
		context.ResetSymbolInfo()
		context.pos -= restChars
	} else {
		context.WriteCodewords(encoded)
	}

	return nil
}

func edifactEncodeChar(c byte, sb []byte) ([]byte, error) {
	if c >= ' ' && c <= '?' {
		sb = append(sb, c)
	} else if c >= '@' && c <= '^' {
		sb = append(sb, c-64)
	} else {
		return sb, model.NewWriterException("Illegal character: %v (0x%04x)", c, c)
	}
	return sb, nil
}

func edifactEncodeToCodewords(sb []byte) ([]byte, error) {
	len := len(sb)
	if len == 0 {
		return sb, model.NewWriterException("IllegalStateException: StringBuilder must not be empty")
	}
	c1 := int(sb[0])
	c2 := 0
	if len >= 2 {
		c2 = int(sb[1])
	}
	c3 := 0
	if len >= 3 {
		c3 = int(sb[2])
	}
	c4 := 0
	if len >= 4 {
		c4 = int(sb[3])
	}

	v := (c1 << 18) + (c2 << 12) + (c3 << 6) + c4
	cw1 := byte((v >> 16) & 255)
	cw2 := byte((v >> 8) & 255)
	cw3 := byte(v & 255)
	res := make([]byte, 0, 3)
	res = append(res, cw1)
	if len >= 2 {
		res = append(res, cw2)
	}
	if len >= 3 {
		res = append(res, cw3)
	}
	return res, nil
}

func NewTextEncoder() Encoder {
	return &C40Encoder{
		textEncodation,
		textEncodeChar,
	}
}

func textEncodeChar(c byte, sb []byte) (int, []byte) {
	if c == ' ' {
		sb = append(sb, 3)
		return 1, sb
	}
	if c >= '0' && c <= '9' {
		sb = append(sb, c-48+4)
		return 1, sb
	}
	if c >= 'a' && c <= 'z' {
		sb = append(sb, c-97+14)
		return 1, sb
	}
	if c < ' ' {
		sb = append(sb, 0)
		sb = append(sb, c)
		return 2, sb
	}
	if c <= '/' {
		sb = append(sb, 1)
		sb = append(sb, c-33)
		return 2, sb
	}
	if c <= '@' {
		sb = append(sb, 1)
		sb = append(sb, c-58+15)
		return 2, sb
	}
	if c >= '[' && c <= '_' {
		sb = append(sb, 1)
		sb = append(sb, c-91+22)
		return 2, sb
	}
	if c == '`' {
		sb = append(sb, 2)
		sb = append(sb, 0)
		return 2, sb
	}
	if c <= 'Z' {
		sb = append(sb, 2)
		sb = append(sb, c-65+1)
		return 2, sb
	}
	if c <= 127 {
		sb = append(sb, 2)
		sb = append(sb, c-123+27)
		return 2, sb
	}
	sb = append(sb, []byte{1, 0x1e}...)
	var len int
	len, sb = textEncodeChar(c-128, sb)
	len += 2
	return len, sb
}

type X12Encoder struct{}

func NewX12Encoder() Encoder {
	return X12Encoder{}
}

func (this X12Encoder) getEncodingMode() int {
	return x12Encodation
}

func (this X12Encoder) encode(context *EncoderContext) error {

	buffer := make([]byte, 0)
	for context.HasMoreCharacters() {
		c := context.GetCurrentChar()
		context.pos++

		var e error
		buffer, e = x12EncodeChar(c, buffer)
		if e != nil {
			return e
		}

		count := len(buffer)
		if (count % 3) == 0 {
			buffer = c40WriteNextTriplet(context, buffer)

			newMode := lookAheadTest(context.GetMessage(), context.pos, this.getEncodingMode())
			if newMode != this.getEncodingMode() {

				context.SignalEncoderChange(asciiEncodation)
				break
			}
		}
	}
	return x12HandleEOD(context, buffer)
}

func x12EncodeChar(c byte, sb []byte) ([]byte, error) {
	switch c {
	case '\r':
		sb = append(sb, 0)
	case '*':
		sb = append(sb, 1)
	case '>':
		sb = append(sb, 2)
	case ' ':
		sb = append(sb, 3)
	default:
		if c >= '0' && c <= '9' {
			sb = append(sb, c-48+4)
		} else if c >= 'A' && c <= 'Z' {
			sb = append(sb, c-65+14)
		} else {
			return sb, model.NewWriterException("Illegal character: %v (0x%04x)", c, c)
		}
	}
	return sb, nil
}

func x12HandleEOD(context *EncoderContext, buffer []byte) error {
	e := context.UpdateSymbolInfo()
	if e != nil {
		return model.WrapWriterException(e)
	}
	available := context.GetSymbolInfo().GetDataCapacity() - context.GetCodewordCount()
	count := len(buffer)
	context.pos -= count
	if context.GetRemainingCharacters() > 1 || available > 1 ||
		context.GetRemainingCharacters() != available {
		context.WriteCodeword(x12Unlatch)
	}
	if context.GetNewEncoding() < 0 {
		context.SignalEncoderChange(asciiEncodation)
	}
	return nil
}

type DefaultPlacement struct {
	codewords []byte
	numrows   int
	numcols   int
	bits      []int8
}

func NewDefaultPlacement(codewords []byte, numcols, numrows int) *DefaultPlacement {
	p := &DefaultPlacement{
		codewords: codewords,
		numcols:   numcols,
		numrows:   numrows,
		bits:      make([]int8, numcols*numrows),
	}
	for i := range p.bits {
		p.bits[i] = -1
	}
	return p
}

func (this *DefaultPlacement) getNumrows() int {
	return this.numrows
}

func (this *DefaultPlacement) getNumcols() int {
	return this.numcols
}

func (this *DefaultPlacement) getBits() []int8 {
	return this.bits
}

func (this *DefaultPlacement) GetBit(col, row int) bool {
	return this.bits[row*this.numcols+col] == 1
}

func (this *DefaultPlacement) setBit(col, row int, bit bool) {
	b := int8(0)
	if bit {
		b = 1
	}
	this.bits[row*this.numcols+col] = b
}

func (this *DefaultPlacement) hasBit(col, row int) bool {
	return this.bits[row*this.numcols+col] >= 0
}

func (this *DefaultPlacement) Place() {
	pos := 0
	row := 4
	col := 0

	for {

		if (row == this.numrows) && (col == 0) {
			this.corner1(pos)
			pos++
		}
		if (row == this.numrows-2) && (col == 0) && ((this.numcols % 4) != 0) {
			this.corner2(pos)
			pos++
		}
		if (row == this.numrows-2) && (col == 0) && (this.numcols%8 == 4) {
			this.corner3(pos)
			pos++
		}
		if (row == this.numrows+4) && (col == 2) && ((this.numcols % 8) == 0) {
			this.corner4(pos)
			pos++
		}

		for {
			if (row < this.numrows) && (col >= 0) && !this.hasBit(col, row) {
				this.utah(row, col, pos)
				pos++
			}
			row -= 2
			col += 2
			if row < 0 || (col >= this.numcols) {
				break
			}
		}
		row++
		col += 3

		for {
			if (row >= 0) && (col < this.numcols) && !this.hasBit(col, row) {
				this.utah(row, col, pos)
				pos++
			}
			row += 2
			col -= 2
			if row >= this.numrows || col < 0 {
				break
			}
		}
		row += 3
		col++

		if row >= this.numrows && col >= this.numcols {
			break
		}
	}

	if !this.hasBit(this.numcols-1, this.numrows-1) {
		this.setBit(this.numcols-1, this.numrows-1, true)
		this.setBit(this.numcols-2, this.numrows-2, true)
	}
}

func (this *DefaultPlacement) module(row, col, pos, bit int) {
	if row < 0 {
		row += this.numrows
		col += 4 - ((this.numrows + 4) % 8)
	}
	if col < 0 {
		col += this.numcols
		row += 4 - ((this.numcols + 4) % 8)
	}

	v := this.codewords[pos]
	v &= 1 << uint(8-bit)
	this.setBit(col, row, v != 0)
}

func (this *DefaultPlacement) utah(row, col, pos int) {
	this.module(row-2, col-2, pos, 1)
	this.module(row-2, col-1, pos, 2)
	this.module(row-1, col-2, pos, 3)
	this.module(row-1, col-1, pos, 4)
	this.module(row-1, col, pos, 5)
	this.module(row, col-2, pos, 6)
	this.module(row, col-1, pos, 7)
	this.module(row, col, pos, 8)
}

func (this *DefaultPlacement) corner1(pos int) {
	this.module(this.numrows-1, 0, pos, 1)
	this.module(this.numrows-1, 1, pos, 2)
	this.module(this.numrows-1, 2, pos, 3)
	this.module(0, this.numcols-2, pos, 4)
	this.module(0, this.numcols-1, pos, 5)
	this.module(1, this.numcols-1, pos, 6)
	this.module(2, this.numcols-1, pos, 7)
	this.module(3, this.numcols-1, pos, 8)
}

func (this *DefaultPlacement) corner2(pos int) {
	this.module(this.numrows-3, 0, pos, 1)
	this.module(this.numrows-2, 0, pos, 2)
	this.module(this.numrows-1, 0, pos, 3)
	this.module(0, this.numcols-4, pos, 4)
	this.module(0, this.numcols-3, pos, 5)
	this.module(0, this.numcols-2, pos, 6)
	this.module(0, this.numcols-1, pos, 7)
	this.module(1, this.numcols-1, pos, 8)
}

func (this *DefaultPlacement) corner3(pos int) {
	this.module(this.numrows-3, 0, pos, 1)
	this.module(this.numrows-2, 0, pos, 2)
	this.module(this.numrows-1, 0, pos, 3)
	this.module(0, this.numcols-2, pos, 4)
	this.module(0, this.numcols-1, pos, 5)
	this.module(1, this.numcols-1, pos, 6)
	this.module(2, this.numcols-1, pos, 7)
	this.module(3, this.numcols-1, pos, 8)
}

func (this *DefaultPlacement) corner4(pos int) {
	this.module(this.numrows-1, 0, pos, 1)
	this.module(this.numrows-1, this.numcols-1, pos, 2)
	this.module(0, this.numcols-3, pos, 3)
	this.module(0, this.numcols-2, pos, 4)
	this.module(0, this.numcols-1, pos, 5)
	this.module(1, this.numcols-3, pos, 6)
	this.module(1, this.numcols-2, pos, 7)
	this.module(1, this.numcols-1, pos, 8)
}

var (
	noPoints = []model.ResultPoint{}
)

type Reader struct {
	decoder *Decoder
}

func NewReader() *Reader {
	return &Reader{
		decoder: NewDecoder(),
	}
}

func (r *Reader) DecodeWithoutHints(image *model.BinaryBitmap) (*model.Result, error) {
	return r.Decode(image, nil)
}

func (r *Reader) Decode(image *model.BinaryBitmap, hints model.DecodeHints) (*model.Result, error) {
	var decoderResult *codec.DecoderResult
	var points []model.ResultPoint
	if _, ok := hints[model.DecodeHintPureBarcode]; ok {
		blackm, e := image.GetBlackMatrix()
		if e != nil {
			return nil, model.WrapReaderException(e)
		}
		bits, e := extractPureBits(blackm)
		if e != nil {
			return nil, e
		}
		decoderResult, e = r.decoder.Decode(bits)
		if e != nil {
			return nil, e
		}
		points = noPoints
	} else {
		blackm, e := image.GetBlackMatrix()
		if e != nil {
			return nil, model.WrapReaderException(e)
		}
		det, e := NewDetector(blackm)
		if e != nil {
			return nil, e
		}
		detectorResult, e := det.Detect()
		if e != nil {
			return nil, e
		}
		decoderResult, e = r.decoder.Decode(detectorResult.GetBits())
		if e != nil {
			return nil, e
		}
		points = detectorResult.GetPoints()
	}
	result := model.NewResult(decoderResult.GetText(), decoderResult.GetRawBytes(), points,
		model.FormatDataMatrix)
	byteSegments := decoderResult.GetByteSegments()
	if byteSegments != nil {
		result.PutMetadata(model.MetadataByteSegments, byteSegments)
	}
	ecLevel := decoderResult.GetECLevel()
	if ecLevel != "" {
		result.PutMetadata(model.MetadataErrorCorrectionLevel, ecLevel)
	}
	result.PutMetadata(model.MetadataSymbologyIdentifier, "]d"+strconv.Itoa(decoderResult.GetSymbologyModifier()))
	return result, nil
}

func (r *Reader) Reset() {

}

func extractPureBits(image *model.BitMatrix) (*model.BitMatrix, error) {

	leftTopBlack := image.GetTopLeftOnBit()
	rightBottomBlack := image.GetBottomRightOnBit()
	if leftTopBlack == nil || rightBottomBlack == nil {
		return nil, model.NewNotFoundException(
			"leftTopBlack=%v, rightBottomBlack=%v", leftTopBlack, rightBottomBlack)
	}

	moduleSize, e := moduleSize(leftTopBlack, image)
	if e != nil {
		return nil, e
	}

	top := leftTopBlack[1]
	bottom := rightBottomBlack[1]
	left := leftTopBlack[0]
	right := rightBottomBlack[0]

	matrixWidth := (right - left + 1) / moduleSize
	matrixHeight := (bottom - top + 1) / moduleSize
	if matrixWidth <= 0 || matrixHeight <= 0 {
		return nil, model.NewNotFoundException(
			"matrixWidth=%v, matrixHeight=%v", matrixWidth, matrixHeight)
	}

	nudge := moduleSize / 2
	top += nudge
	left += nudge

	bits, _ := model.NewBitMatrix(matrixWidth, matrixHeight)
	for y := 0; y < matrixHeight; y++ {
		iOffset := top + y*moduleSize
		for x := 0; x < matrixWidth; x++ {
			if image.Get(left+x*moduleSize, iOffset) {
				bits.Set(x, y)
			}
		}
	}
	return bits, nil
}

func moduleSize(leftTopBlack []int, image *model.BitMatrix) (int, error) {
	width := image.GetWidth()
	x := leftTopBlack[0]
	y := leftTopBlack[1]
	for x < width && image.Get(x, y) {
		x++
	}
	if x == width {
		return 0, model.NewNotFoundException("x == width, %v", x)
	}

	moduleSize := x - leftTopBlack[0]
	if moduleSize == 0 {
		return 0, model.NewNotFoundException("moduleSize == 0")
	}
	return moduleSize, nil
}

type Detector struct {
	image             *model.BitMatrix
	rectangleDetector *codec.WhiteRectangleDetector
}

func NewDetector(image *model.BitMatrix) (*Detector, error) {
	rectangleDetector, e := codec.NewWhiteRectangleDetectorFromImage(image)
	if e != nil {
		return nil, e
	}
	return &Detector{image, rectangleDetector}, nil
}

func (this *Detector) Detect() (*codec.DetectorResult, error) {

	cornerPoints, e := this.rectangleDetector.Detect()
	if e != nil {
		return nil, e
	}

	points := this.detectSolid1(cornerPoints)
	points = this.detectSolid2(points)
	points[3] = this.correctTopRight(points)
	if points[3] == nil {
		return nil, model.NewNotFoundException("incorrect top-right, %v", points)
	}
	points = this.shiftToModuleCenter(points)

	topLeft := points[0]
	bottomLeft := points[1]
	bottomRight := points[2]
	topRight := points[3]

	dimensionTop := this.transitionsBetween(topLeft, topRight) + 1
	dimensionRight := this.transitionsBetween(bottomRight, topRight) + 1
	if (dimensionTop & 0x01) == 1 {
		dimensionTop += 1
	}
	if (dimensionRight & 0x01) == 1 {
		dimensionRight += 1
	}

	if 4*dimensionTop < 6*dimensionRight && 4*dimensionRight < 6*dimensionTop {

		dimensionTop = max(dimensionTop, dimensionRight)
		dimensionRight = dimensionTop
	}

	bits, e := sampleGrid(
		this.image,
		topLeft,
		bottomLeft,
		bottomRight,
		topRight,
		dimensionTop,
		dimensionRight)
	if e != nil {
		return nil, e
	}

	return codec.NewDetectorResult(bits, []model.ResultPoint{topLeft, bottomLeft, bottomRight, topRight}), nil
}

func shiftPoint(point, to model.ResultPoint, div int) model.ResultPoint {
	x := (to.GetX() - point.GetX()) / float64(div+1)
	y := (to.GetY() - point.GetY()) / float64(div+1)
	return model.NewResultPoint(point.GetX()+x, point.GetY()+y)
}

func moveAway(point model.ResultPoint, fromX, fromY float64) model.ResultPoint {
	x := point.GetX()
	y := point.GetY()

	if x < fromX {
		x -= 1
	} else {
		x += 1
	}

	if y < fromY {
		y -= 1
	} else {
		y += 1
	}

	return model.NewResultPoint(x, y)
}

func (this *Detector) detectSolid1(cornerPoints []model.ResultPoint) []model.ResultPoint {

	pointA := cornerPoints[0]
	pointB := cornerPoints[1]
	pointC := cornerPoints[3]
	pointD := cornerPoints[2]

	trAB := this.transitionsBetween(pointA, pointB)
	trBC := this.transitionsBetween(pointB, pointC)
	trCD := this.transitionsBetween(pointC, pointD)
	trDA := this.transitionsBetween(pointD, pointA)

	min := trAB
	points := []model.ResultPoint{pointD, pointA, pointB, pointC}
	if min > trBC {
		min = trBC
		points[0] = pointA
		points[1] = pointB
		points[2] = pointC
		points[3] = pointD
	}
	if min > trCD {
		min = trCD
		points[0] = pointB
		points[1] = pointC
		points[2] = pointD
		points[3] = pointA
	}
	if min > trDA {
		points[0] = pointC
		points[1] = pointD
		points[2] = pointA
		points[3] = pointB
	}

	return points
}

func (this *Detector) detectSolid2(points []model.ResultPoint) []model.ResultPoint {

	pointA := points[0]
	pointB := points[1]
	pointC := points[2]
	pointD := points[3]

	tr := this.transitionsBetween(pointA, pointD)
	pointBs := shiftPoint(pointB, pointC, (tr+1)*4)
	pointCs := shiftPoint(pointC, pointB, (tr+1)*4)
	trBA := this.transitionsBetween(pointBs, pointA)
	trCD := this.transitionsBetween(pointCs, pointD)

	if trBA < trCD {

		points[0] = pointA
		points[1] = pointB
		points[2] = pointC
		points[3] = pointD
	} else {

		points[0] = pointB
		points[1] = pointC
		points[2] = pointD
		points[3] = pointA
	}

	return points
}

func (this *Detector) correctTopRight(points []model.ResultPoint) model.ResultPoint {

	pointA := points[0]
	pointB := points[1]
	pointC := points[2]
	pointD := points[3]

	trTop := this.transitionsBetween(pointA, pointD)
	trRight := this.transitionsBetween(pointB, pointD)
	pointAs := shiftPoint(pointA, pointB, (trRight+1)*4)
	pointCs := shiftPoint(pointC, pointB, (trTop+1)*4)

	trTop = this.transitionsBetween(pointAs, pointD)
	trRight = this.transitionsBetween(pointCs, pointD)

	candidate1 := model.NewResultPoint(
		pointD.GetX()+(pointC.GetX()-pointB.GetX())/float64(trTop+1),
		pointD.GetY()+(pointC.GetY()-pointB.GetY())/float64(trTop+1))
	candidate2 := model.NewResultPoint(
		pointD.GetX()+(pointA.GetX()-pointB.GetX())/float64(trRight+1),
		pointD.GetY()+(pointA.GetY()-pointB.GetY())/float64(trRight+1))

	if !this.isValid(candidate1) {
		if this.isValid(candidate2) {
			return candidate2
		}
		return nil
	}
	if !this.isValid(candidate2) {
		return candidate1
	}

	sumc1 := this.transitionsBetween(pointAs, candidate1) + this.transitionsBetween(pointCs, candidate1)
	sumc2 := this.transitionsBetween(pointAs, candidate2) + this.transitionsBetween(pointCs, candidate2)

	if sumc1 > sumc2 {
		return candidate1
	} else {
		return candidate2
	}
}

func (this *Detector) shiftToModuleCenter(points []model.ResultPoint) []model.ResultPoint {

	pointA := points[0]
	pointB := points[1]
	pointC := points[2]
	pointD := points[3]

	dimH := this.transitionsBetween(pointA, pointD) + 1
	dimV := this.transitionsBetween(pointC, pointD) + 1

	pointAs := shiftPoint(pointA, pointB, dimV*4)
	pointCs := shiftPoint(pointC, pointB, dimH*4)

	dimH = this.transitionsBetween(pointAs, pointD) + 1
	dimV = this.transitionsBetween(pointCs, pointD) + 1
	if (dimH & 0x01) == 1 {
		dimH += 1
	}
	if (dimV & 0x01) == 1 {
		dimV += 1
	}

	centerX := (pointA.GetX() + pointB.GetX() + pointC.GetX() + pointD.GetX()) / 4
	centerY := (pointA.GetY() + pointB.GetY() + pointC.GetY() + pointD.GetY()) / 4
	pointA = moveAway(pointA, centerX, centerY)
	pointB = moveAway(pointB, centerX, centerY)
	pointC = moveAway(pointC, centerX, centerY)
	pointD = moveAway(pointD, centerX, centerY)

	var pointBs model.ResultPoint
	var pointDs model.ResultPoint

	pointAs = shiftPoint(pointA, pointB, dimV*4)
	pointAs = shiftPoint(pointAs, pointD, dimH*4)
	pointBs = shiftPoint(pointB, pointA, dimV*4)
	pointBs = shiftPoint(pointBs, pointC, dimH*4)
	pointCs = shiftPoint(pointC, pointD, dimV*4)
	pointCs = shiftPoint(pointCs, pointB, dimH*4)
	pointDs = shiftPoint(pointD, pointC, dimV*4)
	pointDs = shiftPoint(pointDs, pointA, dimH*4)

	return []model.ResultPoint{pointAs, pointBs, pointCs, pointDs}
}

func (this *Detector) isValid(p model.ResultPoint) bool {
	return p.GetX() >= 0 && p.GetX() < float64(this.image.GetWidth()) &&
		p.GetY() > 0 && p.GetY() < float64(this.image.GetHeight())
}

func sampleGrid(image *model.BitMatrix,
	topLeft, bottomLeft, bottomRight, topRight model.ResultPoint,
	dimensionX, dimensionY int) (*model.BitMatrix, error) {

	sampler := codec.GetGridSampler()

	return sampler.SampleGrid(
		image,
		dimensionX,
		dimensionY,
		0.5,
		0.5,
		float64(dimensionX)-0.5,
		0.5,
		float64(dimensionX)-0.5,
		float64(dimensionY)-0.5,
		0.5,
		float64(dimensionY)-0.5,
		topLeft.GetX(),
		topLeft.GetY(),
		topRight.GetX(),
		topRight.GetY(),
		bottomRight.GetX(),
		bottomRight.GetY(),
		bottomLeft.GetX(),
		bottomLeft.GetY())
}

func (this *Detector) transitionsBetween(from, to model.ResultPoint) int {

	fromX := int(from.GetX())
	fromY := int(from.GetY())
	toX := int(to.GetX())
	toY := min(this.image.GetHeight()-1, int(to.GetY()))

	steep := abs(toY-fromY) > abs(toX-fromX)
	if steep {
		fromX, fromY = fromY, fromX
		toX, toY = toY, toX
	}

	dx := abs(toX - fromX)
	dy := abs(toY - fromY)
	error := -dx / 2
	ystep := 1
	if !(fromY < toY) {
		ystep = -1
	}
	xstep := 1
	if !(fromX < toX) {
		xstep = -1
	}
	transitions := 0
	var inBlack bool
	if steep {
		inBlack = this.image.Get(fromY, fromX)
	} else {
		inBlack = this.image.Get(fromX, fromY)
	}
	for x, y := fromX, fromY; x != toX; x += xstep {
		var isBlack bool
		if steep {
			isBlack = this.image.Get(y, x)
		} else {
			isBlack = this.image.Get(x, y)
		}
		if isBlack != inBlack {
			transitions++
			inBlack = isBlack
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
	return transitions
}

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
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

type Writer struct{}

func NewWriter() symbology.Writer {
	return &Writer{}
}

func (this *Writer) EncodeWithoutHint(
	contents string, format model.BarcodeFormat, width, height int) (*model.BitMatrix, error) {
	return this.Encode(contents, format, width, height, nil)
}

func (this *Writer) Encode(contents string, format model.BarcodeFormat,
	width, height int, hints model.EncodeHints) (*model.BitMatrix, error) {

	if contents == "" {
		return nil, model.NewWriterException("IllegalArgumentException: Found empty contents")
	}

	if format != model.FormatDataMatrix {
		return nil, model.NewWriterException(
			"IllegalArgumentException: Can only encode DATA_MATRIX, but got %v", format)
	}

	if width < 0 || height < 0 {
		return nil, model.NewWriterException(
			"IllegalArgumentException: Requested dimensions can't be negative: %vx%v", width, height)
	}

	shape := ShapeForceNone
	var minSize *model.Dimension
	var maxSize *model.Dimension
	if hints != nil {
		if val, ok := hints[model.EncodeHintDataMatrixShape]; ok {
			if requestedShape, ok := val.(SymbolShapeHint); ok {
				shape = requestedShape
			}
		}
		if val, ok := hints[model.EncodeHintMinSize]; ok {
			if requestedMinSize, ok := val.(*model.Dimension); ok {
				minSize = requestedMinSize
			}
		}
		if val, ok := hints[model.EncodeHintMaxSize]; ok {
			if requestedMaxSize, ok := val.(*model.Dimension); ok {
				maxSize = requestedMaxSize
			}
		}
	}

	quietZone := dmtxWriter_QUIET_ZONE_SIZE
	if hints != nil {
		if m, ok := hints[model.EncodeHintMargin]; ok {
			if qz, ok := m.(int); ok {
				quietZone = qz
			} else if str, ok := m.(string); ok {
				qz, e := strconv.Atoi(str)
				if e != nil {
					return nil, model.NewWriterException("EncodeHintType_MARGIN = \"%v\": %v", m, e)
				}
				quietZone = qz
			} else {
				return nil, model.NewWriterException("IllegalArgumentException: EncodeHintType_MARGIN %v", m)
			}
		}
	}

	encoded, e := EncodeHighLevel(contents, shape, minSize, maxSize)
	if e != nil {
		return nil, e
	}

	symbolInfo, e := LookupSymbolInfo(len(encoded), shape, minSize, maxSize, true)
	if e != nil {
		return nil, e
	}
	if symbolInfo == nil {
		return nil, model.NewWriterException("IllegalArgumentException: symbolInfo is nil")
	}

	codewords, e := EncodeECC200(encoded, symbolInfo)
	if e != nil {
		return nil, e
	}

	placement := NewDefaultPlacement(codewords,
		symbolInfo.GetSymbolDataWidth(), symbolInfo.GetSymbolDataHeight())
	placement.Place()

	return encodeLowLevel(placement, symbolInfo, width, height, quietZone)
}

func encodeLowLevel(placement *DefaultPlacement,
	symbolInfo *SymbolInfo, width, height, quietZone int) (*model.BitMatrix, error) {

	symbolWidth := symbolInfo.GetSymbolDataWidth()
	symbolHeight := symbolInfo.GetSymbolDataHeight()

	matrix := qr.NewByteMatrix(symbolInfo.GetSymbolWidth(), symbolInfo.GetSymbolHeight())

	matrixY := 0

	for y := 0; y < symbolHeight; y++ {

		var matrixX int
		if (y % symbolInfo.GetMatrixHeight()) == 0 {
			matrixX = 0
			for x := 0; x < symbolInfo.GetSymbolWidth(); x++ {
				matrix.SetBool(matrixX, matrixY, (x%2) == 0)
				matrixX++
			}
			matrixY++
		}
		matrixX = 0
		for x := 0; x < symbolWidth; x++ {

			if (x % symbolInfo.GetMatrixWidth()) == 0 {
				matrix.SetBool(matrixX, matrixY, true)
				matrixX++
			}
			matrix.SetBool(matrixX, matrixY, placement.GetBit(x, y))
			matrixX++

			if (x % symbolInfo.GetMatrixWidth()) == symbolInfo.GetMatrixWidth()-1 {
				matrix.SetBool(matrixX, matrixY, (y%2) == 0)
				matrixX++
			}
		}
		matrixY++

		if (y % symbolInfo.GetMatrixHeight()) == symbolInfo.GetMatrixHeight()-1 {
			matrixX = 0
			for x := 0; x < symbolInfo.GetSymbolWidth(); x++ {
				matrix.SetBool(matrixX, matrixY, true)
				matrixX++
			}
			matrixY++
		}
	}

	return convertByteMatrixToBitMatrix(matrix, width, height, quietZone)
}

func convertByteMatrixToBitMatrix(matrix *qr.ByteMatrix, reqWidth, reqHeight, quietZone int) (*model.BitMatrix, error) {
	matrixWidth := matrix.GetWidth()
	matrixHeight := matrix.GetHeight()

	if reqWidth < matrixWidth || reqHeight < matrixHeight {
		output, e := model.NewBitMatrix(matrixWidth, matrixHeight)
		if e != nil {
			return nil, model.WrapWriterException(e)
		}
		for y := 0; y < matrixHeight; y++ {
			for x := 0; x < matrixWidth; x++ {
				if matrix.Get(x, y) == 1 {
					output.Set(x, y)
				}
			}
		}
		return output, nil
	}

	quietWidth := matrixWidth + 2*quietZone
	quietHeight := matrixHeight + 2*quietZone
	outputWidth := reqWidth
	if outputWidth < quietWidth {
		outputWidth = quietWidth
	}
	outputHeight := reqHeight
	if outputHeight < quietHeight {
		outputHeight = quietHeight
	}

	multiple := outputWidth / quietWidth
	if mh := outputHeight / quietHeight; mh < multiple {
		multiple = mh
	}

	leftPadding := (outputWidth - (matrixWidth * multiple)) / 2
	topPadding := (outputHeight - (matrixHeight * multiple)) / 2

	output, e := model.NewBitMatrix(outputWidth, outputHeight)
	if e != nil {
		return nil, model.WrapWriterException(e)
	}

	output.Clear()
	for inputY, outputY := 0, topPadding; inputY < matrixHeight; inputY, outputY = inputY+1, outputY+multiple {

		for inputX, outputX := 0, leftPadding; inputX < matrixWidth; inputX, outputX = inputX+1, outputX+multiple {
			if matrix.Get(inputX, inputY) == 1 {
				if e := output.SetRegion(outputX, outputY, multiple, multiple); e != nil {
					return nil, model.WrapWriterException(e)
				}
			}
		}
	}

	return output, nil
}

type Encoder interface {
	getEncodingMode() int
	encode(context *EncoderContext) error
}
